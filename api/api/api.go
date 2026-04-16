// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package api

import (
	"context"

	"iTi-FrameGo/api/api/auth"
	"iTi-FrameGo/api/api/common"
	"iTi-FrameGo/api/api/user"
)

type IApiAuth interface {
	PasswordLogin(ctx context.Context, req *auth.PasswordLoginReq) (res *auth.PasswordLoginRes, err error)
	CodeLogin(ctx context.Context, req *auth.CodeLoginReq) (res *auth.CodeLoginRes, err error)
	Register(ctx context.Context, req *auth.RegisterReq) (res *auth.RegisterRes, err error)
	SendLink(ctx context.Context, req *auth.SendLinkReq) (res *auth.SendLinkRes, err error)
	ActivateEmail(ctx context.Context, req *auth.ActivateEmailReq) (res *auth.ActivateEmailRes, err error)
	ForgotPassword(ctx context.Context, req *auth.ForgotPasswordReq) (res *auth.ForgotPasswordRes, err error)
	ResetPassword(ctx context.Context, req *auth.ResetPasswordReq) (res *auth.ResetPasswordRes, err error)
	SocialLogin(ctx context.Context, req *auth.SocialLoginReq) (res *auth.SocialLoginRes, err error)
	SocialLoginStart(ctx context.Context, req *auth.SocialLoginStartReq) (res *auth.SocialLoginStartRes, err error)
	MFAVerify(ctx context.Context, req *auth.MFAVerifyReq) (res *auth.MFAVerifyRes, err error)
	MFAChallengeSendCode(ctx context.Context, req *auth.MFAChallengeSendCodeReq) (res *auth.MFAChallengeSendCodeRes, err error)
	MFAPasskeyOptions(ctx context.Context, req *auth.MFAPasskeyOptionsReq) (res *auth.MFAPasskeyOptionsRes, err error)
	PasskeyLoginOptions(ctx context.Context, req *auth.PasskeyLoginOptionsReq) (res *auth.PasskeyLoginOptionsRes, err error)
	PasskeyLoginVerify(ctx context.Context, req *auth.PasskeyLoginVerifyReq) (res *auth.PasskeyLoginVerifyRes, err error)
	RefreshToken(ctx context.Context, req *auth.RefreshTokenReq) (res *auth.RefreshTokenRes, err error)
	Logout(ctx context.Context, req *auth.LogoutReq) (res *auth.LogoutRes, err error)
	AccountClosureCancel(ctx context.Context, req *auth.AccountClosureCancelReq) (res *auth.AccountClosureCancelRes, err error)
}

type IApiCommon interface {
	ObjectUpload(ctx context.Context, req *common.ObjectUploadReq) (res *common.ObjectUploadRes, err error)
	ObjectUploadPreflight(ctx context.Context, req *common.ObjectUploadPreflightReq) (res *common.ObjectUploadPreflightRes, err error)
	ObjectOverwrite(ctx context.Context, req *common.ObjectOverwriteReq) (res *common.ObjectOverwriteRes, err error)
	MultipartInitiate(ctx context.Context, req *common.MultipartInitiateReq) (res *common.MultipartInitiateRes, err error)
	MultipartUploadPart(ctx context.Context, req *common.MultipartUploadPartReq) (res *common.MultipartUploadPartRes, err error)
	MultipartProgress(ctx context.Context, req *common.MultipartProgressReq) (res *common.MultipartProgressRes, err error)
	MultipartComplete(ctx context.Context, req *common.MultipartCompleteReq) (res *common.MultipartCompleteRes, err error)
	MultipartAbort(ctx context.Context, req *common.MultipartAbortReq) (res *common.MultipartAbortRes, err error)
	UploadContent(ctx context.Context, req *common.UploadContentReq) (res *common.UploadContentRes, err error)
	StreamUploadContent(ctx context.Context, req *common.StreamUploadContentReq) (res *common.StreamUploadContentRes, err error)
	StreamMultipartUploadPart(ctx context.Context, req *common.StreamMultipartUploadPartReq) (res *common.StreamMultipartUploadPartRes, err error)
	ObjectPreview(ctx context.Context, req *common.ObjectPreviewReq) (res *common.ObjectPreviewRes, err error)
	ObjectDownload(ctx context.Context, req *common.ObjectDownloadReq) (res *common.ObjectDownloadRes, err error)
	ObjectThumbnail(ctx context.Context, req *common.ObjectThumbnailReq) (res *common.ObjectThumbnailRes, err error)
	ObjectURL(ctx context.Context, req *common.ObjectURLReq) (res *common.ObjectURLRes, err error)
	ShareAccess(ctx context.Context, req *common.ShareAccessReq) (res *common.ShareAccessRes, err error)
	VerificationSmsSendCode(ctx context.Context, req *common.VerificationSmsSendCodeReq) (res *common.VerificationSmsSendCodeRes, err error)
	VerificationEmailSendCode(ctx context.Context, req *common.VerificationEmailSendCodeReq) (res *common.VerificationEmailSendCodeRes, err error)
	BotInit(ctx context.Context, req *common.BotInitReq) (res *common.BotInitRes, err error)
	BotVerify(ctx context.Context, req *common.BotVerifyReq) (res *common.BotVerifyRes, err error)
}

type IApiUser interface {
	Current(ctx context.Context, req *user.CurrentReq) (res *user.CurrentRes, err error)
	SettingsOverview(ctx context.Context, req *user.SettingsOverviewReq) (res *user.SettingsOverviewRes, err error)
	SettingsProfileUpdate(ctx context.Context, req *user.SettingsProfileUpdateReq) (res *user.SettingsProfileUpdateRes, err error)
	SettingsAttributes(ctx context.Context, req *user.SettingsAttributesReq) (res *user.SettingsAttributesRes, err error)
	SettingsAttributeUpdate(ctx context.Context, req *user.SettingsAttributeUpdateReq) (res *user.SettingsAttributeUpdateRes, err error)
	SettingsUsernameChange(ctx context.Context, req *user.SettingsUsernameChangeReq) (res *user.SettingsUsernameChangeRes, err error)
	SettingsPhoneCodeSend(ctx context.Context, req *user.SettingsPhoneCodeSendReq) (res *user.SettingsPhoneCodeSendRes, err error)
	SettingsPhoneUpdate(ctx context.Context, req *user.SettingsPhoneUpdateReq) (res *user.SettingsPhoneUpdateRes, err error)
	SettingsEmailCodeSend(ctx context.Context, req *user.SettingsEmailCodeSendReq) (res *user.SettingsEmailCodeSendRes, err error)
	SettingsEmailUpdate(ctx context.Context, req *user.SettingsEmailUpdateReq) (res *user.SettingsEmailUpdateRes, err error)
	SettingsSocialProviders(ctx context.Context, req *user.SettingsSocialProvidersReq) (res *user.SettingsSocialProvidersRes, err error)
	SettingsLoginPreferencesUpdate(ctx context.Context, req *user.SettingsLoginPreferencesUpdateReq) (res *user.SettingsLoginPreferencesUpdateRes, err error)
	SettingsPasswordChange(ctx context.Context, req *user.SettingsPasswordChangeReq) (res *user.SettingsPasswordChangeRes, err error)
	SettingsPasskeyUpdate(ctx context.Context, req *user.SettingsPasskeyUpdateReq) (res *user.SettingsPasskeyUpdateRes, err error)
	SettingsAccountClosureRequest(ctx context.Context, req *user.SettingsAccountClosureRequestReq) (res *user.SettingsAccountClosureRequestRes, err error)
	SettingsAuditLoginPage(ctx context.Context, req *user.SettingsAuditLoginPageReq) (res *user.SettingsAuditLoginPageRes, err error)
	Codes(ctx context.Context, req *user.CodesReq) (res *user.CodesRes, err error)
	TotpSetup(ctx context.Context, req *user.TotpSetupReq) (res *user.TotpSetupRes, err error)
	TotpConfirm(ctx context.Context, req *user.TotpConfirmReq) (res *user.TotpConfirmRes, err error)
	TotpDisable(ctx context.Context, req *user.TotpDisableReq) (res *user.TotpDisableRes, err error)
	RecoveryCodesRegenerate(ctx context.Context, req *user.RecoveryCodesRegenerateReq) (res *user.RecoveryCodesRegenerateRes, err error)
	PasskeyRegisterOptions(ctx context.Context, req *user.PasskeyRegisterOptionsReq) (res *user.PasskeyRegisterOptionsRes, err error)
	PasskeyRegisterVerify(ctx context.Context, req *user.PasskeyRegisterVerifyReq) (res *user.PasskeyRegisterVerifyRes, err error)
	PasskeyDelete(ctx context.Context, req *user.PasskeyDeleteReq) (res *user.PasskeyDeleteRes, err error)
	SecurityVerificationStart(ctx context.Context, req *user.SecurityVerificationStartReq) (res *user.SecurityVerificationStartRes, err error)
	SecurityVerificationVerify(ctx context.Context, req *user.SecurityVerificationVerifyReq) (res *user.SecurityVerificationVerifyRes, err error)
	SecuritySocialStart(ctx context.Context, req *user.SecuritySocialStartReq) (res *user.SecuritySocialStartRes, err error)
	SecuritySocialComplete(ctx context.Context, req *user.SecuritySocialCompleteReq) (res *user.SecuritySocialCompleteRes, err error)
	SecurityUnbindSocial(ctx context.Context, req *user.SecurityUnbindSocialReq) (res *user.SecurityUnbindSocialRes, err error)
}
