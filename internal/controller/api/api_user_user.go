package api

import (
	"context"

	"iTi-FrameGo/api/api/user"
	"iTi-FrameGo/internal/library/authorizer"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerUser) Current(ctx context.Context, req *user.CurrentReq) (res *user.CurrentRes, err error) {
	res = new(user.CurrentRes)
	res.FullUserModel, err = loadCurrentFullUser(ctx)
	return
}

func (c *ControllerUser) SettingsOverview(ctx context.Context, req *user.SettingsOverviewReq) (res *user.SettingsOverviewRes, err error) {
	res = new(user.SettingsOverviewRes)
	res.UserSettingsOverviewModel, err = service.SysUser().SettingsOverview(ctx)
	return
}

func (c *ControllerUser) SettingsProfileUpdate(ctx context.Context, req *user.SettingsProfileUpdateReq) (res *user.SettingsProfileUpdateRes, err error) {
	err = service.SysUser().UpdateSettingsProfile(ctx, &req.UserSettingsProfileUpdateInp)
	if err != nil {
		return nil, err
	}
	return &user.SettingsProfileUpdateRes{}, nil
}

func (c *ControllerUser) SettingsAttributes(ctx context.Context, req *user.SettingsAttributesReq) (res *user.SettingsAttributesRes, err error) {
	list, err := service.SysUser().SettingsAttributes(ctx)
	if err != nil {
		return nil, err
	}
	return &user.SettingsAttributesRes{List: list}, nil
}

func (c *ControllerUser) SettingsAttributeUpdate(ctx context.Context, req *user.SettingsAttributeUpdateReq) (res *user.SettingsAttributeUpdateRes, err error) {
	if err = service.SysUser().UpdateSettingsAttribute(ctx, &req.UserSettingsAttributeUpdateInp); err != nil {
		return nil, err
	}
	return &user.SettingsAttributeUpdateRes{}, nil
}

func (c *ControllerUser) SettingsUsernameChange(ctx context.Context, req *user.SettingsUsernameChangeReq) (res *user.SettingsUsernameChangeRes, err error) {
	err = service.SysUser().ChangeOwnUsername(ctx, &req.UserSettingsUsernameChangeInp)
	if err != nil {
		return nil, err
	}
	return &user.SettingsUsernameChangeRes{}, nil
}

func (c *ControllerUser) SettingsPhoneCodeSend(ctx context.Context, req *user.SettingsPhoneCodeSendReq) (res *user.SettingsPhoneCodeSendRes, err error) {
	err = service.SysUser().SendPhoneCode(ctx, &req.UserSettingsPhoneCodeSendInp)
	if err != nil {
		return nil, err
	}
	return &user.SettingsPhoneCodeSendRes{}, nil
}

func (c *ControllerUser) SettingsPhoneUpdate(ctx context.Context, req *user.SettingsPhoneUpdateReq) (res *user.SettingsPhoneUpdateRes, err error) {
	err = service.SysUser().UpdateOwnPhone(ctx, &req.UserSettingsPhoneUpdateInp)
	if err != nil {
		return nil, err
	}
	return &user.SettingsPhoneUpdateRes{}, nil
}

func (c *ControllerUser) SettingsEmailCodeSend(ctx context.Context, req *user.SettingsEmailCodeSendReq) (res *user.SettingsEmailCodeSendRes, err error) {
	err = service.SysUser().SendEmailCode(ctx, &req.UserSettingsEmailCodeSendInp)
	if err != nil {
		return nil, err
	}
	return &user.SettingsEmailCodeSendRes{}, nil
}

func (c *ControllerUser) SettingsEmailUpdate(ctx context.Context, req *user.SettingsEmailUpdateReq) (res *user.SettingsEmailUpdateRes, err error) {
	err = service.SysUser().UpdateOwnEmail(ctx, &req.UserSettingsEmailUpdateInp)
	if err != nil {
		return nil, err
	}
	return &user.SettingsEmailUpdateRes{}, nil
}

func (c *ControllerUser) SettingsSocialProviders(ctx context.Context, req *user.SettingsSocialProvidersReq) (res *user.SettingsSocialProvidersRes, err error) {
	list, err := service.SysUser().SocialProviderList(ctx)
	if err != nil {
		return nil, err
	}
	return &user.SettingsSocialProvidersRes{List: list}, nil
}

func (c *ControllerUser) SecuritySocialStart(ctx context.Context, req *user.SecuritySocialStartReq) (res *user.SecuritySocialStartRes, err error) {
	res = new(user.SecuritySocialStartRes)
	res.UserSettingsSocialBindStartModel, err = service.SysUser().SocialBindStart(ctx, &req.UserSettingsSocialBindStartInp)
	return
}

func (c *ControllerUser) SecuritySocialComplete(ctx context.Context, req *user.SecuritySocialCompleteReq) (res *user.SecuritySocialCompleteRes, err error) {
	err = service.SysUser().SocialBindComplete(ctx, &req.UserSettingsSocialBindCompleteInp)
	if err != nil {
		return nil, err
	}
	return &user.SecuritySocialCompleteRes{}, nil
}

func (c *ControllerUser) SettingsLoginPreferencesUpdate(ctx context.Context, req *user.SettingsLoginPreferencesUpdateReq) (res *user.SettingsLoginPreferencesUpdateRes, err error) {
	codes, err := service.SysUser().UpdateLoginPreferences(ctx, &req.UserSettingsLoginPreferencesUpdateInp)
	if err != nil {
		return nil, err
	}
	return &user.SettingsLoginPreferencesUpdateRes{Codes: codes}, nil
}

func (c *ControllerUser) SettingsPasswordChange(ctx context.Context, req *user.SettingsPasswordChangeReq) (res *user.SettingsPasswordChangeRes, err error) {
	err = service.SysUser().ChangeOwnPassword(ctx, &req.UserSettingsPasswordChangeInp)
	if err != nil {
		return nil, err
	}
	return &user.SettingsPasswordChangeRes{}, nil
}

func (c *ControllerUser) SettingsPasskeyUpdate(ctx context.Context, req *user.SettingsPasskeyUpdateReq) (res *user.SettingsPasskeyUpdateRes, err error) {
	err = service.SysUser().PasskeyUpdate(ctx, &req.UserSettingsPasskeyUpdateInp)
	if err != nil {
		return nil, err
	}
	return &user.SettingsPasskeyUpdateRes{}, nil
}

func (c *ControllerUser) SettingsAccountClosureRequest(ctx context.Context, req *user.SettingsAccountClosureRequestReq) (res *user.SettingsAccountClosureRequestRes, err error) {
	res = new(user.SettingsAccountClosureRequestRes)
	res.UserSettingsClosureModel, err = service.SysUser().RequestAccountClosure(ctx, &req.UserSettingsAccountClosureRequestInp)
	return
}

func (c *ControllerUser) SettingsAuditLoginPage(ctx context.Context, req *user.SettingsAuditLoginPageReq) (res *user.SettingsAuditLoginPageRes, err error) {
	list, total, err := service.SysUser().SettingsAuditLoginPage(ctx, &req.UserSettingsLoginAuditPageInp)
	if err != nil {
		return nil, err
	}
	return &user.SettingsAuditLoginPageRes{
		List:     list,
		Page:     req.Page,
		PageSize: req.PageSize,
		Total:    total,
	}, nil
}

func (c *ControllerUser) Codes(ctx context.Context, req *user.CodesReq) (res *user.CodesRes, err error) {
	fullUser, err := loadCurrentFullUser(ctx)
	if err != nil {
		return nil, err
	}
	res = &user.CodesRes{List: append([]string(nil), fullUser.Permissions...)}
	return
}

func loadCurrentFullUser(ctx context.Context) (*model.FullUserModel, error) {
	fullUser, err := token.FullUser(ctx)
	if err != nil {
		return nil, err
	}
	return authorizer.AttachSnapshotToFullUser(ctx, fullUser)
}
func (c *ControllerUser) TotpSetup(ctx context.Context, req *user.TotpSetupReq) (res *user.TotpSetupRes, err error) {
	res = new(user.TotpSetupRes)
	res.SecurityTotpSetupModel, err = service.SysUser().TotpSetup(ctx, &req.SecurityTotpSetupInp)
	return
}
func (c *ControllerUser) TotpConfirm(ctx context.Context, req *user.TotpConfirmReq) (res *user.TotpConfirmRes, err error) {
	codes, err := service.SysUser().TotpConfirm(ctx, &req.SecurityTotpConfirmInp)
	if err != nil {
		return nil, err
	}
	return &user.TotpConfirmRes{Codes: codes}, nil
}
func (c *ControllerUser) TotpDisable(ctx context.Context, req *user.TotpDisableReq) (res *user.TotpDisableRes, err error) {
	if err = service.SysUser().TotpDisable(ctx, &req.SecurityTotpDisableInp); err != nil {
		return nil, err
	}
	return &user.TotpDisableRes{}, nil
}
func (c *ControllerUser) RecoveryCodesRegenerate(ctx context.Context, req *user.RecoveryCodesRegenerateReq) (res *user.RecoveryCodesRegenerateRes, err error) {
	codes, err := service.SysUser().RegenerateRecoveryCodes(ctx, &req.SecurityRecoveryCodesRegenerateInp)
	if err != nil {
		return nil, err
	}
	return &user.RecoveryCodesRegenerateRes{Codes: codes}, nil
}
func (c *ControllerUser) PasskeyRegisterOptions(ctx context.Context, req *user.PasskeyRegisterOptionsReq) (res *user.PasskeyRegisterOptionsRes, err error) {
	res = new(user.PasskeyRegisterOptionsRes)
	res.SecurityPasskeyOptionsModel, err = service.SysUser().PasskeyRegisterOptions(ctx, &req.SecurityPasskeyRegisterOptionsInp)
	return
}
func (c *ControllerUser) PasskeyRegisterVerify(ctx context.Context, req *user.PasskeyRegisterVerifyReq) (res *user.PasskeyRegisterVerifyRes, err error) {
	if err = service.SysUser().PasskeyRegisterVerify(ctx, &req.SecurityPasskeyRegisterVerifyInp); err != nil {
		return nil, err
	}
	return &user.PasskeyRegisterVerifyRes{}, nil
}
func (c *ControllerUser) PasskeyDelete(ctx context.Context, req *user.PasskeyDeleteReq) (res *user.PasskeyDeleteRes, err error) {
	if err = service.SysUser().PasskeyDelete(ctx, &req.SecurityPasskeyDeleteInp); err != nil {
		return nil, err
	}
	return &user.PasskeyDeleteRes{}, nil
}

func (c *ControllerUser) SecurityVerificationStart(ctx context.Context, req *user.SecurityVerificationStartReq) (res *user.SecurityVerificationStartRes, err error) {
	res = new(user.SecurityVerificationStartRes)
	res.VerificationOperationStartModel, err = service.SysUser().StartOperationVerification(ctx, &req.VerificationOperationStartInp)
	return
}

func (c *ControllerUser) SecurityVerificationVerify(ctx context.Context, req *user.SecurityVerificationVerifyReq) (res *user.SecurityVerificationVerifyRes, err error) {
	res = new(user.SecurityVerificationVerifyRes)
	res.VerificationOperationVerifyModel, err = service.SysUser().VerifyOperation(ctx, &req.VerificationOperationVerifyInp)
	return
}

func (c *ControllerUser) SecurityUnbindSocial(ctx context.Context, req *user.SecurityUnbindSocialReq) (res *user.SecurityUnbindSocialRes, err error) {
	if err = service.SysUser().SecurityUnbindSocialV2(ctx, &req.UserSettingsSocialUnbindInp); err != nil {
		return nil, err
	}
	return &user.SecurityUnbindSocialRes{}, nil
}
