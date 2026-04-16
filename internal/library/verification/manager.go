package verification

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/captcha"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/notify"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/utility/errs"
	"strings"
	"time"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
	"github.com/gogf/gf/v2/util/guid"
)

type StartBotResult struct {
	ProviderKey   string `json:"providerKey"`
	SessionToken  string `json:"sessionToken"`
	CaptchaID     string `json:"captchaId,omitempty"`
	CaptchaBase64 string `json:"captchaBase64,omitempty"`
}

type SendProofInput struct {
	Scene     string
	Channel   string
	Target    string
	UserID    string
	RequestIP string
	Payload   map[string]any
}

type StepUpResult struct {
	ChallengeToken string      `json:"challengeToken"`
	ExpiresAt      *gtime.Time `json:"expiresAt"`
}

type OperationResult struct {
	ChallengeToken string      `json:"challengeToken"`
	ExpiresAt      *gtime.Time `json:"expiresAt"`
	Method         string      `json:"method"`
}

func StartBot(ctx context.Context, scene, requestIP string) (*StartBotResult, error) {
	cfg, err := config.GetRisk(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}

	session, secret, err := createSession(ctx, &entity.SysVerificationSession{
		Id:          guid.S(),
		Scene:       scene,
		Category:    consts.VerificationCategoryBot,
		ProviderKey: cfg.DefaultBotProvider,
		RequestIp:   requestIP,
		Status:      consts.VerificationStatusPending,
		ExpiresAt:   gtime.Now().Add(timeDurationSeconds(cfg.DefaultSessionExpire)),
		CreatedAt:   gtime.Now(),
		UpdatedAt:   gtime.Now(),
	}, nil)
	if err != nil {
		return nil, err
	}

	result := &StartBotResult{
		ProviderKey:  cfg.DefaultBotProvider,
		SessionToken: buildToken(session.Id, secret),
	}
	if cfg.DefaultBotProvider == consts.VerificationMethodCaptcha || cfg.DefaultBotProvider == "" {
		authCfg, err := config.GetAuth(ctx)
		if err != nil {
			return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
		}
		captchaID, captchaBase64 := captcha.Generate(ctx, authCfg.CaptchaType)
		session.StateJson = gjson.New(map[string]any{
			"secretHash": secretHash(secret),
			"captchaId":  captchaID,
		})
		if _, err = dao.SysVerificationSession.Ctx(ctx).WherePri(session.Id).Data(dao.SysVerificationSession.Columns().StateJson, session.StateJson).Update(); err != nil {
			return nil, err
		}
		result.CaptchaID = captchaID
		result.CaptchaBase64 = captchaBase64
	}
	return result, nil
}

func VerifyBot(ctx context.Context, sessionToken, answer string) error {
	session, state, err := loadSessionByToken(ctx, sessionToken, consts.VerificationCategoryBot)
	if err != nil {
		return err
	}
	if session.ProviderKey == consts.VerificationMethodCaptcha || session.ProviderKey == "" {
		captchaID := state.Get("captchaId").String()
		if !captcha.Verify(captchaID, answer) {
			return errs.New(ierrs.ErrAuthProofInvalid)
		}
	}
	return markSessionVerified(ctx, session.Id)
}

func SendCode(ctx context.Context, in *SendProofInput) error {
	if in == nil || in.Target == "" {
		return errs.New(ierrs.ErrAuthProofInvalid)
	}
	cfg, err := config.GetRisk(ctx)
	if err != nil {
		return errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	code := grand.Digits(6)
	session, _, err := createSession(ctx, &entity.SysVerificationSession{
		Id:         guid.S(),
		Scene:      in.Scene,
		Category:   consts.VerificationCategoryProof,
		UserId:     in.UserID,
		SubjectKey: in.Target,
		RequestIp:  in.RequestIP,
		Status:     consts.VerificationStatusSent,
		ExpiresAt:  gtime.Now().Add(timeDurationSeconds(cfg.DefaultCodeExpire)),
		CreatedAt:  gtime.Now(),
		UpdatedAt:  gtime.Now(),
	}, in.Payload)
	if err != nil {
		return err
	}

	proofType := consts.ProofTypeSMSCode
	if in.Channel == consts.ProofChannelEmail {
		proofType = consts.ProofTypeEmailCode
	}
	proof := &entity.SysVerificationProof{
		Id:         guid.S(),
		SessionId:  session.Id,
		ProofType:  proofType,
		Channel:    in.Channel,
		Target:     in.Target,
		TargetHash: secretHash(strings.ToLower(in.Target)),
		SecretHash: secretHash(code),
		Status:     consts.VerificationStatusSent,
		ExpiresAt:  session.ExpiresAt,
		SendCount:  1,
		CreatedAt:  gtime.Now(),
		UpdatedAt:  gtime.Now(),
	}
	if _, err = dao.SysVerificationProof.Ctx(ctx).Data(proof).Insert(); err != nil {
		return err
	}

	switch in.Channel {
	case consts.ProofChannelEmail:
		subject := fmt.Sprintf("[%s] 验证码", in.Scene)
		body := fmt.Sprintf("<p>您的验证码为 <strong>%s</strong>，有效期 %d 分钟。</p>", code, cfg.DefaultCodeExpire/60)
		return notify.SendEmail(ctx, &notify.EmailInput{
			Scene:        in.Scene,
			Receiver:     in.Target,
			Subject:      subject,
			Body:         body,
			TemplateCode: in.Scene,
			Payload:      mergePayload(in.Payload, map[string]any{"code": code}),
			RequestIP:    in.RequestIP,
		})
	default:
		return notify.SendSMS(ctx, &notify.SMSInput{
			Scene:        in.Scene,
			Receiver:     in.Target,
			TemplateCode: in.Scene,
			Code:         code,
			Payload:      mergePayload(in.Payload, map[string]any{"code": code}),
			RequestIP:    in.RequestIP,
		})
	}
}

func SendEmailLink(ctx context.Context, in *SendProofInput, subject string, linkBuilder func(ticket string) string) error {
	if in == nil || in.Target == "" {
		return errs.New(ierrs.ErrAuthProofInvalid)
	}
	cfg, err := config.GetRisk(ctx)
	if err != nil {
		return errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	session, secret, err := createSession(ctx, &entity.SysVerificationSession{
		Id:         guid.S(),
		Scene:      in.Scene,
		Category:   consts.VerificationCategoryProof,
		UserId:     in.UserID,
		SubjectKey: in.Target,
		RequestIp:  in.RequestIP,
		Status:     consts.VerificationStatusSent,
		ExpiresAt:  gtime.Now().Add(timeDurationSeconds(cfg.DefaultLinkExpire)),
		CreatedAt:  gtime.Now(),
		UpdatedAt:  gtime.Now(),
	}, in.Payload)
	if err != nil {
		return err
	}
	proof := &entity.SysVerificationProof{
		Id:          guid.S(),
		SessionId:   session.Id,
		ProofType:   consts.ProofTypeEmailLink,
		Channel:     consts.ProofChannelEmail,
		Target:      in.Target,
		TargetHash:  secretHash(strings.ToLower(in.Target)),
		SecretHash:  secretHash(secret),
		Status:      consts.VerificationStatusSent,
		ExpiresAt:   session.ExpiresAt,
		SendCount:   1,
		PayloadJson: gjson.New(in.Payload),
		CreatedAt:   gtime.Now(),
		UpdatedAt:   gtime.Now(),
	}
	if _, err = dao.SysVerificationProof.Ctx(ctx).Data(proof).Insert(); err != nil {
		return err
	}
	ticket := buildToken(session.Id, secret)
	body := fmt.Sprintf("<p>请点击以下链接继续操作：</p><p><a href=\"%s\">%s</a></p>", linkBuilder(ticket), linkBuilder(ticket))
	return notify.SendEmail(ctx, &notify.EmailInput{
		Scene:        in.Scene,
		Receiver:     in.Target,
		Subject:      subject,
		Body:         body,
		TemplateCode: in.Scene,
		Payload:      mergePayload(in.Payload, map[string]any{"ticket": ticket}),
		RequestIP:    in.RequestIP,
	})
}

func VerifyCode(ctx context.Context, scene, channel, target, code string) (*entity.SysVerificationProof, error) {
	var proof *entity.SysVerificationProof
	proofType := consts.ProofTypeSMSCode
	if channel == consts.ProofChannelEmail {
		proofType = consts.ProofTypeEmailCode
	}
	if err := dao.SysVerificationProof.Ctx(ctx).
		Where(dao.SysVerificationProof.Columns().ProofType, proofType).
		Where(dao.SysVerificationProof.Columns().TargetHash, secretHash(strings.ToLower(target))).
		OrderDesc(dao.SysVerificationProof.Columns().CreatedAt).
		Limit(1).
		Scan(&proof); err != nil {
		return nil, err
	}
	if proof == nil {
		return nil, errs.New(ierrs.ErrAuthProofInvalid)
	}
	session, err := loadSessionByID(ctx, proof.SessionId, scene, consts.VerificationCategoryProof)
	if err != nil {
		return nil, err
	}
	if session.ExpiresAt.Before(gtime.Now()) {
		return nil, errs.New(ierrs.ErrAuthProofExpired)
	}
	if proof.SecretHash != secretHash(code) {
		_, _ = dao.SysVerificationProof.Ctx(ctx).WherePri(proof.Id).Increment(dao.SysVerificationProof.Columns().FailCount, 1)
		return nil, errs.New(ierrs.ErrAuthProofInvalid)
	}
	now := gtime.Now()
	if _, err = dao.SysVerificationProof.Ctx(ctx).WherePri(proof.Id).Data(g.Map{
		dao.SysVerificationProof.Columns().Status:    consts.VerificationStatusConsumed,
		dao.SysVerificationProof.Columns().UsedAt:    now,
		dao.SysVerificationProof.Columns().UpdatedAt: now,
	}).Update(); err != nil {
		return nil, err
	}
	if err = markSessionVerified(ctx, session.Id); err != nil {
		return nil, err
	}
	proof.Status = consts.VerificationStatusConsumed
	proof.UsedAt = now
	return proof, nil
}

func VerifyEmailLink(ctx context.Context, scene, ticket string) (*entity.SysVerificationProof, error) {
	session, _, err := loadSessionByToken(ctx, ticket, consts.VerificationCategoryProof)
	if err != nil {
		return nil, err
	}
	if session.Scene != scene {
		return nil, errs.New(ierrs.ErrAuthProofInvalid)
	}
	var proof *entity.SysVerificationProof
	if err = dao.SysVerificationProof.Ctx(ctx).
		Where(dao.SysVerificationProof.Columns().SessionId, session.Id).
		Where(dao.SysVerificationProof.Columns().ProofType, consts.ProofTypeEmailLink).
		Limit(1).
		Scan(&proof); err != nil {
		return nil, err
	}
	if proof == nil {
		return nil, errs.New(ierrs.ErrAuthProofInvalid)
	}
	now := gtime.Now()
	if _, err = dao.SysVerificationProof.Ctx(ctx).WherePri(proof.Id).Data(g.Map{
		dao.SysVerificationProof.Columns().Status:    consts.VerificationStatusConsumed,
		dao.SysVerificationProof.Columns().UsedAt:    now,
		dao.SysVerificationProof.Columns().UpdatedAt: now,
	}).Update(); err != nil {
		return nil, err
	}
	if err = markSessionVerified(ctx, session.Id); err != nil {
		return nil, err
	}
	proof.Status = consts.VerificationStatusConsumed
	proof.UsedAt = now
	return proof, nil
}

func StartStepUp(ctx context.Context, scene, userID, requestIP string, methods []string, state map[string]any, ttlSeconds int) (*StepUpResult, error) {
	session, secret, err := createSession(ctx, &entity.SysVerificationSession{
		Id:          guid.S(),
		Scene:       scene,
		Category:    consts.VerificationCategoryStepUp,
		UserId:      userID,
		RequestIp:   requestIP,
		Status:      consts.VerificationStatusPending,
		ExpiresAt:   gtime.Now().Add(timeDurationSeconds(ttlSeconds)),
		MethodsJson: gjson.New(methods),
		CreatedAt:   gtime.Now(),
		UpdatedAt:   gtime.Now(),
	}, state)
	if err != nil {
		return nil, err
	}
	return &StepUpResult{
		ChallengeToken: buildToken(session.Id, secret),
		ExpiresAt:      session.ExpiresAt,
	}, nil
}

func LoadStepUpSession(ctx context.Context, challengeToken string) (*entity.SysVerificationSession, error) {
	session, _, err := loadSessionByToken(ctx, challengeToken, consts.VerificationCategoryStepUp)
	if err != nil {
		return nil, err
	}
	return session, nil
}

func IsVerifiedToken(ctx context.Context, token, category, scene string) bool {
	session, _, err := loadSessionByToken(ctx, token, category)
	if err != nil || session == nil {
		return false
	}
	if scene != "" && session.Scene != scene {
		return false
	}
	return session.Status == consts.VerificationStatusVerified || session.Status == consts.VerificationStatusConsumed
}

func MarkStepUpVerified(ctx context.Context, challengeToken string) (*entity.SysVerificationSession, error) {
	session, _, err := loadSessionByToken(ctx, challengeToken, consts.VerificationCategoryStepUp)
	if err != nil {
		return nil, err
	}
	if err = markSessionVerified(ctx, session.Id); err != nil {
		return nil, err
	}
	return session, nil
}

func StartOperation(ctx context.Context, scene, userID, requestIP, method string, state map[string]any, ttlSeconds int) (*OperationResult, error) {
	session, secret, err := createSession(ctx, &entity.SysVerificationSession{
		Id:          guid.S(),
		Scene:       scene,
		Category:    consts.VerificationCategoryOperation,
		UserId:      userID,
		RequestIp:   requestIP,
		Status:      consts.VerificationStatusPending,
		ExpiresAt:   gtime.Now().Add(timeDurationSeconds(ttlSeconds)),
		MethodsJson: gjson.New([]string{method}),
		CreatedAt:   gtime.Now(),
		UpdatedAt:   gtime.Now(),
	}, state)
	if err != nil {
		return nil, err
	}
	return &OperationResult{
		ChallengeToken: buildToken(session.Id, secret),
		ExpiresAt:      session.ExpiresAt,
		Method:         method,
	}, nil
}

func LoadOperationSession(ctx context.Context, challengeToken string) (*entity.SysVerificationSession, error) {
	session, _, err := loadSessionByToken(ctx, challengeToken, consts.VerificationCategoryOperation)
	if err != nil {
		return nil, err
	}
	return session, nil
}

func MarkOperationVerified(ctx context.Context, challengeToken string) (*entity.SysVerificationSession, error) {
	session, _, err := loadSessionByToken(ctx, challengeToken, consts.VerificationCategoryOperation)
	if err != nil {
		return nil, err
	}
	if err = markSessionVerified(ctx, session.Id); err != nil {
		return nil, err
	}
	return session, nil
}

func ConsumeVerifiedOperation(ctx context.Context, challengeToken, scene string) (*entity.SysVerificationSession, error) {
	session, _, err := loadSessionByToken(ctx, challengeToken, consts.VerificationCategoryOperation)
	if err != nil {
		return nil, err
	}
	if scene != "" && session.Scene != scene {
		return nil, errs.New(ierrs.ErrAuthMFATokenInvalid)
	}
	if session.Status != consts.VerificationStatusVerified {
		return nil, errs.New(ierrs.ErrAuthMFATokenInvalid)
	}
	if err = markSessionConsumed(ctx, session.Id); err != nil {
		return nil, err
	}
	return session, nil
}

func createSession(ctx context.Context, session *entity.SysVerificationSession, state map[string]any) (*entity.SysVerificationSession, string, error) {
	if session == nil {
		return nil, "", errs.New(ierrs.ErrAuthProofInvalid)
	}
	secret := grand.S(32, true)
	if state == nil {
		state = make(map[string]any)
	}
	state["secretHash"] = secretHash(secret)
	session.StateJson = gjson.New(state)
	if _, err := dao.SysVerificationSession.Ctx(ctx).Data(session).Insert(); err != nil {
		return nil, "", err
	}
	return session, secret, nil
}

func loadSessionByToken(ctx context.Context, token, category string) (*entity.SysVerificationSession, *gjson.Json, error) {
	sessionID, secret, err := parseToken(token)
	if err != nil {
		return nil, nil, errs.New(ierrs.ErrAuthMFATokenInvalid)
	}
	session, err := loadSessionByID(ctx, sessionID, "", category)
	if err != nil {
		return nil, nil, err
	}
	state := session.StateJson
	if state == nil || state.Get("secretHash").String() != secretHash(secret) {
		return nil, nil, errs.New(ierrs.ErrAuthMFATokenInvalid)
	}
	return session, state, nil
}

func loadSessionByID(ctx context.Context, id, scene, category string) (*entity.SysVerificationSession, error) {
	var session *entity.SysVerificationSession
	model := dao.SysVerificationSession.Ctx(ctx).WherePri(id)
	if scene != "" {
		model = model.Where(dao.SysVerificationSession.Columns().Scene, scene)
	}
	if category != "" {
		model = model.Where(dao.SysVerificationSession.Columns().Category, category)
	}
	if err := model.Limit(1).Scan(&session); err != nil {
		return nil, err
	}
	if session == nil {
		return nil, errs.New(ierrs.ErrAuthMFATokenInvalid)
	}
	if session.ExpiresAt != nil && session.ExpiresAt.Before(gtime.Now()) {
		return nil, errs.New(ierrs.ErrAuthProofExpired)
	}
	return session, nil
}

func markSessionVerified(ctx context.Context, id string) error {
	_, err := dao.SysVerificationSession.Ctx(ctx).WherePri(id).Data(g.Map{
		dao.SysVerificationSession.Columns().Status:     consts.VerificationStatusVerified,
		dao.SysVerificationSession.Columns().VerifiedAt: gtime.Now(),
		dao.SysVerificationSession.Columns().UpdatedAt:  gtime.Now(),
	}).Update()
	return err
}

func markSessionConsumed(ctx context.Context, id string) error {
	_, err := dao.SysVerificationSession.Ctx(ctx).WherePri(id).Data(g.Map{
		dao.SysVerificationSession.Columns().Status:     consts.VerificationStatusConsumed,
		dao.SysVerificationSession.Columns().ConsumedAt: gtime.Now(),
		dao.SysVerificationSession.Columns().UpdatedAt:  gtime.Now(),
	}).Update()
	return err
}

func buildToken(id, secret string) string {
	return fmt.Sprintf("%s.%s", id, secret)
}

func parseToken(token string) (string, string, error) {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid token")
	}
	return parts[0], parts[1], nil
}

func secretHash(secret string) string {
	sum := sha256.Sum256([]byte(secret + string(consts.RequestEncryptKey)))
	return hex.EncodeToString(sum[:])
}

func timeDurationSeconds(seconds int) time.Duration {
	if seconds <= 0 {
		seconds = 300
	}
	return time.Second * time.Duration(seconds)
}

func mergePayload(base map[string]any, extra map[string]any) map[string]any {
	result := make(map[string]any, len(base)+len(extra))
	for k, v := range base {
		result[k] = v
	}
	for k, v := range extra {
		result[k] = v
	}
	return result
}
