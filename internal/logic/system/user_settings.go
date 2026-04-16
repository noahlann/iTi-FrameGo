package system

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/account"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/passkey"
	"iTi-FrameGo/internal/library/social"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/library/verification"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/apidto"
	"iTi-FrameGo/internal/model/model/systemdto"
	utilcrypto "iTi-FrameGo/utility/crypto"
	"iTi-FrameGo/utility/errs"
	"net/url"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

var usernameCooldownScheduleDays = []int{7, 15, 30, 60, 90}

var allowedUserOperationScenes = map[string]struct{}{
	consts.VerificationSceneUserChangeUsername: {},
	consts.VerificationSceneUserReplacePhone:   {},
	consts.VerificationSceneUserReplaceEmail:   {},
	consts.VerificationSceneUserUnbindPhone:    {},
	consts.VerificationSceneUserUnbindEmail:    {},
	consts.VerificationSceneUserUnbindSocial:   {},
	consts.VerificationSceneUserDisableTotp:    {},
	consts.VerificationSceneUserRegenRecovery:  {},
	consts.VerificationSceneUserDeletePasskey:  {},
	consts.VerificationSceneUserDisablePwd:     {},
	consts.VerificationSceneUserChangePassword: {},
	consts.VerificationSceneUserRequestClosure: {},
}

func (s *sSysUser) SettingsOverview(ctx context.Context) (*apidto.UserSettingsOverviewModel, error) {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return nil, err
	}
	fullUser := token.GetFullUser(ctx)
	security, err := s.ensureUserSecurity(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	socials, err := s.loadUserSocialBindings(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	passkeys, err := s.loadUserPasskeys(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	providers, err := s.SocialProviderList(ctx)
	if err != nil {
		return nil, err
	}
	methods, err := s.availableStepUpMethods(ctx, user, security)
	if err != nil {
		return nil, err
	}
	recoverySummary, err := s.buildRecoveryCodesSummary(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	attributeGroups, err := s.loadSelfServiceAttributeGroups(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	auditPreview, err := s.buildLoginAuditPreview(ctx, user.Id)
	if err != nil {
		return nil, err
	}

	items := make([]*apidto.UserSettingsSocialBindingModel, 0, len(socials))
	for _, item := range socials {
		if item == nil {
			continue
		}
		items = append(items, &apidto.UserSettingsSocialBindingModel{
			Id:          item.Id,
			ProviderKey: item.ProviderKey,
			DisplayName: socialProviderDisplayName(item.ProviderKey),
			Nickname:    item.Nickname,
			Avatar:      item.Avatar,
			Subject:     item.Subject,
			BoundAt:     item.BoundAt,
			LastLoginAt: item.LastLoginAt,
		})
	}

	passkeyModels := make([]*apidto.UserSettingsPasskeyModel, 0, len(passkeys))
	for _, item := range passkeys {
		if item == nil {
			continue
		}
		passkeyModels = append(passkeyModels, &apidto.UserSettingsPasskeyModel{
			CredentialId: item.CredentialId,
			DisplayName:  item.DisplayName,
			DeviceType:   item.DeviceType,
			LastUsedAt:   item.LastUsedAt,
			CreatedAt:    item.CreatedAt,
		})
	}

	return &apidto.UserSettingsOverviewModel{
		Header: &apidto.UserSettingsHeaderModel{
			Avatar:          user.Avatar,
			Description:     user.Desc,
			DisplayName:     firstNonEmpty(user.Realname, user.Username),
			LastLoginAt:     user.LastLoginAt,
			LastLoginMethod: user.LastLoginMethod,
			Roles:           s.buildHeaderRoles(fullUser),
			UserId:          user.Id,
			Username:        user.Username,
		},
		Summary: &apidto.UserSettingsSummaryModel{
			ContactsCard: &apidto.UserSettingsSummaryContactsModel{
				Email: maskEmail(user.Email),
				Phone: maskPhone(user.Phone),
			},
			SecurityAssessment: s.buildSecurityAssessment(user, security, passkeys),
			AccessCard: &apidto.UserSettingsAccessCardModel{
				LastLoginMethod: user.LastLoginMethod,
				LinkedDevices:   len(passkeys),
			},
		},
		Profile: &apidto.UserSettingsProfileModel{
			Username:                    user.Username,
			Realname:                    user.Realname,
			Avatar:                      user.Avatar,
			Bio:                         user.Bio,
			Gender:                      user.Gender,
			UsernameChangeCount:         security.UsernameChangeCount,
			UsernameChangeCooldownUntil: security.UsernameCooldownUntil,
			NextUsernameCooldownDays:    nextUsernameCooldownDays(security.UsernameChangeCount),
			Attributes:                  attributeGroups,
		},
		Contacts: &apidto.UserSettingsContactsModel{
			Phone: &apidto.UserSettingsContactModel{
				Type:        "phone",
				Value:       user.Phone,
				MaskedValue: maskPhone(user.Phone),
				Bound:       user.Phone != "",
				VerifiedAt:  user.PhoneVerifiedAt,
			},
			Email: &apidto.UserSettingsContactModel{
				Type:        "email",
				Value:       user.Email,
				MaskedValue: maskEmail(user.Email),
				Bound:       user.Email != "",
				VerifiedAt:  user.EmailVerifiedAt,
			},
			SocialProviders: providers,
			Socials:         items,
		},
		Security: &apidto.UserSettingsSecurityModel{
			MFAEnabled:            user.MfaEnabled == 1,
			PreferredStepupMethod: security.PreferredStepupMethod,
			AvailableMethods:      methods,
			PasswordLoginDisabled: security.PasswordLoginDisabled == 1,
			LastLoginMethod:       user.LastLoginMethod,
			LastLoginAt:           user.LastLoginAt,
			Totp: &apidto.UserSettingsTotpModel{
				Enabled:    security.TotpVerifiedAt != nil,
				VerifiedAt: security.TotpVerifiedAt,
				Label:      security.TotpLabel,
			},
			Passkeys:      passkeyModels,
			RecoveryCodes: recoverySummary,
		},
		AuditPreview: auditPreview,
		Closure:      buildClosureModel(security),
	}, nil
}

func (s *sSysUser) SocialProviderList(ctx context.Context) ([]*apidto.UserSettingsSocialProviderModel, error) {
	cfg, err := config.GetSocial(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	list := make([]*apidto.UserSettingsSocialProviderModel, 0, len(cfg.Providers))
	for _, provider := range cfg.Providers {
		if provider == nil {
			continue
		}
		connector := social.Get(provider.Key)
		capabilities := social.CapabilitySet{}
		if connector != nil {
			capabilities = connector.Capabilities()
		}
		list = append(list, &apidto.UserSettingsSocialProviderModel{
			ProviderKey:          provider.Key,
			ProviderType:         inferProviderType(provider.Key),
			DisplayName:          socialProviderDisplayName(provider.Key),
			Enabled:              provider.Enabled,
			SupportsAuthorize:    capabilities.GenerateAuthorize,
			SupportsCodeExchange: capabilities.ExchangeCode || capabilities.MiniAppSession,
		})
	}
	return list, nil
}

func (s *sSysUser) UpdateSettingsProfile(ctx context.Context, in *apidto.UserSettingsProfileUpdateInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	data := g.Map{}
	if in.Realname != nil {
		data[dao.SysUser.Columns().Realname] = strings.TrimSpace(*in.Realname)
	}
	if in.Avatar != nil {
		data[dao.SysUser.Columns().Avatar] = strings.TrimSpace(*in.Avatar)
	}
	if in.Bio != nil {
		data[dao.SysUser.Columns().Bio] = strings.TrimSpace(*in.Bio)
	}
	if in.Gender != nil {
		data[dao.SysUser.Columns().Gender] = strings.TrimSpace(*in.Gender)
	}
	if len(data) == 0 {
		return nil
	}
	data[dao.SysUser.Columns().UpdatedAt] = gtime.Now()
	if _, err = dao.SysUser.Ctx(ctx).WherePri(user.Id).Data(data).Update(); err != nil {
		return errs.Wrap(ierrs.GenericUpdateFailed("个人资料"), err)
	}
	return token.ClearUserSession(ctx, user.Id)
}

func (s *sSysUser) ChangeOwnUsername(ctx context.Context, in *apidto.UserSettingsUsernameChangeInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	if _, err = verification.ConsumeVerifiedOperation(ctx, in.OperationToken, consts.VerificationSceneUserChangeUsername); err != nil {
		return err
	}
	security, err := s.ensureUserSecurity(ctx, user.Id)
	if err != nil {
		return err
	}
	if security.UsernameCooldownUntil != nil && security.UsernameCooldownUntil.After(gtime.Now()) {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.username.cooldown"))
	}
	username := account.NormalizeUsername(in.Username)
	if username == "" {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.username.required"))
	}
	if username == user.Username {
		return nil
	}
	if err = s.CheckDuplicated(ctx, &systemdto.UserCheckDuplicatedInp{
		Id:       user.Id,
		Type:     user.Type,
		Username: &username,
	}); err != nil {
		return err
	}
	now := gtime.Now()
	nextCount := security.UsernameChangeCount + 1
	cooldownUntil := now.Add(time.Hour * 24 * time.Duration(cooldownDaysForChange(nextCount)))
	return dao.SysUser.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err = dao.SysUser.Ctx(ctx).TX(tx).WherePri(user.Id).Data(g.Map{
			dao.SysUser.Columns().Username:  username,
			dao.SysUser.Columns().UpdatedAt: now,
		}).Update(); err != nil {
			return errs.Wrap(ierrs.GenericUpdateFailed("用户名"), err)
		}
		if _, err = dao.SysUserSecurity.Ctx(ctx).TX(tx).WherePri(security.Id).Data(g.Map{
			dao.SysUserSecurity.Columns().UsernameChangeCount:   nextCount,
			dao.SysUserSecurity.Columns().UsernameChangedAt:     now,
			dao.SysUserSecurity.Columns().UsernameCooldownUntil: cooldownUntil,
			dao.SysUserSecurity.Columns().UpdatedAt:             now,
		}).Update(); err != nil {
			return errs.Wrap(ierrs.GenericUpdateFailed("用户名"), err)
		}
		return nil
	})
}

func (s *sSysUser) SendPhoneCode(ctx context.Context, in *apidto.UserSettingsPhoneCodeSendInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	switch in.Action {
	case apidto.UserContactActionBind:
		if user.Phone != "" && user.PhoneVerifiedAt != nil {
			return errs.New(ierrs.ErrUserPhoneBindExists)
		}
		return s.StartPhoneChange(ctx, &apidto.UserSettingsPhoneStartInp{Phone: in.Phone})
	case apidto.UserContactActionReplace:
		if user.Phone == "" || user.PhoneVerifiedAt == nil {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.phone.required"))
		}
		if err = s.ensureVerifiedOperationToken(ctx, in.OperationToken, consts.VerificationSceneUserReplacePhone, user.Id); err != nil {
			return err
		}
		return s.StartPhoneChange(ctx, &apidto.UserSettingsPhoneStartInp{
			Phone:          in.Phone,
			OperationToken: in.OperationToken,
		})
	default:
		return errs.New(ierrs.ErrAuthProofInvalid)
	}
}

func (s *sSysUser) UpdateOwnPhone(ctx context.Context, in *apidto.UserSettingsPhoneUpdateInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	switch in.Action {
	case apidto.UserContactActionBind:
		if user.Phone != "" && user.PhoneVerifiedAt != nil {
			return errs.New(ierrs.ErrUserPhoneBindExists)
		}
		return s.ConfirmPhoneChange(ctx, &apidto.UserSettingsPhoneConfirmInp{
			Phone: in.Phone,
			Code:  in.Code,
		})
	case apidto.UserContactActionReplace:
		if user.Phone == "" || user.PhoneVerifiedAt == nil {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.phone.required"))
		}
		return s.ConfirmPhoneChange(ctx, &apidto.UserSettingsPhoneConfirmInp{
			Phone:          in.Phone,
			Code:           in.Code,
			OperationToken: in.OperationToken,
		})
	case apidto.UserContactActionUnbind:
		if user.Phone == "" || user.PhoneVerifiedAt == nil {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.phone.required"))
		}
		return s.DeleteOwnPhone(ctx, &apidto.UserSettingsPhoneDeleteInp{
			OperationToken: in.OperationToken,
		})
	default:
		return errs.New(ierrs.ErrAuthProofInvalid)
	}
}

func (s *sSysUser) StartPhoneChange(ctx context.Context, in *apidto.UserSettingsPhoneStartInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	if err = s.CheckDuplicated(ctx, &systemdto.UserCheckDuplicatedInp{
		Id:    user.Id,
		Type:  user.Type,
		Phone: &in.Phone,
	}); err != nil {
		return err
	}
	return verification.SendCode(ctx, &verification.SendProofInput{
		Scene:   consts.VerificationSceneUserBindPhone,
		Channel: consts.ProofChannelSMS,
		Target:  in.Phone,
		UserID:  user.Id,
		Payload: map[string]any{"userId": user.Id},
	})
}

func (s *sSysUser) ConfirmPhoneChange(ctx context.Context, in *apidto.UserSettingsPhoneConfirmInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	if user.Phone != "" {
		if _, err = verification.ConsumeVerifiedOperation(ctx, in.OperationToken, consts.VerificationSceneUserReplacePhone); err != nil {
			return err
		}
	}
	if _, err = verification.VerifyCode(ctx, consts.VerificationSceneUserBindPhone, consts.ProofChannelSMS, in.Phone, in.Code); err != nil {
		return err
	}
	if err = s.CheckDuplicated(ctx, &systemdto.UserCheckDuplicatedInp{
		Id:    user.Id,
		Type:  user.Type,
		Phone: &in.Phone,
	}); err != nil {
		return err
	}
	now := gtime.Now()
	_, err = dao.SysUser.Ctx(ctx).WherePri(user.Id).Data(g.Map{
		dao.SysUser.Columns().Phone:           in.Phone,
		dao.SysUser.Columns().PhoneVerifiedAt: now,
		dao.SysUser.Columns().UpdatedAt:       now,
	}).Update()
	return errs.Wrap(ierrs.GenericUpdateFailed("手机号"), err)
}

func (s *sSysUser) StartPhoneUnbind(ctx context.Context, in *apidto.UserSettingsPhoneUnbindStartInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	if user.Phone == "" || user.PhoneVerifiedAt == nil {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.phone.required"))
	}
	return verification.SendCode(ctx, &verification.SendProofInput{
		Scene:   consts.VerificationSceneUserUnbindPhone,
		Channel: consts.ProofChannelSMS,
		Target:  user.Phone,
		UserID:  user.Id,
		Payload: map[string]any{"userId": user.Id},
	})
}

func (s *sSysUser) DeleteOwnPhone(ctx context.Context, in *apidto.UserSettingsPhoneDeleteInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	if user.Phone == "" || user.PhoneVerifiedAt == nil {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.phone.required"))
	}
	switch {
	case strings.TrimSpace(in.OperationToken) != "":
		if _, err = verification.ConsumeVerifiedOperation(ctx, in.OperationToken, consts.VerificationSceneUserUnbindPhone); err != nil {
			return err
		}
	case strings.TrimSpace(in.Code) != "":
		if _, err = verification.VerifyCode(ctx, consts.VerificationSceneUserUnbindPhone, consts.ProofChannelSMS, user.Phone, in.Code); err != nil {
			return err
		}
	default:
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.verification.required"))
	}
	security, err := s.ensureUserSecurity(ctx, user.Id)
	if err != nil {
		return err
	}
	if err = s.ensureContactRemovalAllowed(ctx, user, security, "phone"); err != nil {
		return err
	}
	_, err = dao.SysUser.Ctx(ctx).WherePri(user.Id).Data(g.Map{
		dao.SysUser.Columns().Phone:           "",
		dao.SysUser.Columns().PhoneVerifiedAt: nil,
		dao.SysUser.Columns().UpdatedAt:       gtime.Now(),
	}).Update()
	return errs.Wrap(ierrs.GenericUpdateFailed("手机号"), err)
}

func (s *sSysUser) SendEmailCode(ctx context.Context, in *apidto.UserSettingsEmailCodeSendInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	switch in.Action {
	case apidto.UserContactActionBind:
		if user.Email != "" && user.EmailVerifiedAt != nil {
			return errs.New(ierrs.ErrUserEmailBindExists)
		}
		return s.StartEmailChange(ctx, &apidto.UserSettingsEmailStartInp{Email: in.Email})
	case apidto.UserContactActionReplace:
		if user.Email == "" || user.EmailVerifiedAt == nil {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.email.required"))
		}
		if err = s.ensureVerifiedOperationToken(ctx, in.OperationToken, consts.VerificationSceneUserReplaceEmail, user.Id); err != nil {
			return err
		}
		return s.StartEmailChange(ctx, &apidto.UserSettingsEmailStartInp{
			Email:          in.Email,
			OperationToken: in.OperationToken,
		})
	default:
		return errs.New(ierrs.ErrAuthProofInvalid)
	}
}

func (s *sSysUser) StartEmailChange(ctx context.Context, in *apidto.UserSettingsEmailStartInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	if err = s.CheckDuplicated(ctx, &systemdto.UserCheckDuplicatedInp{
		Id:    user.Id,
		Type:  user.Type,
		Email: &in.Email,
	}); err != nil {
		return err
	}
	return verification.SendCode(ctx, &verification.SendProofInput{
		Scene:   consts.VerificationSceneUserBindEmail,
		Channel: consts.ProofChannelEmail,
		Target:  in.Email,
		UserID:  user.Id,
		Payload: map[string]any{"userId": user.Id},
	})
}

func (s *sSysUser) ConfirmEmailChange(ctx context.Context, in *apidto.UserSettingsEmailConfirmInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	if user.Email != "" {
		if _, err = verification.ConsumeVerifiedOperation(ctx, in.OperationToken, consts.VerificationSceneUserReplaceEmail); err != nil {
			return err
		}
	}
	if _, err = verification.VerifyCode(ctx, consts.VerificationSceneUserBindEmail, consts.ProofChannelEmail, in.Email, in.Code); err != nil {
		return err
	}
	if err = s.CheckDuplicated(ctx, &systemdto.UserCheckDuplicatedInp{
		Id:    user.Id,
		Type:  user.Type,
		Email: &in.Email,
	}); err != nil {
		return err
	}
	now := gtime.Now()
	_, err = dao.SysUser.Ctx(ctx).WherePri(user.Id).Data(g.Map{
		dao.SysUser.Columns().Email:           in.Email,
		dao.SysUser.Columns().EmailVerifiedAt: now,
		dao.SysUser.Columns().UpdatedAt:       now,
	}).Update()
	return errs.Wrap(ierrs.GenericUpdateFailed("邮箱"), err)
}

func (s *sSysUser) UpdateOwnEmail(ctx context.Context, in *apidto.UserSettingsEmailUpdateInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	switch in.Action {
	case apidto.UserContactActionBind:
		if user.Email != "" && user.EmailVerifiedAt != nil {
			return errs.New(ierrs.ErrUserEmailBindExists)
		}
		return s.ConfirmEmailChange(ctx, &apidto.UserSettingsEmailConfirmInp{
			Email: in.Email,
			Code:  in.Code,
		})
	case apidto.UserContactActionReplace:
		if user.Email == "" || user.EmailVerifiedAt == nil {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.email.required"))
		}
		return s.ConfirmEmailChange(ctx, &apidto.UserSettingsEmailConfirmInp{
			Email:          in.Email,
			Code:           in.Code,
			OperationToken: in.OperationToken,
		})
	case apidto.UserContactActionUnbind:
		if user.Email == "" || user.EmailVerifiedAt == nil {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.email.required"))
		}
		return s.DeleteOwnEmail(ctx, &apidto.UserSettingsEmailDeleteInp{
			OperationToken: in.OperationToken,
		})
	default:
		return errs.New(ierrs.ErrAuthProofInvalid)
	}
}

func (s *sSysUser) StartEmailUnbind(ctx context.Context, in *apidto.UserSettingsEmailUnbindStartInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	if user.Email == "" || user.EmailVerifiedAt == nil {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.email.required"))
	}
	return verification.SendCode(ctx, &verification.SendProofInput{
		Scene:   consts.VerificationSceneUserUnbindEmail,
		Channel: consts.ProofChannelEmail,
		Target:  user.Email,
		UserID:  user.Id,
		Payload: map[string]any{"userId": user.Id},
	})
}

func (s *sSysUser) DeleteOwnEmail(ctx context.Context, in *apidto.UserSettingsEmailDeleteInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	if user.Email == "" || user.EmailVerifiedAt == nil {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.email.required"))
	}
	switch {
	case strings.TrimSpace(in.OperationToken) != "":
		if _, err = verification.ConsumeVerifiedOperation(ctx, in.OperationToken, consts.VerificationSceneUserUnbindEmail); err != nil {
			return err
		}
	case strings.TrimSpace(in.Code) != "":
		if _, err = verification.VerifyCode(ctx, consts.VerificationSceneUserUnbindEmail, consts.ProofChannelEmail, user.Email, in.Code); err != nil {
			return err
		}
	default:
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.verification.required"))
	}
	security, err := s.ensureUserSecurity(ctx, user.Id)
	if err != nil {
		return err
	}
	if err = s.ensureContactRemovalAllowed(ctx, user, security, "email"); err != nil {
		return err
	}
	_, err = dao.SysUser.Ctx(ctx).WherePri(user.Id).Data(g.Map{
		dao.SysUser.Columns().Email:           "",
		dao.SysUser.Columns().EmailVerifiedAt: nil,
		dao.SysUser.Columns().UpdatedAt:       gtime.Now(),
	}).Update()
	return errs.Wrap(ierrs.GenericUpdateFailed("邮箱"), err)
}

func (s *sSysUser) SocialBindStart(ctx context.Context, in *apidto.UserSettingsSocialBindStartInp) (*apidto.UserSettingsSocialBindStartModel, error) {
	cfg, err := config.GetSocial(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	provider := findSocialProviderConfig(cfg, in.ProviderKey, in.AppID)
	if provider == nil || !provider.Enabled {
		return nil, errs.New(ierrs.ErrAuthSocialProviderInvalid)
	}
	connector := social.Get(in.ProviderKey)
	if connector == nil {
		return nil, errs.New(ierrs.ErrAuthSocialProviderInvalid)
	}
	state := fmt.Sprintf("bind:%s:%s", in.ProviderKey, guid.S())
	redirectURI := strings.TrimSpace(in.RedirectURI)
	if redirectURI == "" {
		redirectURI = provider.RedirectURI
	}
	result := &apidto.UserSettingsSocialBindStartModel{
		ProviderKey: in.ProviderKey,
		FlowType:    "code_exchange",
	}
	if connector.Capabilities().GenerateAuthorize {
		result.FlowType = "oauth_redirect"
		result.AuthorizeURL = buildSocialAuthorizeURL(provider, in.ProviderKey, redirectURI, state)
	}
	return result, nil
}

func (s *sSysUser) SocialBindComplete(ctx context.Context, in *apidto.UserSettingsSocialBindCompleteInp) error {
	user := token.GetFullUser(ctx)
	if user == nil {
		return errs.New(ierrs.ErrUserNotFound)
	}
	socialCfg, err := config.GetSocial(ctx)
	if err != nil {
		return errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
	}
	result, err := social.Login(ctx, socialCfg, in.ProviderKey, &social.LoginInput{
		Code:         in.Code,
		RedirectURI:  in.RedirectURI,
		State:        in.State,
		CodeVerifier: in.CodeVerifier,
		AppID:        in.AppID,
	})
	if err != nil {
		return errs.Wrap(ierrs.ErrAuthSocialProviderInvalid, err)
	}
	if result == nil || result.Principal == nil {
		return errs.New(ierrs.ErrAuthSocialProviderInvalid)
	}
	var exists *entity.SysUserSocial
	if err = dao.SysUserSocial.Ctx(ctx).
		Where(dao.SysUserSocial.Columns().ProviderKey, result.Principal.ProviderKey).
		Where(dao.SysUserSocial.Columns().AppId, result.Principal.AppID).
		Where(dao.SysUserSocial.Columns().Subject, result.Principal.Subject).
		Limit(1).
		Scan(&exists); err != nil {
		return errs.Wrap(ierrs.ErrDB, err)
	}
	if exists != nil && exists.UserId != user.Id {
		return errs.New(ierrs.ErrUserSocialExists)
	}
	if exists != nil && exists.UserId == user.Id {
		return nil
	}
	return s.bindSocialAccount(ctx, user.Id, result)
}

func (s *sSysUser) SecurityUnbindSocialV2(ctx context.Context, in *apidto.UserSettingsSocialUnbindInp) error {
	user := token.GetFullUser(ctx)
	if user == nil {
		return errs.New(ierrs.ErrUserNotFound)
	}
	if _, err := verification.ConsumeVerifiedOperation(ctx, in.OperationToken, consts.VerificationSceneUserUnbindSocial); err != nil {
		return err
	}
	_, err := dao.SysUserSocial.Ctx(ctx).
		Where(dao.SysUserSocial.Columns().UserId, user.Id).
		Where(dao.SysUserSocial.Columns().ProviderKey, in.ProviderKey).
		Delete()
	return errs.Wrap(ierrs.ErrDB, err)
}

func (s *sSysUser) UpdateLoginPreferences(ctx context.Context, in *apidto.UserSettingsLoginPreferencesUpdateInp) ([]string, error) {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return nil, err
	}
	security, err := s.ensureUserSecurity(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	if in.OperationToken != "" {
		scene := consts.VerificationSceneBusinessSensitive
		if in.PasswordLoginDisabled != nil && *in.PasswordLoginDisabled {
			scene = consts.VerificationSceneUserDisablePwd
		}
		if _, err = verification.ConsumeVerifiedOperation(ctx, in.OperationToken, scene); err != nil {
			return nil, err
		}
	}
	methods, err := s.availableStepUpMethods(ctx, user, security)
	if err != nil {
		return nil, err
	}
	dataUser := g.Map{}
	dataSecurity := g.Map{}
	if in.MFAEnabled != nil {
		if *in.MFAEnabled && len(methods) == 0 {
			return nil, errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.mfa.method.required"))
		}
		dataUser[dao.SysUser.Columns().MfaEnabled] = boolToInt(*in.MFAEnabled)
	}
	if in.PreferredStepupMethod != "" {
		if !containsString(methods, in.PreferredStepupMethod) {
			return nil, errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.stepup.method.invalid"))
		}
		dataSecurity[dao.SysUserSecurity.Columns().PreferredStepupMethod] = in.PreferredStepupMethod
	}
	if in.PasswordLoginDisabled != nil {
		if *in.PasswordLoginDisabled {
			ok, err := s.canDisablePasswordLogin(ctx, user, security)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.password.login.disable.invalid"))
			}
			dataSecurity[dao.SysUserSecurity.Columns().PasswordLoginDisabled] = 1
			dataSecurity[dao.SysUserSecurity.Columns().PasswordLoginDisabledAt] = gtime.Now()
		} else {
			dataSecurity[dao.SysUserSecurity.Columns().PasswordLoginDisabled] = 0
			dataSecurity[dao.SysUserSecurity.Columns().PasswordLoginDisabledAt] = nil
		}
	}

	var generatedCodes []string
	if in.MFAEnabled != nil && *in.MFAEnabled {
		summary, err := s.buildRecoveryCodesSummary(ctx, user.Id)
		if err != nil {
			return nil, err
		}
		if summary == nil || summary.RemainingCount == 0 {
			generatedCodes, err = s.regenerateRecoveryCodesByUser(ctx, user.Id)
			if err != nil {
				return nil, err
			}
		}
	}

	now := gtime.Now()
	if len(dataUser) > 0 {
		dataUser[dao.SysUser.Columns().UpdatedAt] = now
		if _, err = dao.SysUser.Ctx(ctx).WherePri(user.Id).Data(dataUser).Update(); err != nil {
			return nil, errs.Wrap(ierrs.GenericUpdateFailed("登录偏好"), err)
		}
	}
	if len(dataSecurity) > 0 {
		dataSecurity[dao.SysUserSecurity.Columns().UpdatedAt] = now
		if _, err = dao.SysUserSecurity.Ctx(ctx).WherePri(security.Id).Data(dataSecurity).Update(); err != nil {
			return nil, errs.Wrap(ierrs.GenericUpdateFailed("登录偏好"), err)
		}
	}
	return generatedCodes, token.ClearUserSession(ctx, user.Id)
}

func (s *sSysUser) ChangeOwnPassword(ctx context.Context, in *apidto.UserSettingsPasswordChangeInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	if in.CurrentPassword == "" && in.OperationToken == "" {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.verification.required"))
	}
	if in.CurrentPassword != "" {
		ok, err := utilcrypto.VerifyPassword(in.CurrentPassword, user.Password)
		if err != nil {
			return errs.Wrap(ierrs.GenericUpdateFailed("密码"), err)
		}
		if !ok {
			return errs.New(ierrs.ErrUserPasswordErr)
		}
	} else {
		if _, err = verification.ConsumeVerifiedOperation(ctx, in.OperationToken, consts.VerificationSceneUserChangePassword); err != nil {
			return err
		}
	}
	password, err := utilcrypto.HashPassword(in.NewPassword)
	if err != nil {
		return err
	}
	now := gtime.Now()
	if _, err = dao.SysUser.Ctx(ctx).WherePri(user.Id).Data(g.Map{
		dao.SysUser.Columns().Password:          password,
		dao.SysUser.Columns().PasswordUpdatedAt: now,
		dao.SysUser.Columns().UpdatedAt:         now,
	}).Update(); err != nil {
		return errs.Wrap(ierrs.GenericUpdateFailed("密码"), err)
	}
	_ = token.KickOut(ctx, user.Id)
	return nil
}

func (s *sSysUser) PasskeyUpdate(ctx context.Context, in *apidto.UserSettingsPasskeyUpdateInp) error {
	user := token.GetFullUser(ctx)
	if user == nil {
		return errs.New(ierrs.ErrUserNotFound)
	}
	_, err := dao.SysUserPasskey.Ctx(ctx).
		Where(dao.SysUserPasskey.Columns().UserId, user.Id).
		Where(dao.SysUserPasskey.Columns().CredentialId, in.CredentialId).
		Data(g.Map{
			dao.SysUserPasskey.Columns().DisplayName: strings.TrimSpace(in.DisplayName),
			dao.SysUserPasskey.Columns().UpdatedAt:   gtime.Now(),
		}).Update()
	return errs.Wrap(ierrs.GenericUpdateFailed("通行密钥"), err)
}

func (s *sSysUser) RequestAccountClosure(ctx context.Context, in *apidto.UserSettingsAccountClosureRequestInp) (*apidto.UserSettingsClosureModel, error) {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return nil, err
	}
	if _, err = verification.ConsumeVerifiedOperation(ctx, in.OperationToken, consts.VerificationSceneUserRequestClosure); err != nil {
		return nil, err
	}
	security, err := s.ensureUserSecurity(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	now := gtime.Now()
	effectiveAt := now.AddDate(0, 0, 90)
	if _, err = dao.SysUserSecurity.Ctx(ctx).WherePri(security.Id).Data(g.Map{
		dao.SysUserSecurity.Columns().AccountClosureStatus:      consts.AccountClosureStatusPending,
		dao.SysUserSecurity.Columns().AccountClosureRequestedAt: now,
		dao.SysUserSecurity.Columns().AccountClosureEffectiveAt: effectiveAt,
		dao.SysUserSecurity.Columns().AccountClosureCancelledAt: nil,
		dao.SysUserSecurity.Columns().AccountClosureReason:      strings.TrimSpace(in.Reason),
		dao.SysUserSecurity.Columns().UpdatedAt:                 now,
	}).Update(); err != nil {
		return nil, errs.Wrap(ierrs.GenericUpdateFailed("账号注销"), err)
	}
	_ = token.KickOut(ctx, user.Id)
	security.AccountClosureStatus = consts.AccountClosureStatusPending
	security.AccountClosureRequestedAt = now
	security.AccountClosureEffectiveAt = effectiveAt
	security.AccountClosureCancelledAt = nil
	security.AccountClosureReason = strings.TrimSpace(in.Reason)
	return buildClosureModel(security), nil
}

func (s *sSysUser) SettingsAttributes(ctx context.Context) ([]*apidto.UserSettingsAttributeGroupModel, error) {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return nil, err
	}
	return s.loadSelfServiceAttributeGroups(ctx, user.Id)
}

func (s *sSysUser) UpdateSettingsAttribute(ctx context.Context, in *apidto.UserSettingsAttributeUpdateInp) error {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return err
	}
	var attr *entity.SysUserAttribute
	if err = dao.SysUserAttribute.Ctx(ctx).
		WherePri(in.Id).
		Where(dao.SysUserAttribute.Columns().UserId, user.Id).
		Where(dao.SysUserAttribute.Columns().SelfServiceEditable, 1).
		Limit(1).
		Scan(&attr); err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("用户属性"), err)
	}
	if attr == nil {
		return errs.New(ierrs.ErrUserAttributeNotFound)
	}
	data := g.Map{}
	if in.AttrValue != nil {
		data[dao.SysUserAttribute.Columns().AttrValue] = strings.TrimSpace(*in.AttrValue)
	}
	if len(data) == 0 {
		return nil
	}
	data[dao.SysUserAttribute.Columns().UpdatedAt] = gtime.Now()
	_, err = dao.SysUserAttribute.Ctx(ctx).WherePri(attr.Id).Data(data).Update()
	return errs.Wrap(ierrs.GenericUpdateFailed("用户属性"), err)
}

func (s *sSysUser) SettingsAuditLoginPage(ctx context.Context, in *apidto.UserSettingsLoginAuditPageInp) (list []*apidto.UserSettingsLoginAuditRecordModel, total int, err error) {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return nil, 0, err
	}
	page := in.Page
	pageSize := in.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	rows := make([]*entity.SysLoginLog, 0)
	model := dao.SysLoginLog.Ctx(ctx).
		Where(dao.SysLoginLog.Columns().UserId, user.Id).
		OrderDesc(dao.SysLoginLog.Columns().LoginAt)
	if err = model.Page(page, pageSize).ScanAndCount(&rows, &total, false); err != nil {
		return nil, 0, errs.Wrap(ierrs.GenericQueryFailed("登录审计"), err)
	}
	list = make([]*apidto.UserSettingsLoginAuditRecordModel, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		location := ""
		if row.ProvinceId != 0 || row.CityId != 0 || row.AreaId != 0 {
			location = fmt.Sprintf("%d/%d/%d", row.ProvinceId, row.CityId, row.AreaId)
		}
		list = append(list, &apidto.UserSettingsLoginAuditRecordModel{
			Id:          row.Id,
			LoginAt:     row.LoginAt,
			Device:      row.Device,
			LoginMethod: row.LoginMethod,
			LoginIp:     row.LoginIp,
			Location:    location,
			UserAgent:   row.UserAgent,
		})
	}
	return list, total, nil
}

func (s *sSysUser) StartOperationVerification(ctx context.Context, in *apidto.VerificationOperationStartInp) (*apidto.VerificationOperationStartModel, error) {
	if !isAllowedUserOperationScene(in.Scene) {
		return nil, errs.New(ierrs.ErrAuthProofInvalid)
	}
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return nil, err
	}
	security, err := s.ensureUserSecurity(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	methods, err := s.availableStepUpMethods(ctx, user, security)
	if err != nil {
		return nil, err
	}
	if !containsString(methods, in.Method) {
		return nil, errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.stepup.method.invalid"))
	}
	maskedTarget := ""
	switch in.Method {
	case consts.VerificationMethodSMSCode:
		if user.Phone == "" || user.PhoneVerifiedAt == nil {
			return nil, errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.phone.required"))
		}
		if err = verification.SendCode(ctx, &verification.SendProofInput{
			Scene:   in.Scene,
			Channel: consts.ProofChannelSMS,
			Target:  user.Phone,
			UserID:  user.Id,
			Payload: map[string]any{"userId": user.Id},
		}); err != nil {
			return nil, err
		}
		maskedTarget = maskPhone(user.Phone)
	case consts.VerificationMethodEmailCode:
		if user.Email == "" || user.EmailVerifiedAt == nil {
			return nil, errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.email.required"))
		}
		if err = verification.SendCode(ctx, &verification.SendProofInput{
			Scene:   in.Scene,
			Channel: consts.ProofChannelEmail,
			Target:  user.Email,
			UserID:  user.Id,
			Payload: map[string]any{"userId": user.Id},
		}); err != nil {
			return nil, err
		}
		maskedTarget = maskEmail(user.Email)
	case consts.VerificationMethodTOTP:
		maskedTarget = security.TotpLabel
	case consts.VerificationMethodRecoveryCode:
		maskedTarget = "recovery_code"
	case consts.VerificationMethodPasskey:
		maskedTarget = "passkey"
	}
	result, err := verification.StartOperation(ctx, in.Scene, user.Id, "", in.Method, map[string]any{
		"maskedTarget": maskedTarget,
	}, 600)
	if err != nil {
		return nil, err
	}
	return &apidto.VerificationOperationStartModel{
		ChallengeToken: result.ChallengeToken,
		Method:         in.Method,
		MaskedTarget:   maskedTarget,
		ExpiresAt:      result.ExpiresAt,
	}, nil
}

func (s *sSysUser) VerifyOperation(ctx context.Context, in *apidto.VerificationOperationVerifyInp) (*apidto.VerificationOperationVerifyModel, error) {
	user, err := s.getCurrentSettingsUser(ctx)
	if err != nil {
		return nil, err
	}
	session, err := verification.LoadOperationSession(ctx, in.ChallengeToken)
	if err != nil {
		return nil, err
	}
	if !isAllowedUserOperationScene(session.Scene) {
		return nil, errs.New(ierrs.ErrAuthProofInvalid)
	}
	if session.UserId != user.Id {
		return nil, errs.New(ierrs.ErrAuthMFATokenInvalid)
	}
	verified, err := s.verifyUserStepUpMethod(ctx, user, session.Scene, in.Method, in.Code, in.RecoveryCode, in.PasskeySessionID, in.PasskeyResponse)
	if err != nil {
		return nil, err
	}
	if !verified {
		return nil, errs.New(ierrs.ErrAuthMFACodeInvalid)
	}
	if _, err = verification.MarkOperationVerified(ctx, in.ChallengeToken); err != nil {
		return nil, err
	}
	security, err := s.ensureUserSecurity(ctx, user.Id)
	if err == nil {
		_, _ = dao.SysUserSecurity.Ctx(ctx).WherePri(security.Id).Data(g.Map{
			dao.SysUserSecurity.Columns().LastStepupAt: gtime.Now(),
			dao.SysUserSecurity.Columns().UpdatedAt:    gtime.Now(),
		}).Update()
	}
	return &apidto.VerificationOperationVerifyModel{
		OperationToken: in.ChallengeToken,
		Method:         in.Method,
	}, nil
}

func (s *sSysUser) getCurrentSettingsUser(ctx context.Context) (*entity.SysUser, error) {
	user := token.GetFullUser(ctx)
	if user == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	var current *entity.SysUser
	if err := dao.SysUser.Ctx(ctx).WherePri(user.Id).Limit(1).Scan(&current); err != nil {
		return nil, errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
	}
	if current == nil {
		return nil, errs.New(ierrs.ErrUserNotFound)
	}
	return current, nil
}

func (s *sSysUser) ensureUserSecurity(ctx context.Context, userID string) (*entity.SysUserSecurity, error) {
	var security *entity.SysUserSecurity
	if err := dao.SysUserSecurity.Ctx(ctx).Where(dao.SysUserSecurity.Columns().UserId, userID).Limit(1).Scan(&security); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if security != nil {
		return security, nil
	}
	now := gtime.Now()
	security = &entity.SysUserSecurity{
		Id:                   guid.S(),
		UserId:               userID,
		AccountClosureStatus: consts.AccountClosureStatusNone,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	if _, err := dao.SysUserSecurity.Ctx(ctx).Data(security).Insert(); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	return security, nil
}

func (s *sSysUser) loadUserSocialBindings(ctx context.Context, userID string) ([]*entity.SysUserSocial, error) {
	rows := make([]*entity.SysUserSocial, 0)
	if err := dao.SysUserSocial.Ctx(ctx).
		Where(dao.SysUserSocial.Columns().UserId, userID).
		Where(dao.SysUserSocial.Columns().Status, 1).
		Scan(&rows); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	return rows, nil
}

func (s *sSysUser) buildRecoveryCodesSummary(ctx context.Context, userID string) (*apidto.UserSettingsRecoveryCodesModel, error) {
	var rows []*entity.SysUserRecoveryCode
	if err := dao.SysUserRecoveryCode.Ctx(ctx).
		Where(dao.SysUserRecoveryCode.Columns().UserId, userID).
		OrderDesc(dao.SysUserRecoveryCode.Columns().CreatedAt).
		Scan(&rows); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	summary := &apidto.UserSettingsRecoveryCodesModel{
		MaskedCodes: make([]string, 0, len(rows)),
	}
	for _, item := range rows {
		if item == nil {
			continue
		}
		summary.Enabled = true
		if summary.LastGeneratedAt == nil || item.CreatedAt.After(summary.LastGeneratedAt) {
			summary.LastGeneratedAt = item.CreatedAt
		}
		if item.Status == 1 {
			summary.RemainingCount++
		}
		if item.CodeMask != "" {
			summary.MaskedCodes = append(summary.MaskedCodes, item.CodeMask)
		}
	}
	return summary, nil
}

func (s *sSysUser) buildHeaderRoles(fullUser *model.FullUserModel) []*apidto.UserSettingsHeaderRoleModel {
	if fullUser == nil {
		return nil
	}
	items := make([]*apidto.UserSettingsHeaderRoleModel, 0, len(fullUser.Roles))
	for _, role := range fullUser.Roles {
		if role == nil {
			continue
		}
		items = append(items, &apidto.UserSettingsHeaderRoleModel{
			Code: role.Code,
			Name: role.Name,
		})
	}
	return items
}

func (s *sSysUser) loadSelfServiceAttributeGroups(ctx context.Context, userID string) ([]*apidto.UserSettingsAttributeGroupModel, error) {
	rows := make([]*entity.SysUserAttribute, 0)
	if err := dao.SysUserAttribute.Ctx(ctx).
		Where(dao.SysUserAttribute.Columns().UserId, userID).
		Where(dao.SysUserAttribute.Columns().SelfServiceEditable, 1).
		OrderAsc(dao.SysUserAttribute.Columns().AttrGroup).
		OrderAsc(dao.SysUserAttribute.Columns().Sort).
		OrderAsc(dao.SysUserAttribute.Columns().CreatedAt).
		Scan(&rows); err != nil {
		return nil, errs.Wrap(ierrs.GenericQueryFailed("用户属性"), err)
	}
	if len(rows) == 0 {
		return []*apidto.UserSettingsAttributeGroupModel{}, nil
	}
	groupIndex := make(map[string]int)
	result := make([]*apidto.UserSettingsAttributeGroupModel, 0)
	for _, row := range rows {
		if row == nil {
			continue
		}
		index, ok := groupIndex[row.AttrGroup]
		if !ok {
			index = len(result)
			groupIndex[row.AttrGroup] = index
			result = append(result, &apidto.UserSettingsAttributeGroupModel{
				Group: row.AttrGroup,
				Items: make([]*apidto.UserSettingsAttributeItemModel, 0),
			})
		}
		result[index].Items = append(result[index].Items, &apidto.UserSettingsAttributeItemModel{
			Id:                  row.Id,
			AttrKey:             row.AttrKey,
			AttrType:            row.AttrType,
			AttrValue:           row.AttrValue,
			Description:         row.Description,
			Remark:              row.Remark,
			Sort:                row.Sort,
			SelfServiceEditable: row.SelfServiceEditable == 1,
		})
	}
	return result, nil
}

func (s *sSysUser) buildSecurityAssessment(user *entity.SysUser, security *entity.SysUserSecurity, passkeys []*entity.SysUserPasskey) *apidto.UserSettingsSecurityAssessmentModel {
	score := 0
	suggestions := make([]string, 0, 5)
	if strings.TrimSpace(user.Phone) != "" {
		score += 20
	} else {
		suggestions = append(suggestions, "bind_phone")
	}
	if strings.TrimSpace(user.Email) != "" {
		score += 20
	} else {
		suggestions = append(suggestions, "bind_email")
	}
	if user.MfaEnabled == 1 {
		score += 15
	} else {
		suggestions = append(suggestions, "enable_two_step")
	}
	if security != nil && security.TotpVerifiedAt != nil {
		score += 20
	} else {
		suggestions = append(suggestions, "enable_totp")
	}
	if len(passkeys) > 0 {
		score += 20
		if len(passkeys) > 1 {
			score += minInt(len(passkeys)-1, 5)
		}
	} else {
		suggestions = append(suggestions, "bind_passkey")
	}
	level := "需加强"
	switch {
	case score >= 90:
		level = "很强"
	case score >= 70:
		level = "良好"
	case score >= 40:
		level = "一般"
	}
	return &apidto.UserSettingsSecurityAssessmentModel{
		Level:       level,
		Score:       score,
		Suggestions: suggestions,
	}
}

func (s *sSysUser) buildLoginAuditPreview(ctx context.Context, userID string) (*apidto.UserSettingsAuditPreviewModel, error) {
	var row *entity.SysLoginLog
	if err := dao.SysLoginLog.Ctx(ctx).
		Where(dao.SysLoginLog.Columns().UserId, userID).
		OrderDesc(dao.SysLoginLog.Columns().LoginAt).
		Limit(1).
		Scan(&row); err != nil {
		return nil, errs.Wrap(ierrs.GenericQueryFailed("登录审计"), err)
	}
	if row == nil {
		return &apidto.UserSettingsAuditPreviewModel{}, nil
	}
	location := ""
	if row.ProvinceId != 0 || row.CityId != 0 || row.AreaId != 0 {
		location = fmt.Sprintf("%d/%d/%d", row.ProvinceId, row.CityId, row.AreaId)
	}
	return &apidto.UserSettingsAuditPreviewModel{
		Device:      row.Device,
		LoginAt:     row.LoginAt,
		LoginIp:     row.LoginIp,
		LoginMethod: row.LoginMethod,
		Location:    location,
	}, nil
}

func (s *sSysUser) availableStepUpMethods(ctx context.Context, user *entity.SysUser, security *entity.SysUserSecurity) ([]string, error) {
	methods := make([]string, 0, 5)
	passkeys, err := s.loadUserPasskeys(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	if len(passkeys) > 0 {
		methods = append(methods, consts.VerificationMethodPasskey)
	}
	if security != nil && security.TotpVerifiedAt != nil {
		methods = append(methods, consts.VerificationMethodTOTP)
	}
	if user.Phone != "" && user.PhoneVerifiedAt != nil {
		methods = append(methods, consts.VerificationMethodSMSCode)
	}
	if user.Email != "" && user.EmailVerifiedAt != nil {
		methods = append(methods, consts.VerificationMethodEmailCode)
	}
	summary, err := s.buildRecoveryCodesSummary(ctx, user.Id)
	if err != nil {
		return nil, err
	}
	if summary != nil && summary.RemainingCount > 0 {
		methods = append(methods, consts.VerificationMethodRecoveryCode)
	}
	return methods, nil
}

func (s *sSysUser) canDisablePasswordLogin(ctx context.Context, user *entity.SysUser, security *entity.SysUserSecurity) (bool, error) {
	passkeys, err := s.loadUserPasskeys(ctx, user.Id)
	if err != nil {
		return false, err
	}
	if len(passkeys) == 0 {
		return false, nil
	}
	backupCount := 0
	if user.Phone != "" && user.PhoneVerifiedAt != nil {
		backupCount++
	}
	if user.Email != "" && user.EmailVerifiedAt != nil {
		backupCount++
	}
	if security != nil && security.TotpVerifiedAt != nil {
		backupCount++
	}
	summary, err := s.buildRecoveryCodesSummary(ctx, user.Id)
	if err != nil {
		return false, err
	}
	if summary != nil && summary.RemainingCount > 0 {
		backupCount++
	}
	return backupCount > 0, nil
}

func (s *sSysUser) ensureContactRemovalAllowed(ctx context.Context, user *entity.SysUser, security *entity.SysUserSecurity, removing string) error {
	phoneAvailable := user.Phone != "" && user.PhoneVerifiedAt != nil && removing != "phone"
	emailAvailable := user.Email != "" && user.EmailVerifiedAt != nil && removing != "email"
	passkeys, err := s.loadUserPasskeys(ctx, user.Id)
	if err != nil {
		return err
	}
	recovery, err := s.buildRecoveryCodesSummary(ctx, user.Id)
	if err != nil {
		return err
	}
	backupCount := 0
	if phoneAvailable {
		backupCount++
	}
	if emailAvailable {
		backupCount++
	}
	if security != nil && security.TotpVerifiedAt != nil {
		backupCount++
	}
	if recovery != nil && recovery.RemainingCount > 0 {
		backupCount++
	}
	if user.MfaEnabled == 1 && backupCount == 0 && len(passkeys) == 0 {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.mfa.method.required"))
	}
	if security != nil && security.PasswordLoginDisabled == 1 && (len(passkeys) == 0 || backupCount == 0) {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.password.login.disable.invalid"))
	}
	return nil
}

func (s *sSysUser) ensureVerifiedOperationToken(ctx context.Context, operationToken, scene, userID string) error {
	session, err := verification.LoadOperationSession(ctx, operationToken)
	if err != nil {
		return err
	}
	if session == nil || session.UserId != userID || session.Scene != scene || session.Status != consts.VerificationStatusVerified {
		return errs.New(ierrs.ErrAuthMFATokenInvalid)
	}
	return nil
}

func isAllowedUserOperationScene(scene string) bool {
	_, ok := allowedUserOperationScenes[scene]
	return ok
}

func (s *sSysUser) verifyUserStepUpMethod(ctx context.Context, user *entity.SysUser, scene, method, code, recoveryCode, passkeySessionID, passkeyResponse string) (bool, error) {
	switch method {
	case consts.VerificationMethodSMSCode:
		if user.Phone == "" {
			return false, errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.phone.required"))
		}
		_, err := verification.VerifyCode(ctx, scene, consts.ProofChannelSMS, user.Phone, code)
		return err == nil, err
	case consts.VerificationMethodEmailCode:
		if user.Email == "" {
			return false, errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "user.email.required"))
		}
		_, err := verification.VerifyCode(ctx, scene, consts.ProofChannelEmail, user.Email, code)
		return err == nil, err
	case consts.VerificationMethodTOTP:
		err := s.verifySecurityChallenge(ctx, user.Id, method, code, "")
		return err == nil, err
	case consts.VerificationMethodRecoveryCode:
		err := s.verifySecurityChallenge(ctx, user.Id, method, "", recoveryCode)
		return err == nil, err
	case consts.VerificationMethodPasskey:
		cfg, err := config.GetSocial(ctx)
		if err != nil {
			return false, errs.Wrap(ierrs.ErrAuthConfigGetFailed, err)
		}
		result, err := passkey.FinishLogin(ctx, cfg.Passkey, &passkey.FinishLoginInput{
			SessionID: passkeySessionID,
			Response:  passkeyResponse,
		})
		if err != nil {
			return false, errs.Wrap(ierrs.ErrAuthPasskeyNotReady, err)
		}
		if gjson.New(result).Get("userId").String() != user.Id {
			return false, errs.New(ierrs.ErrAuthMFATokenInvalid)
		}
		_, _ = dao.SysUserPasskey.Ctx(ctx).
			Where(dao.SysUserPasskey.Columns().UserId, user.Id).
			Where(dao.SysUserPasskey.Columns().CredentialId, gjson.New(result).Get("credentialId").String()).
			Data(g.Map{
				dao.SysUserPasskey.Columns().SignCount:  gjson.New(result).Get("signCount").Int64(),
				dao.SysUserPasskey.Columns().LastUsedAt: gtime.Now(),
				dao.SysUserPasskey.Columns().UpdatedAt:  gtime.Now(),
			}).Update()
		return true, nil
	default:
		return false, errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.stepup.method.invalid"))
	}
}

func nextUsernameCooldownDays(changeCount int) int {
	return cooldownDaysForChange(changeCount + 1)
}

func cooldownDaysForChange(changeCount int) int {
	if changeCount <= 0 {
		return usernameCooldownScheduleDays[0]
	}
	index := changeCount - 1
	if index >= len(usernameCooldownScheduleDays) {
		index = len(usernameCooldownScheduleDays) - 1
	}
	return usernameCooldownScheduleDays[index]
}

func buildClosureModel(security *entity.SysUserSecurity) *apidto.UserSettingsClosureModel {
	if security == nil {
		return &apidto.UserSettingsClosureModel{Status: consts.AccountClosureStatusNone}
	}
	model := &apidto.UserSettingsClosureModel{
		Status:      firstNonEmpty(security.AccountClosureStatus, consts.AccountClosureStatusNone),
		RequestedAt: security.AccountClosureRequestedAt,
		EffectiveAt: security.AccountClosureEffectiveAt,
		CancelledAt: security.AccountClosureCancelledAt,
		Reason:      security.AccountClosureReason,
	}
	if security.AccountClosureStatus == consts.AccountClosureStatusPending && security.AccountClosureEffectiveAt != nil {
		remaining := int(time.Until(security.AccountClosureEffectiveAt.Time).Hours() / 24)
		if remaining < 0 {
			remaining = 0
		}
		model.RemainingDays = remaining
	}
	return model
}

func buildSocialAuthorizeURL(provider *model.SocialProviderConfig, providerKey, redirectURI, state string) string {
	if provider == nil {
		return ""
	}
	redirect := url.QueryEscape(strings.TrimSpace(redirectURI))
	state = url.QueryEscape(state)
	switch providerKey {
	case consts.SocialProviderQQOAuth:
		return fmt.Sprintf("https://graph.qq.com/oauth2.0/authorize?response_type=code&client_id=%s&redirect_uri=%s&state=%s", provider.ClientID, redirect, state)
	case consts.SocialProviderWechatOAuth:
		scope := "snsapi_userinfo"
		if len(provider.Scopes) > 0 && provider.Scopes[0] != "" {
			scope = provider.Scopes[0]
		}
		return fmt.Sprintf("https://open.weixin.qq.com/connect/oauth2/authorize?appid=%s&redirect_uri=%s&response_type=code&scope=%s&state=%s#wechat_redirect", provider.AppID, redirect, scope, state)
	case consts.SocialProviderDingTalkOAuth:
		return fmt.Sprintf("https://login.dingtalk.com/oauth2/auth?redirect_uri=%s&response_type=code&client_id=%s&scope=openid&prompt=consent&state=%s", redirect, provider.ClientID, state)
	default:
		return ""
	}
}

func findSocialProviderConfig(cfg *model.SocialConfig, key, appID string) *model.SocialProviderConfig {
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

func socialProviderDisplayName(key string) string {
	switch key {
	case consts.SocialProviderQQOAuth:
		return "QQ"
	case consts.SocialProviderWechatOAuth:
		return "微信"
	case consts.SocialProviderWechatMiniPhone:
		return "微信小程序手机号"
	case consts.SocialProviderAlipayMiniPhone:
		return "支付宝小程序手机号"
	case consts.SocialProviderDingTalkOAuth:
		return "钉钉"
	default:
		return key
	}
}

func inferProviderType(key string) string {
	switch key {
	case consts.SocialProviderWechatMiniPhone, consts.SocialProviderAlipayMiniPhone:
		return consts.ProviderTypeMiniApp
	default:
		return consts.ProviderTypeOAuth2
	}
}

func maskPhone(phone string) string {
	if len(phone) < 7 {
		return phone
	}
	return phone[:3] + "****" + phone[len(phone)-4:]
}

func maskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}
	local := parts[0]
	if len(local) <= 2 {
		return "*" + "@" + parts[1]
	}
	return local[:1] + "***" + local[len(local)-1:] + "@" + parts[1]
}

func firstNonEmpty(values ...string) string {
	for _, item := range values {
		if strings.TrimSpace(item) != "" {
			return item
		}
	}
	return ""
}

func containsString(values []string, target string) bool {
	for _, item := range values {
		if item == target {
			return true
		}
	}
	return false
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
