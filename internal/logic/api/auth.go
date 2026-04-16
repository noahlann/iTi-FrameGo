package api

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/account"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/library/verification"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/authdto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/crypto"
	"iTi-FrameGo/utility/errs"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

type sApiAuth struct{}

func NewApiAuth() *sApiAuth {
	return &sApiAuth{}
}

func init() {
	service.RegisterApiAuth(NewApiAuth())
}

func (s *sApiAuth) PasswordLogin(ctx context.Context, in *authdto.PasswordLoginInp, userType string) (res *authdto.AuthFlowResult, err error) {
	userType = normalizeAuthUserType(userType)
	if err = s.ensureBotSatisfied(ctx, in.BotSessionToken, consts.VerificationSceneAuthLogin); err != nil {
		return nil, err
	}
	user, err := s.findUserBySubject(ctx, userType, in.Username, in.Phone, in.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	ok, err := crypto.VerifyPassword(in.Password, user.Password)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrUserDescryptErr, err)
	}
	if !ok {
		return nil, errs.New(ierrs.ErrUserPasswordErr)
	}
	return s.completePrimaryAuth(ctx, user, userType, in.Device, consts.AuthLoginMethodPassword, consts.AuthLoginMethodPassword, "")
}

func (s *sApiAuth) CodeLogin(ctx context.Context, in *authdto.CodeLoginInp, userType string) (res *authdto.AuthFlowResult, err error) {
	userType = normalizeAuthUserType(userType)
	if err = s.ensureBotSatisfied(ctx, in.BotSessionToken, consts.VerificationSceneAuthLogin); err != nil {
		return nil, err
	}
	identifierType, identifierValue, proofChannel := subjectFromCodeInput(in.Phone, in.Email)
	if _, err = verification.VerifyCode(ctx, consts.VerificationSceneAuthLogin, proofChannel, identifierValue, in.Code); err != nil {
		return nil, err
	}

	user, err := s.findUserBySubject(ctx, userType, "", in.Phone, in.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		cfg, err2 := config.GetAuth(ctx)
		if err2 != nil {
			return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err2)
		}
		if !cfg.LoginAutoRegister {
			return nil, errs.New(ierrs.ErrUserNotFound)
		}
		user, err = s.createVerifiedUser(ctx, userType, identifierType, identifierValue, "")
		if err != nil {
			return nil, err
		}
	}
	return s.completePrimaryAuth(ctx, user, userType, in.Device, consts.AuthLoginMethodCode, proofChannel, "")
}

func (s *sApiAuth) Register(ctx context.Context, in *authdto.RegisterInp, userType string) (res *authdto.AuthFlowResult, err error) {
	userType = normalizeAuthUserType(userType)
	if err = s.ensureBotSatisfied(ctx, in.BotSessionToken, consts.VerificationSceneAuthRegister); err != nil {
		return nil, err
	}

	var user *entity.SysUser
	switch {
	case in.Code != "":
		user, err = s.registerByCode(ctx, in, userType)
	case in.Password != "":
		user, err = s.registerByPassword(ctx, in, userType)
	default:
		err = errs.New(ierrs.ErrAuthProofInvalid)
	}
	if err != nil {
		return nil, err
	}

	cfg, err := config.GetAuth(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	if user.ActivationRequired == 1 {
		return s.activationRequiredResult(user), nil
	}
	if cfg.RegisterAutoLogin {
		return s.completePrimaryAuth(ctx, user, userType, in.Device, consts.AuthLoginMethodPassword, consts.AuthLoginMethodPassword, "")
	}
	return &authdto.AuthFlowResult{
		Outcome:      consts.AuthOutcomeAccepted,
		AccountState: s.buildAccountState(user),
		Message:      "register.accepted",
	}, nil
}

func (s *sApiAuth) RefreshToken(ctx context.Context, in *authdto.RefreshTokenInp, userType string) (res *authdto.TokenModel, err error) {
	userType = normalizeAuthUserType(userType)
	issued, err := token.RefreshToken(ctx, in.RefreshToken, userType)
	if err != nil {
		return nil, errs.WrapIfNoCode(ierrs.ErrAuthLoginFailed, err)
	}
	return buildTokenModel(issued), nil
}

func (s *sApiAuth) Logout(ctx context.Context) {
	if err := token.LogoutCurrent(ctx); err != nil {
		glog.Debugf(ctx, "登出失败，跳过。err:%+v", err)
	}
}

func (s *sApiAuth) completePrimaryAuth(ctx context.Context, user *entity.SysUser, userType, device, loginMethod, primaryFactor, providerKey string) (*authdto.AuthFlowResult, error) {
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	if user.Status != consts.StatusEnabled {
		return nil, errs.New(ierrs.ErrUserDisabled)
	}
	if user.ActivationRequired == 1 && user.ActivatedAt == nil {
		return s.activationRequiredResult(user), nil
	}
	security, err := s.loadUserSecurity(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	if loginMethod == consts.AuthLoginMethodPassword && security != nil && security.PasswordLoginDisabled == 1 {
		return nil, errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.password.login.disable.invalid"))
	}
	if security != nil && security.AccountClosureStatus == consts.AccountClosureStatusPending {
		methods, err := s.loadAuthStepUpMethods(ctx, user, security)
		if err != nil {
			return nil, err
		}
		var challenge *authdto.ChallengeModel
		if len(methods) > 0 {
			stepUp, err := verification.StartStepUp(ctx, consts.VerificationSceneAuthClosureCancel, user.Id, "", methods, map[string]any{
				"loginMethod":   loginMethod,
				"primaryFactor": primaryFactor,
				"providerKey":   providerKey,
				"device":        device,
				"maskedTarget":  maskUserTarget(user),
			}, 600)
			if err != nil {
				return nil, err
			}
			challenge = &authdto.ChallengeModel{
				ChallengeToken: stepUp.ChallengeToken,
				Methods:        methods,
				ExpiresAt:      stepUp.ExpiresAt,
				MaskedTarget:   maskUserTarget(user),
			}
		}
		return &authdto.AuthFlowResult{
			Outcome:      consts.AuthOutcomeClosurePending,
			Challenge:    challenge,
			AccountState: s.buildAccountState(user),
			ClosureState: s.buildClosureState(security),
			NextAction:   "open_account_closure_cancel",
		}, nil
	}
	if user.MfaEnabled == 1 && loginMethod != consts.AuthLoginMethodPasskey {
		methods, err := s.loadAuthStepUpMethods(ctx, user, security)
		if err != nil {
			return nil, err
		}
		if len(methods) == 0 {
			return nil, errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.mfa.method.required"))
		}
		stepUp, err := verification.StartStepUp(ctx, consts.VerificationSceneAuthMFA, user.Id, "", methods, map[string]any{
			"loginMethod":   loginMethod,
			"primaryFactor": primaryFactor,
			"providerKey":   providerKey,
			"device":        device,
			"maskedTarget":  maskUserTarget(user),
		}, 600)
		if err != nil {
			return nil, err
		}
		return &authdto.AuthFlowResult{
			Outcome: consts.AuthOutcomeMFARequired,
			Challenge: &authdto.ChallengeModel{
				ChallengeToken: stepUp.ChallengeToken,
				Methods:        methods,
				ExpiresAt:      stepUp.ExpiresAt,
				MaskedTarget:   maskUserTarget(user),
			},
			AccountState: s.buildAccountState(user),
			NextAction:   "open_mfa_challenge",
		}, nil
	}
	return s.issueTokenResult(ctx, user, userType, device, loginMethod, primaryFactor, providerKey)
}

func (s *sApiAuth) issueTokenResult(ctx context.Context, user *entity.SysUser, userType, device, loginMethod, primaryFactor, providerKey string) (*authdto.AuthFlowResult, error) {
	issued, err := token.IssueToken(ctx, user.Id, userType, device)
	if err != nil {
		return nil, errs.WrapIfNoCode(ierrs.ErrAuthLoginFailed, err)
	}
	now := gtime.Now()
	_, _ = dao.SysUser.Ctx(ctx).WherePri(user.Id).Data(g.Map{
		dao.SysUser.Columns().LastLoginAt:     now,
		dao.SysUser.Columns().LastLoginMethod: loginMethod,
		dao.SysUser.Columns().UpdatedAt:       now,
	}).Update()
	service.SysLoginLog().Push(ctx, &systemdto.LoginLogPushInp{
		UserId:        user.Id,
		Subject:       loginSubject(user),
		Method:        loginMethod,
		PrimaryFactor: primaryFactor,
		ProviderKey:   providerKey,
		Device:        device,
		Response:      buildTokenModel(issued),
	})
	return &authdto.AuthFlowResult{
		Outcome:      consts.AuthOutcomeTokenIssued,
		Token:        buildTokenModel(issued),
		AccountState: s.buildAccountState(user),
	}, nil
}

func (s *sApiAuth) ensureBotSatisfied(ctx context.Context, botSessionToken, scene string) error {
	authCfg, err := config.GetAuth(ctx)
	if err != nil {
		return errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	if !authCfg.LoginCaptcha && !authCfg.RegisterCaptcha {
		return nil
	}
	if botSessionToken == "" {
		return errs.New(ierrs.ErrAuthVerificationRequired)
	}
	if verification.IsVerifiedToken(ctx, botSessionToken, consts.VerificationCategoryBot, scene) {
		return nil
	}
	return errs.New(ierrs.ErrAuthVerificationRequired)
}

func (s *sApiAuth) findUserBySubject(ctx context.Context, userType, username, phone, email string) (*entity.SysUser, error) {
	var user *entity.SysUser
	model := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Type, userType)
	switch {
	case username != "":
		model = model.Where(dao.SysUser.Columns().Username, username)
	case phone != "":
		model = model.Where(dao.SysUser.Columns().Phone, phone)
	case email != "":
		model = model.Where(dao.SysUser.Columns().Email, email)
	default:
		return nil, nil
	}
	if err := model.Limit(1).Scan(&user); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	return user, nil
}

func (s *sApiAuth) registerByCode(ctx context.Context, in *authdto.RegisterInp, userType string) (*entity.SysUser, error) {
	identifierType, identifierValue, proofChannel := subjectFromCodeInput(in.Phone, in.Email)
	if _, err := verification.VerifyCode(ctx, consts.VerificationSceneAuthRegister, proofChannel, identifierValue, in.Code); err != nil {
		return nil, err
	}
	return s.createVerifiedUser(ctx, userType, identifierType, identifierValue, in.Username)
}

func (s *sApiAuth) registerByPassword(ctx context.Context, in *authdto.RegisterInp, userType string) (*entity.SysUser, error) {
	user := &entity.SysUser{
		Id:                guid.S(),
		Type:              userType,
		Username:          account.NormalizeUsername(in.Username),
		Phone:             in.Phone,
		Email:             in.Email,
		Password:          in.Password,
		Realname:          "",
		Avatar:            "",
		Gender:            string(consts.GenderSecure),
		Status:            consts.StatusEnabled,
		RegisterSource:    consts.AuthLoginMethodPassword,
		Desc:              "auth register",
		Remark:            "",
		PasswordUpdatedAt: gtime.Now(),
	}
	if in.Email != "" && in.Code == "" {
		user.ActivationRequired = 1
	}
	if err := service.SysUser().Create(ctx, &systemdto.UserCreateInp{SysUser: user}); err != nil {
		return nil, err
	}
	if user.ActivationRequired == 1 && user.Email != "" {
		_ = s.sendActivationLink(ctx, user)
	}
	return user, nil
}

func (s *sApiAuth) createVerifiedUser(ctx context.Context, userType, identifierType, identifierValue, username string) (*entity.SysUser, error) {
	normalizedUsername, err := s.resolveRegisterUsername(ctx, userType, username)
	if err != nil {
		return nil, err
	}
	user := &entity.SysUser{
		Id:                 guid.S(),
		Type:               userType,
		Username:           normalizedUsername,
		Password:           "",
		Realname:           "",
		Avatar:             "",
		Gender:             string(consts.GenderSecure),
		Status:             consts.StatusEnabled,
		RegisterSource:     identifierType,
		Desc:               "verified auto register",
		Remark:             "",
		ActivatedAt:        gtime.Now(),
		ActivationRequired: 0,
	}
	switch identifierType {
	case dao.SysUser.Columns().Phone:
		user.Phone = identifierValue
		user.PhoneVerifiedAt = gtime.Now()
	case dao.SysUser.Columns().Email:
		user.Email = identifierValue
		user.EmailVerifiedAt = gtime.Now()
	default:
		if user.Username == "" {
			user.Username = identifierValue
		}
	}
	if err := service.SysUser().Create(ctx, &systemdto.UserCreateInp{SysUser: user}); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *sApiAuth) sendActivationLink(ctx context.Context, user *entity.SysUser) error {
	if user == nil || user.Email == "" {
		return nil
	}
	basic, err := config.GetBasic(ctx)
	if err != nil {
		return err
	}
	domain := ""
	if basic != nil {
		domain = basic.Domain
	}
	return verification.SendEmailLink(ctx, &verification.SendProofInput{
		Scene:   consts.VerificationSceneAuthEmailActivate,
		Channel: consts.ProofChannelEmail,
		Target:  user.Email,
		UserID:  user.Id,
		Payload: map[string]any{
			"userId": user.Id,
			"email":  user.Email,
		},
	}, "激活您的账号", func(ticket string) string {
		return fmt.Sprintf("%s/auth/activate-email?ticket=%s", strings.TrimRight(domain, "/"), ticket)
	})
}

func (s *sApiAuth) resolveRegisterUsername(ctx context.Context, userType, preferred string) (string, error) {
	preferred = account.NormalizeUsername(preferred)
	if preferred != "" {
		return preferred, nil
	}
	return s.generateAvailableUsername(ctx, userType)
}

func (s *sApiAuth) generateAvailableUsername(ctx context.Context, userType string) (string, error) {
	for range 10 {
		candidate := account.NewGeneratedUsername()
		exists, err := dao.SysUser.Ctx(ctx).
			Where(dao.SysUser.Columns().Type, userType).
			Where(dao.SysUser.Columns().Username, candidate).
			Exist()
		if err != nil {
			return "", errs.Wrap(ierrs.ErrDB, err)
		}
		if !exists {
			return candidate, nil
		}
	}
	return "", errs.New(ierrs.ErrUserExists)
}

func (s *sApiAuth) activationRequiredResult(user *entity.SysUser) *authdto.AuthFlowResult {
	return &authdto.AuthFlowResult{
		Outcome:      consts.AuthOutcomeActivationNeeded,
		AccountState: s.buildAccountState(user),
		NextAction:   "open_activation_notice",
	}
}

func (s *sApiAuth) buildAccountState(user *entity.SysUser) *authdto.AccountStateModel {
	if user == nil {
		return nil
	}
	return &authdto.AccountStateModel{
		ActivationRequired: user.ActivationRequired == 1 && user.ActivatedAt == nil,
		ActivatedAt:        user.ActivatedAt,
		EmailVerifiedAt:    user.EmailVerifiedAt,
		PhoneVerifiedAt:    user.PhoneVerifiedAt,
		MFAEnabled:         user.MfaEnabled == 1,
	}
}

func normalizeAuthUserType(userType string) string {
	if userType == "" {
		return consts.DefaultUserType
	}
	return userType
}

func buildTokenModel(issued *token.AuthResult) *authdto.TokenModel {
	if issued == nil {
		return nil
	}
	return &authdto.TokenModel{
		SaTokenModel: &authdto.SaTokenModel{
			Token:            issued.Token,
			TokenName:        issued.TokenName,
			AutoRenew:        issued.AutoRenew,
			ExpiresIn:        issued.ExpiresIn,
			UserType:         issued.UserType,
			Device:           issued.Device,
			RefreshToken:     issued.RefreshToken,
			RefreshExpiresIn: issued.RefreshExpiresIn,
		},
	}
}

func subjectFromCodeInput(phone, email string) (identifierType, identifierValue, channel string) {
	if phone != "" {
		return dao.SysUser.Columns().Phone, phone, consts.ProofChannelSMS
	}
	return dao.SysUser.Columns().Email, email, consts.ProofChannelEmail
}

func maskUserTarget(user *entity.SysUser) string {
	if user == nil {
		return ""
	}
	if user.Phone != "" {
		if len(user.Phone) > 7 {
			return user.Phone[:3] + "****" + user.Phone[len(user.Phone)-4:]
		}
		return user.Phone
	}
	if user.Email != "" {
		parts := strings.SplitN(user.Email, "@", 2)
		if len(parts) == 2 && len(parts[0]) > 1 {
			return parts[0][:1] + "***@" + parts[1]
		}
		return user.Email
	}
	return user.Username
}

func loginSubject(user *entity.SysUser) string {
	if user == nil {
		return ""
	}
	if user.Email != "" {
		return user.Email
	}
	if user.Phone != "" {
		return user.Phone
	}
	return user.Username
}
