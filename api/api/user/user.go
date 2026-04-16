package user

import (
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/model/apidto"

	"github.com/gogf/gf/v2/frame/g"
)

type CurrentReq struct {
	g.Meta `path:"/user" tags:"API-User" method:"get" summary:"获取当前登录用户信息"`
}

type CurrentRes struct {
	g.Meta `mime:"application/json"`
	*model.FullUserModel
}

type SettingsOverviewReq struct {
	g.Meta `path:"/user/settings/overview" tags:"API-UserSettings" method:"get" summary:"获取个人中心总览"`
}

type SettingsOverviewRes struct {
	g.Meta `mime:"application/json"`
	*apidto.UserSettingsOverviewModel
}

type SettingsProfileUpdateReq struct {
	g.Meta `path:"/user/settings/profile" tags:"API-UserSettings" method:"patch" summary:"更新个人资料"`
	apidto.UserSettingsProfileUpdateInp
}

type SettingsProfileUpdateRes struct {
	g.Meta `mime:"application/json"`
}

type SettingsAttributesReq struct {
	g.Meta `path:"/user/settings/attributes" tags:"API-UserSettings" method:"get" summary:"获取当前用户可自助编辑扩展属性"`
}

type SettingsAttributesRes struct {
	g.Meta `mime:"application/json"`
	List   []*apidto.UserSettingsAttributeGroupModel `json:"list"`
}

type SettingsAttributeUpdateReq struct {
	g.Meta `path:"/user/settings/attributes/{id}" tags:"API-UserSettings" method:"patch" summary:"更新当前用户可自助编辑扩展属性"`
	apidto.UserSettingsAttributeUpdateInp
}

type SettingsAttributeUpdateRes struct {
	g.Meta `mime:"application/json"`
}

type SettingsUsernameChangeReq struct {
	g.Meta `path:"/user/settings/username/change" tags:"API-UserSettings" method:"post" summary:"修改用户名"`
	apidto.UserSettingsUsernameChangeInp
}

type SettingsUsernameChangeRes struct {
	g.Meta `mime:"application/json"`
}

type SettingsPhoneCodeSendReq struct {
	g.Meta `path:"/user/settings/contact/phone/code" tags:"API-UserSettings" method:"post" summary:"发送手机号验证码"`
	apidto.UserSettingsPhoneCodeSendInp
}

type SettingsPhoneCodeSendRes struct {
	g.Meta `mime:"application/json"`
}

type SettingsPhoneUpdateReq struct {
	g.Meta `path:"/user/settings/contact/phone" tags:"API-UserSettings" method:"put" summary:"更新手机号绑定状态"`
	apidto.UserSettingsPhoneUpdateInp
}

type SettingsPhoneUpdateRes struct {
	g.Meta `mime:"application/json"`
}

type SettingsEmailCodeSendReq struct {
	g.Meta `path:"/user/settings/contact/email/code" tags:"API-UserSettings" method:"post" summary:"发送邮箱验证码"`
	apidto.UserSettingsEmailCodeSendInp
}

type SettingsEmailCodeSendRes struct {
	g.Meta `mime:"application/json"`
}

type SettingsEmailUpdateReq struct {
	g.Meta `path:"/user/settings/contact/email" tags:"API-UserSettings" method:"put" summary:"更新邮箱绑定状态"`
	apidto.UserSettingsEmailUpdateInp
}

type SettingsEmailUpdateRes struct {
	g.Meta `mime:"application/json"`
}

type SettingsSocialProvidersReq struct {
	g.Meta `path:"/user/settings/social/providers" tags:"API-UserSettings" method:"get" summary:"获取可绑定社交提供商"`
}

type SettingsSocialProvidersRes struct {
	g.Meta `mime:"application/json"`
	List   []*apidto.UserSettingsSocialProviderModel `json:"list"`
}

type SecuritySocialStartReq struct {
	g.Meta `path:"/user/security/social/start" tags:"API-UserSecurity" method:"post" summary:"开始绑定社交账号"`
	apidto.UserSettingsSocialBindStartInp
}

type SecuritySocialStartRes struct {
	g.Meta `mime:"application/json"`
	*apidto.UserSettingsSocialBindStartModel
}

type SecuritySocialCompleteReq struct {
	g.Meta `path:"/user/security/social/complete" tags:"API-UserSecurity" method:"post" summary:"完成绑定社交账号"`
	apidto.UserSettingsSocialBindCompleteInp
}

type SecuritySocialCompleteRes struct {
	g.Meta `mime:"application/json"`
}

type SettingsLoginPreferencesUpdateReq struct {
	g.Meta `path:"/user/security/login-preferences" tags:"API-UserSecurity" method:"patch" summary:"更新登录偏好"`
	apidto.UserSettingsLoginPreferencesUpdateInp
}

type SettingsLoginPreferencesUpdateRes struct {
	g.Meta `mime:"application/json"`
	Codes  []string `json:"codes,omitempty"`
}

type SettingsPasswordChangeReq struct {
	g.Meta `path:"/user/security/password/change" tags:"API-UserSecurity" method:"post" summary:"修改当前用户密码"`
	apidto.UserSettingsPasswordChangeInp
}

type SettingsPasswordChangeRes struct {
	g.Meta `mime:"application/json"`
}

type SettingsPasskeyUpdateReq struct {
	g.Meta `path:"/user/security/passkeys/{credentialId}" tags:"API-UserSecurity" method:"patch" summary:"更新通行密钥展示名"`
	apidto.UserSettingsPasskeyUpdateInp
}

type SettingsPasskeyUpdateRes struct {
	g.Meta `mime:"application/json"`
}

type SettingsAccountClosureRequestReq struct {
	g.Meta `path:"/user/security/account-closure/request" tags:"API-UserSecurity" method:"post" summary:"申请注销账号"`
	apidto.UserSettingsAccountClosureRequestInp
}

type SettingsAccountClosureRequestRes struct {
	g.Meta `mime:"application/json"`
	*apidto.UserSettingsClosureModel
}

type SettingsAuditLoginPageReq struct {
	g.Meta `path:"/user/settings/audit/login/page" tags:"API-UserSettings" method:"get" summary:"分页获取当前用户登录审计"`
	apidto.UserSettingsLoginAuditPageInp
}

type SettingsAuditLoginPageRes struct {
	g.Meta   `mime:"application/json"`
	List     []*apidto.UserSettingsLoginAuditRecordModel `json:"list"`
	Page     int                                         `json:"page"`
	PageSize int                                         `json:"pageSize"`
	Total    int                                         `json:"total"`
}

type CodesReq struct {
	g.Meta `path:"/user/codes" tags:"API-User" method:"get" summary:"获取当前登录用户权限码"`
}

type CodesRes struct {
	g.Meta `mime:"application/json"`
	List   []string `json:"list" dc:"权限码列表"`
}

type SecurityVerificationStartReq struct {
	g.Meta `path:"/user/security/verification/start" tags:"API-UserSecurity" method:"post" summary:"发起敏感操作验证"`
	apidto.VerificationOperationStartInp
}

type SecurityVerificationStartRes struct {
	g.Meta `mime:"application/json"`
	*apidto.VerificationOperationStartModel
}

type SecurityVerificationVerifyReq struct {
	g.Meta `path:"/user/security/verification/verify" tags:"API-UserSecurity" method:"post" summary:"校验敏感操作验证"`
	apidto.VerificationOperationVerifyInp
}

type SecurityVerificationVerifyRes struct {
	g.Meta `mime:"application/json"`
	*apidto.VerificationOperationVerifyModel
}

type TotpSetupReq struct {
	g.Meta `path:"/user/security/totp/setup" tags:"API-UserSecurity" method:"post" summary:"初始化TOTP绑定"`
	apidto.SecurityTotpSetupInp
}

type TotpSetupRes struct {
	g.Meta `mime:"application/json"`
	*apidto.SecurityTotpSetupModel
}

type TotpConfirmReq struct {
	g.Meta `path:"/user/security/totp/confirm" tags:"API-UserSecurity" method:"post" summary:"确认启用TOTP"`
	apidto.SecurityTotpConfirmInp
}

type TotpConfirmRes struct {
	g.Meta `mime:"application/json"`
	Codes  []string `json:"codes"`
}

type TotpDisableReq struct {
	g.Meta `path:"/user/security/totp/disable" tags:"API-UserSecurity" method:"post" summary:"关闭TOTP"`
	apidto.SecurityTotpDisableInp
}

type TotpDisableRes struct {
	g.Meta `mime:"application/json"`
}

type RecoveryCodesRegenerateReq struct {
	g.Meta `path:"/user/security/recovery-codes/regenerate" tags:"API-UserSecurity" method:"post" summary:"重生成恢复码"`
	apidto.SecurityRecoveryCodesRegenerateInp
}

type RecoveryCodesRegenerateRes struct {
	g.Meta `mime:"application/json"`
	Codes  []string `json:"codes"`
}

type PasskeyRegisterOptionsReq struct {
	g.Meta `path:"/user/security/passkeys/register/options" tags:"API-UserSecurity" method:"post" summary:"初始化通行密钥绑定"`
	apidto.SecurityPasskeyRegisterOptionsInp
}

type PasskeyRegisterOptionsRes struct {
	g.Meta `mime:"application/json"`
	*apidto.SecurityPasskeyOptionsModel
}

type PasskeyRegisterVerifyReq struct {
	g.Meta `path:"/user/security/passkeys/register/verify" tags:"API-UserSecurity" method:"post" summary:"确认通行密钥绑定"`
	apidto.SecurityPasskeyRegisterVerifyInp
}

type PasskeyRegisterVerifyRes struct {
	g.Meta `mime:"application/json"`
}

type PasskeyDeleteReq struct {
	g.Meta `path:"/user/security/passkeys/{credentialId}" tags:"API-UserSecurity" method:"delete" summary:"删除通行密钥"`
	apidto.SecurityPasskeyDeleteInp
}

type PasskeyDeleteRes struct {
	g.Meta `mime:"application/json"`
}

type SecurityUnbindSocialReq struct {
	g.Meta `path:"/user/security/social/{providerKey}" tags:"API-UserSecurity" method:"delete" summary:"解绑社交账号"`
	apidto.UserSettingsSocialUnbindInp
}

type SecurityUnbindSocialRes struct {
	g.Meta `mime:"application/json"`
}
