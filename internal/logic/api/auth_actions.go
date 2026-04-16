package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/passkey"
	"iTi-FrameGo/internal/library/social"
	"iTi-FrameGo/internal/library/totp"
	"iTi-FrameGo/internal/library/verification"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/authdto"
	utilcrypto "iTi-FrameGo/utility/crypto"
	"iTi-FrameGo/utility/errs"
	"net/url"
	"strings"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

func (s *sApiAuth) SendLink(ctx context.Context, in *authdto.SendLinkInp) (*authdto.AuthFlowResult, error) {
	if !verification.IsVerifiedToken(ctx, in.BotSessionToken, consts.VerificationCategoryBot, in.Scene) {
		return nil, errs.New(ierrs.ErrAuthVerificationRequired)
	}
	basic, err := config.GetBasic(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	domain := ""
	if basic != nil {
		domain = basic.Domain
	}
	if err = verification.SendEmailLink(ctx, &verification.SendProofInput{
		Scene:   in.Scene,
		Channel: consts.ProofChannelEmail,
		Target:  in.Email,
	}, "链接验证", func(ticket string) string {
		return strings.TrimRight(domain, "/") + "/auth/link?ticket=" + ticket
	}); err != nil {
		return nil, err
	}
	return &authdto.AuthFlowResult{Outcome: consts.AuthOutcomeAccepted}, nil
}

func (s *sApiAuth) ActivateEmail(ctx context.Context, in *authdto.ActivateEmailInp) (*authdto.AuthFlowResult, error) {
	proof, err := verification.VerifyEmailLink(ctx, consts.VerificationSceneAuthEmailActivate, in.Ticket)
	if err != nil {
		return nil, err
	}
	userID, err := s.resolveProofUserID(ctx, proof, "", "")
	if err != nil {
		return nil, err
	}
	now := gtime.Now()
	result, err := dao.SysUser.Ctx(ctx).WherePri(userID).Data(g.Map{
		dao.SysUser.Columns().ActivationRequired: 0,
		dao.SysUser.Columns().ActivatedAt:        now,
		dao.SysUser.Columns().EmailVerifiedAt:    now,
		dao.SysUser.Columns().UpdatedAt:          now,
	}).Update()
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	return &authdto.AuthFlowResult{Outcome: consts.AuthOutcomeAccepted}, nil
}

func (s *sApiAuth) ForgotPassword(ctx context.Context, in *authdto.ForgotPasswordInp) (*authdto.AuthFlowResult, error) {
	user, err := s.findUserBySubject(ctx, consts.DefaultUserType, "", in.Phone, in.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}

	nextAction := "open_reset_password_phone"
	if in.Email != "" {
		nextAction = "open_reset_password_email"
	}
	return &authdto.AuthFlowResult{
		Outcome:    consts.AuthOutcomeAccepted,
		Message:    "auth.password.account_confirmed",
		NextAction: nextAction,
	}, nil
}

func (s *sApiAuth) ResetPassword(ctx context.Context, in *authdto.ResetPasswordInp) (*authdto.AuthFlowResult, error) {
	var userID string
	if in.Ticket != "" {
		proof, err := verification.VerifyEmailLink(ctx, consts.VerificationSceneAuthPasswordForgot, in.Ticket)
		if err != nil {
			return nil, err
		}
		userID, err = s.resolveProofUserID(ctx, proof, in.Phone, in.Email)
		if err != nil {
			return nil, err
		}
	} else {
		target := in.Phone
		channel := consts.ProofChannelSMS
		if in.Email != "" {
			target = in.Email
			channel = consts.ProofChannelEmail
		}
		proof, err := verification.VerifyCode(ctx, consts.VerificationSceneAuthPasswordForgot, channel, target, in.Code)
		if err != nil {
			return nil, err
		}
		userID, err = s.resolveProofUserID(ctx, proof, in.Phone, in.Email)
		if err != nil {
			return nil, err
		}
	}
	hashed, err := utilcrypto.HashPassword(in.NewPassword)
	if err != nil {
		return nil, err
	}
	now := gtime.Now()
	result, err := dao.SysUser.Ctx(ctx).WherePri(userID).Data(g.Map{
		dao.SysUser.Columns().Password:          hashed,
		dao.SysUser.Columns().PasswordUpdatedAt: now,
		dao.SysUser.Columns().UpdatedAt:         now,
	}).Update()
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	return &authdto.AuthFlowResult{Outcome: consts.AuthOutcomeAccepted}, nil
}

func (s *sApiAuth) resolveProofUserID(ctx context.Context, proof *entity.SysVerificationProof, phone, email string) (string, error) {
	if proof == nil {
		return "", errs.New(ierrs.ErrAuthProofInvalid)
	}
	if proof.PayloadJson != nil {
		if userID := proof.PayloadJson.Get("userId").String(); userID != "" {
			return userID, nil
		}
	}

	var session *entity.SysVerificationSession
	if err := dao.SysVerificationSession.Ctx(ctx).
		Fields(dao.SysVerificationSession.Columns().UserId).
		WherePri(proof.SessionId).
		Scan(&session); err != nil {
		return "", errs.Wrap(ierrs.ErrDB, err)
	}
	if session != nil && session.UserId != "" {
		return session.UserId, nil
	}

	user, err := s.findUserBySubject(ctx, consts.DefaultUserType, "", phone, email)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", errs.New(ierrs.ErrUserNotFound)
	}
	return user.Id, nil
}

func (s *sApiAuth) SocialLogin(ctx context.Context, in *authdto.SocialLoginInp, userType string) (*authdto.AuthFlowResult, error) {
	userType = normalizeAuthUserType(userType)
	cfg, err := config.GetSocial(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	result, err := social.Login(ctx, cfg, in.ProviderKey, &social.LoginInput{
		Code:         in.Code,
		RedirectURI:  in.RedirectURI,
		State:        in.State,
		CodeVerifier: in.CodeVerifier,
		AppID:        in.AppId,
		Payload:      map[string]any(in.Payload),
	})
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthSocialProviderInvalid, err)
	}
	if result == nil || result.Principal == nil {
		return nil, errs.New(ierrs.ErrAuthSocialProviderInvalid)
	}

	var socialAccount *entity.SysUserSocial
	if err = dao.SysUserSocial.Ctx(ctx).
		Where(dao.SysUserSocial.Columns().ProviderKey, result.Principal.ProviderKey).
		Where(dao.SysUserSocial.Columns().AppId, result.Principal.AppID).
		Where(dao.SysUserSocial.Columns().Subject, result.Principal.Subject).
		Limit(1).
		Scan(&socialAccount); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if socialAccount != nil {
		var user *entity.SysUser
		if err = dao.SysUser.Ctx(ctx).WherePri(socialAccount.UserId).Scan(&user); err != nil {
			return nil, errs.Wrap(ierrs.ErrDB, err)
		}
		return s.completePrimaryAuth(ctx, user, userType, in.Device, consts.AuthLoginMethodSocial, consts.AuthLoginMethodSocial, result.Principal.ProviderKey)
	}

	var user *entity.SysUser
	switch {
	case result.Claims != nil && result.Claims.PhoneVerified && result.Claims.Phone != "":
		user, err = s.createVerifiedUser(ctx, userType, dao.SysUser.Columns().Phone, result.Claims.Phone, "")
	case result.Claims != nil && result.Claims.EmailVerified && result.Claims.Email != "":
		user, err = s.createVerifiedUser(ctx, userType, dao.SysUser.Columns().Email, result.Claims.Email, "")
	default:
		return &authdto.AuthFlowResult{
			Outcome: consts.AuthOutcomeBindRequired,
			BindPreview: &authdto.SocialBindPreview{
				ProviderKey: result.Principal.ProviderKey,
				Subject:     result.Principal.Subject,
			},
			NextAction: "open_bind_social",
		}, nil
	}
	if err != nil {
		return nil, err
	}
	if err = s.bindSocialAccount(ctx, user.Id, result); err != nil {
		return nil, err
	}
	return s.completePrimaryAuth(ctx, user, userType, in.Device, consts.AuthLoginMethodSocial, consts.AuthLoginMethodSocial, result.Principal.ProviderKey)
}

func (s *sApiAuth) SocialLoginStart(ctx context.Context, in *authdto.SocialLoginStartInp) (*authdto.SocialLoginStartModel, error) {
	cfg, err := config.GetSocial(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	provider := findAuthSocialProviderConfig(cfg, in.ProviderKey, in.AppId)
	if provider == nil || !provider.Enabled {
		return nil, errs.New(ierrs.ErrAuthSocialProviderInvalid)
	}
	connector := social.Get(in.ProviderKey)
	if connector == nil {
		return nil, errs.New(ierrs.ErrAuthSocialProviderInvalid)
	}
	redirectURI := strings.TrimSpace(in.RedirectURI)
	if redirectURI == "" {
		redirectURI = provider.RedirectURI
	}
	result := &authdto.SocialLoginStartModel{
		ProviderKey: in.ProviderKey,
		FlowType:    "code_exchange",
	}
	if connector.Capabilities().GenerateAuthorize {
		result.FlowType = "oauth_redirect"
		result.AuthorizeURL = buildAuthSocialAuthorizeURL(provider, in.ProviderKey, redirectURI, fmt.Sprintf("social:%s", in.ProviderKey))
	}
	return result, nil
}

func (s *sApiAuth) MFAChallengeSendCode(ctx context.Context, in *authdto.MFAChallengeSendCodeInp, userType string) error {
	session, err := verification.LoadStepUpSession(ctx, in.ChallengeToken)
	if err != nil {
		return err
	}
	if !s.isAllowedChallengeMethod(session, in.Method) {
		return errs.New(ierrs.ErrAuthMFATokenInvalid)
	}
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(session.UserId).Scan(&user); err != nil {
		return errs.Wrap(ierrs.ErrDB, err)
	}
	if user == nil {
		return errs.New(ierrs.ErrUserNotFound)
	}
	switch in.Method {
	case consts.VerificationMethodSMSCode:
		if user.Phone == "" || user.PhoneVerifiedAt == nil {
			return errs.New(ierrs.ErrAuthMFACodeInvalid)
		}
		return verification.SendCode(ctx, &verification.SendProofInput{
			Scene:   session.Scene,
			Channel: consts.ProofChannelSMS,
			Target:  user.Phone,
			UserID:  user.Id,
			Payload: map[string]any{"userId": user.Id},
		})
	case consts.VerificationMethodEmailCode:
		if user.Email == "" || user.EmailVerifiedAt == nil {
			return errs.New(ierrs.ErrAuthMFACodeInvalid)
		}
		return verification.SendCode(ctx, &verification.SendProofInput{
			Scene:   session.Scene,
			Channel: consts.ProofChannelEmail,
			Target:  user.Email,
			UserID:  user.Id,
			Payload: map[string]any{"userId": user.Id},
		})
	default:
		return errs.New(ierrs.ErrAuthMFACodeInvalid)
	}
}

func findAuthSocialProviderConfig(cfg *model.SocialConfig, key, appID string) *model.SocialProviderConfig {
	if cfg == nil {
		return nil
	}
	for _, item := range cfg.Providers {
		if item == nil || item.Key != key {
			continue
		}
		if appID == "" || item.AppID == "" || item.AppID == appID {
			return item
		}
	}
	return nil
}

func buildAuthSocialAuthorizeURL(provider *model.SocialProviderConfig, providerKey, redirectURI, state string) string {
	if provider == nil {
		return ""
	}
	redirect := url.QueryEscape(strings.TrimSpace(redirectURI))
	escapedState := url.QueryEscape(state)
	switch providerKey {
	case consts.SocialProviderQQOAuth:
		return fmt.Sprintf("https://graph.qq.com/oauth2.0/authorize?response_type=code&client_id=%s&redirect_uri=%s&state=%s", provider.ClientID, redirect, escapedState)
	case consts.SocialProviderWechatOAuth:
		scope := "snsapi_userinfo"
		if len(provider.Scopes) > 0 && provider.Scopes[0] != "" {
			scope = provider.Scopes[0]
		}
		return fmt.Sprintf("https://open.weixin.qq.com/connect/oauth2/authorize?appid=%s&redirect_uri=%s&response_type=code&scope=%s&state=%s#wechat_redirect", provider.AppID, redirect, scope, escapedState)
	case consts.SocialProviderDingTalkOAuth:
		return fmt.Sprintf("https://login.dingtalk.com/oauth2/auth?redirect_uri=%s&response_type=code&client_id=%s&scope=openid&prompt=consent&state=%s", redirect, provider.ClientID, escapedState)
	default:
		return ""
	}
}

func (s *sApiAuth) MFAVerify(ctx context.Context, in *authdto.MFAVerifyInp, userType string) (*authdto.AuthFlowResult, error) {
	userType = normalizeAuthUserType(userType)
	session, err := verification.LoadStepUpSession(ctx, in.ChallengeToken)
	if err != nil {
		return nil, err
	}
	if session.Scene != consts.VerificationSceneAuthMFA {
		return nil, errs.New(ierrs.ErrAuthMFATokenInvalid)
	}
	if !s.isAllowedChallengeMethod(session, in.Method) {
		return nil, errs.New(ierrs.ErrAuthMFATokenInvalid)
	}
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(session.UserId).Scan(&user); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}

	var verified bool
	switch in.Method {
	case consts.VerificationMethodSMSCode:
		if user.Phone == "" || user.PhoneVerifiedAt == nil {
			return nil, errs.New(ierrs.ErrAuthMFACodeInvalid)
		}
		_, err = verification.VerifyCode(ctx, session.Scene, consts.ProofChannelSMS, user.Phone, in.Code)
		verified = err == nil
	case consts.VerificationMethodEmailCode:
		if user.Email == "" || user.EmailVerifiedAt == nil {
			return nil, errs.New(ierrs.ErrAuthMFACodeInvalid)
		}
		_, err = verification.VerifyCode(ctx, session.Scene, consts.ProofChannelEmail, user.Email, in.Code)
		verified = err == nil
	case consts.VerificationMethodTOTP:
		secret, err := s.loadTotpSecret(ctx, session.UserId)
		if err != nil {
			return nil, err
		}
		verified = totp.Validate(in.Code, secret)
	case consts.VerificationMethodRecoveryCode:
		verified, err = s.useRecoveryCode(ctx, session.UserId, in.RecoveryCode)
		if err != nil {
			return nil, err
		}
	case consts.VerificationMethodPasskey:
		cfg, err := config.GetSocial(ctx)
		if err != nil {
			return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
		}
		result, err := passkey.FinishLogin(ctx, cfg.Passkey, &passkey.FinishLoginInput{
			SessionID: in.PasskeySessionID,
			Response:  in.PasskeyResponse,
		})
		if err != nil {
			return nil, errs.Wrap(ierrs.ErrAuthPasskeyNotReady, err)
		}
		if gconv.String(result["userId"]) != session.UserId {
			return nil, errs.New(ierrs.ErrAuthMFATokenInvalid)
		}
		_, _ = dao.SysUserPasskey.Ctx(ctx).
			Where(dao.SysUserPasskey.Columns().UserId, session.UserId).
			Where(dao.SysUserPasskey.Columns().CredentialId, gconv.String(result["credentialId"])).
			Data(g.Map{
				dao.SysUserPasskey.Columns().SignCount:  gconv.Int64(result["signCount"]),
				dao.SysUserPasskey.Columns().LastUsedAt: gtime.Now(),
				dao.SysUserPasskey.Columns().UpdatedAt:  gtime.Now(),
			}).Update()
		verified = true
	default:
		return nil, errs.New(ierrs.ErrAuthMFACodeInvalid)
	}
	if !verified {
		return nil, errs.New(ierrs.ErrAuthMFACodeInvalid)
	}
	if _, err = verification.MarkStepUpVerified(ctx, in.ChallengeToken); err != nil {
		return nil, err
	}

	state := session.StateJson
	var (
		loginMethod   = consts.AuthLoginMethodPassword
		primaryFactor = consts.AuthLoginMethodPassword
		providerKey   string
		device        string
	)
	if state != nil {
		loginMethod = state.Get("loginMethod").String()
		primaryFactor = state.Get("primaryFactor").String()
		providerKey = state.Get("providerKey").String()
		device = state.Get("device").String()
	}
	return s.issueTokenResult(ctx, user, userType, device, loginMethod, primaryFactor, providerKey)
}

func (s *sApiAuth) MFAPasskeyOptions(ctx context.Context, challengeToken, userType string) (*passkey.BeginLoginResult, error) {
	session, err := verification.LoadStepUpSession(ctx, challengeToken)
	if err != nil {
		session, err = verification.LoadOperationSession(ctx, challengeToken)
		if err != nil {
			return nil, err
		}
	}
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(session.UserId).Scan(&user); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	cfg, err := config.GetSocial(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	rows, err := s.loadUserPasskeys(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	return passkey.BeginLogin(ctx, cfg.Passkey, &passkey.BeginLoginInput{
		UserID:      user.Id,
		Username:    user.Username,
		DisplayName: firstAuthNonEmpty(user.Realname, user.Username),
		Credentials: passkey.FromEntities(rows),
	})
}

func (s *sApiAuth) AccountClosureCancel(ctx context.Context, in *authdto.AccountClosureCancelInp, userType string) (*authdto.AuthFlowResult, error) {
	userType = normalizeAuthUserType(userType)
	session, err := verification.LoadStepUpSession(ctx, in.ChallengeToken)
	if err != nil {
		return nil, err
	}
	if session.Scene != consts.VerificationSceneAuthClosureCancel {
		return nil, errs.New(ierrs.ErrAuthMFATokenInvalid)
	}
	if !s.isAllowedChallengeMethod(session, in.Method) {
		return nil, errs.New(ierrs.ErrAuthMFATokenInvalid)
	}
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(session.UserId).Scan(&user); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}

	var verified bool
	switch in.Method {
	case consts.VerificationMethodSMSCode:
		if user.Phone == "" || user.PhoneVerifiedAt == nil {
			return nil, errs.New(ierrs.ErrAuthMFACodeInvalid)
		}
		_, err = verification.VerifyCode(ctx, session.Scene, consts.ProofChannelSMS, user.Phone, in.Code)
		verified = err == nil
	case consts.VerificationMethodEmailCode:
		if user.Email == "" || user.EmailVerifiedAt == nil {
			return nil, errs.New(ierrs.ErrAuthMFACodeInvalid)
		}
		_, err = verification.VerifyCode(ctx, session.Scene, consts.ProofChannelEmail, user.Email, in.Code)
		verified = err == nil
	case consts.VerificationMethodTOTP:
		secret, err := s.loadTotpSecret(ctx, session.UserId)
		if err != nil {
			return nil, err
		}
		verified = totp.Validate(in.Code, secret)
	case consts.VerificationMethodRecoveryCode:
		verified, err = s.useRecoveryCode(ctx, session.UserId, in.RecoveryCode)
		if err != nil {
			return nil, err
		}
	case consts.VerificationMethodPasskey:
		cfg, err := config.GetSocial(ctx)
		if err != nil {
			return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
		}
		result, err := passkey.FinishLogin(ctx, cfg.Passkey, &passkey.FinishLoginInput{
			SessionID: in.PasskeySessionID,
			Response:  in.PasskeyResponse,
		})
		if err != nil {
			return nil, errs.Wrap(ierrs.ErrAuthPasskeyNotReady, err)
		}
		if gconv.String(result["userId"]) != session.UserId {
			return nil, errs.New(ierrs.ErrAuthMFATokenInvalid)
		}
		_, _ = dao.SysUserPasskey.Ctx(ctx).
			Where(dao.SysUserPasskey.Columns().UserId, session.UserId).
			Where(dao.SysUserPasskey.Columns().CredentialId, gconv.String(result["credentialId"])).
			Data(g.Map{
				dao.SysUserPasskey.Columns().SignCount:  gconv.Int64(result["signCount"]),
				dao.SysUserPasskey.Columns().LastUsedAt: gtime.Now(),
				dao.SysUserPasskey.Columns().UpdatedAt:  gtime.Now(),
			}).Update()
		verified = true
	default:
		return nil, errs.New(ierrs.ErrAuthMFACodeInvalid)
	}
	if err != nil {
		return nil, err
	}
	if !verified {
		return nil, errs.New(ierrs.ErrAuthMFACodeInvalid)
	}
	if _, err = verification.MarkStepUpVerified(ctx, in.ChallengeToken); err != nil {
		return nil, err
	}
	if err = s.cancelAccountClosure(ctx, user.Id); err != nil {
		return nil, err
	}

	state := session.StateJson
	loginMethod := consts.AuthLoginMethodPassword
	primaryFactor := consts.AuthLoginMethodPassword
	providerKey := ""
	device := in.Device
	if state != nil {
		loginMethod = firstAuthNonEmpty(state.Get("loginMethod").String(), loginMethod)
		primaryFactor = firstAuthNonEmpty(state.Get("primaryFactor").String(), primaryFactor)
		providerKey = state.Get("providerKey").String()
		device = firstAuthNonEmpty(device, state.Get("device").String())
	}
	return s.issueTokenResult(ctx, user, userType, device, loginMethod, primaryFactor, providerKey)
}

func (s *sApiAuth) PasskeyLoginOptions(ctx context.Context, in *authdto.PasskeyLoginOptionsInp, userType string) (*passkey.BeginLoginResult, error) {
	cfg, err := config.GetSocial(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	if in.Username == "" && in.Phone == "" && in.Email == "" {
		return passkey.BeginDiscoverableLogin(ctx, cfg.Passkey)
	}
	user, err := s.findUserBySubject(ctx, normalizeAuthUserType(userType), in.Username, in.Phone, in.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	rows, err := s.loadUserPasskeys(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	return passkey.BeginLogin(ctx, cfg.Passkey, &passkey.BeginLoginInput{
		UserID:      user.Id,
		Username:    user.Username,
		DisplayName: firstAuthNonEmpty(user.Realname, user.Username),
		Credentials: passkey.FromEntities(rows),
	})
}

func (s *sApiAuth) PasskeyLoginVerify(ctx context.Context, in *authdto.PasskeyLoginVerifyInp, userType string) (*authdto.AuthFlowResult, error) {
	cfg, err := config.GetSocial(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	var result map[string]any
	if passkey.IsDiscoverableSession(ctx, in.SessionID) {
		result, err = passkey.FinishDiscoverableLogin(ctx, cfg.Passkey, &passkey.FinishLoginInput{
			SessionID: in.SessionID,
			Response:  in.Response,
		}, func(rawID, userHandle []byte) (*passkey.DiscoverableAccount, error) {
			return s.loadDiscoverablePasskeyAccount(ctx, rawID, userHandle)
		})
	} else {
		result, err = passkey.FinishLogin(ctx, cfg.Passkey, &passkey.FinishLoginInput{
			SessionID: in.SessionID,
			Response:  in.Response,
		})
	}
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthPasskeyNotReady, err)
	}
	userID := gconv.String(result["userId"])
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(userID).Scan(&user); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	_, _ = dao.SysUserPasskey.Ctx(ctx).
		Where(dao.SysUserPasskey.Columns().UserId, userID).
		Where(dao.SysUserPasskey.Columns().CredentialId, gconv.String(result["credentialId"])).
		Data(g.Map{
			dao.SysUserPasskey.Columns().SignCount:  gconv.Int64(result["signCount"]),
			dao.SysUserPasskey.Columns().LastUsedAt: gtime.Now(),
			dao.SysUserPasskey.Columns().UpdatedAt:  gtime.Now(),
		}).Update()
	return s.completePrimaryAuth(ctx, user, normalizeAuthUserType(userType), in.Device, consts.AuthLoginMethodPasskey, consts.AuthLoginMethodPasskey, "")
}

func (s *sApiAuth) loadDiscoverablePasskeyAccount(ctx context.Context, rawID, userHandle []byte) (*passkey.DiscoverableAccount, error) {
	userID := string(userHandle)
	if userID == "" {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	var user *entity.SysUser
	if err := dao.SysUser.Ctx(ctx).WherePri(userID).Limit(1).Scan(&user); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	rows, err := s.loadUserPasskeys(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &passkey.DiscoverableAccount{
		UserID:      userID,
		Username:    user.Username,
		DisplayName: firstAuthNonEmpty(user.Realname, user.Username),
		Credentials: passkey.FromEntities(rows),
	}, nil
}

func (s *sApiAuth) bindSocialAccount(ctx context.Context, userID string, result *social.Result) error {
	if result == nil || result.Principal == nil {
		return errs.New(ierrs.ErrAuthSocialProviderInvalid)
	}
	record := &entity.SysUserSocial{
		Id:           guid.S(),
		UserId:       userID,
		ProviderKey:  result.Principal.ProviderKey,
		ProviderType: result.Principal.ProviderType,
		AppId:        result.Principal.AppID,
		Subject:      result.Principal.Subject,
		OpenId:       result.Principal.OpenID,
		UnionId:      result.Principal.UnionID,
		BoundAt:      gtime.Now(),
		LastLoginAt:  gtime.Now(),
		Status:       1,
		CreatedAt:    gtime.Now(),
		UpdatedAt:    gtime.Now(),
	}
	if result.Profile != nil {
		record.Nickname = result.Profile.Nickname
		record.Avatar = result.Profile.Avatar
		record.ProfileJson = gjson.New(result.Profile)
	}
	if result.Claims != nil {
		record.ClaimsJson = gjson.New(result.Claims)
	}
	_, err := dao.SysUserSocial.Ctx(ctx).Data(record).Insert()
	return err
}

func (s *sApiAuth) loadTotpSecret(ctx context.Context, userID string) (string, error) {
	var security *entity.SysUserSecurity
	if err := dao.SysUserSecurity.Ctx(ctx).Where(dao.SysUserSecurity.Columns().UserId, userID).Limit(1).Scan(&security); err != nil {
		return "", errs.Wrap(ierrs.ErrDB, err)
	}
	if security == nil || security.TotpSecretEncrypted == "" {
		return "", errs.New(ierrs.ErrAuthMFACodeInvalid)
	}
	raw, err := base64.StdEncoding.DecodeString(security.TotpSecretEncrypted)
	if err != nil {
		return "", err
	}
	decrypted, err := utilcrypto.AesECBDecrypt(raw, consts.RequestEncryptKey)
	if err != nil {
		return "", err
	}
	return string(decrypted), nil
}

func (s *sApiAuth) useRecoveryCode(ctx context.Context, userID, code string) (bool, error) {
	if code == "" {
		return false, nil
	}
	var recoveryCodes []*entity.SysUserRecoveryCode
	if err := dao.SysUserRecoveryCode.Ctx(ctx).
		Where(dao.SysUserRecoveryCode.Columns().UserId, userID).
		Where(dao.SysUserRecoveryCode.Columns().Status, 1).
		Scan(&recoveryCodes); err != nil {
		return false, errs.Wrap(ierrs.ErrDB, err)
	}
	for _, item := range recoveryCodes {
		if item == nil || item.CodeHash != securitySecretHash(code) {
			continue
		}
		_, err := dao.SysUserRecoveryCode.Ctx(ctx).WherePri(item.Id).Data(g.Map{
			dao.SysUserRecoveryCode.Columns().Status:    2,
			dao.SysUserRecoveryCode.Columns().UsedAt:    gtime.Now(),
			dao.SysUserRecoveryCode.Columns().UpdatedAt: gtime.Now(),
		}).Update()
		return err == nil, err
	}
	return false, nil
}

func securitySecretHash(secret string) string {
	sum := sha256.Sum256([]byte(secret + string(consts.RequestEncryptKey)))
	return hex.EncodeToString(sum[:])
}

func (s *sApiAuth) loadUserPasskeys(ctx context.Context, userID string) ([]*entity.SysUserPasskey, error) {
	rows := make([]*entity.SysUserPasskey, 0)
	if err := dao.SysUserPasskey.Ctx(ctx).
		Where(dao.SysUserPasskey.Columns().UserId, userID).
		Where(dao.SysUserPasskey.Columns().Status, 1).
		Scan(&rows); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	return rows, nil
}

func firstAuthNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
