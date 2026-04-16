package consts

const (
	AuthOutcomeTokenIssued      = "token_issued"
	AuthOutcomeMFARequired      = "mfa_required"
	AuthOutcomeActivationNeeded = "activation_required"
	AuthOutcomeBindRequired     = "bind_required"
	AuthOutcomeClosurePending   = "closure_pending"
	AuthOutcomeAccepted         = "accepted"
)

const (
	AuthLoginMethodPassword      = "password"
	AuthLoginMethodCode          = "code"
	AuthLoginMethodSocial        = "social"
	AuthLoginMethodPlatformPhone = "platform_phone"
	AuthLoginMethodPasskey       = "passkey"
)

const (
	VerificationCategoryBot       = "bot"
	VerificationCategoryProof     = "proof"
	VerificationCategoryStepUp    = "stepup"
	VerificationCategoryOperation = "operation"
)

const (
	VerificationSceneAuthLogin          = "auth_login"
	VerificationSceneAuthRegister       = "auth_register"
	VerificationSceneAuthSendCode       = "auth_send_code"
	VerificationSceneAuthPasswordReset  = "auth_password_reset"
	VerificationSceneAuthPasswordForgot = "auth_password_forgot"
	VerificationSceneAuthEmailActivate  = "auth_email_activate"
	VerificationSceneAuthBindSocial     = "auth_bind_social"
	VerificationSceneAuthUnbindSocial   = "auth_unbind_social"
	VerificationSceneAuthMFA            = "auth_mfa"
	VerificationSceneAuthClosureCancel  = "auth_account_closure_cancel"
	VerificationSceneBusinessSensitive  = "business_sensitive"
	VerificationSceneUserBindPhone      = "user_bind_phone"
	VerificationSceneUserBindEmail      = "user_bind_email"
	VerificationSceneUserChangeUsername = "user_change_username"
	VerificationSceneUserReplacePhone   = "user_replace_phone"
	VerificationSceneUserReplaceEmail   = "user_replace_email"
	VerificationSceneUserUnbindPhone    = "user_unbind_phone"
	VerificationSceneUserUnbindEmail    = "user_unbind_email"
	VerificationSceneUserUnbindSocial   = "user_unbind_social"
	VerificationSceneUserDisableTotp    = "user_disable_totp"
	VerificationSceneUserRegenRecovery  = "user_regenerate_recovery_codes"
	VerificationSceneUserDeletePasskey  = "user_delete_passkey"
	VerificationSceneUserDisablePwd     = "user_disable_password_login"
	VerificationSceneUserChangePassword = "user_change_password"
	VerificationSceneUserRequestClosure = "user_request_account_closure"
)

const (
	VerificationStatusPending  = "pending"
	VerificationStatusSent     = "sent"
	VerificationStatusVerified = "verified"
	VerificationStatusConsumed = "consumed"
	VerificationStatusExpired  = "expired"
	VerificationStatusCanceled = "canceled"
)

const (
	ProofTypeSMSCode        = "sms_code"
	ProofTypeEmailCode      = "email_code"
	ProofTypeEmailLink      = "email_link"
	ProofTypeSocialState    = "social_state"
	ProofTypeRecoveryTicket = "recovery_ticket"
	ProofTypePasskey        = "passkey"
)

const (
	ProofChannelSMS     = "sms"
	ProofChannelEmail   = "email"
	ProofChannelSocial  = "social"
	ProofChannelPasskey = "passkey"
)

const (
	VerificationMethodGeeTest      = "geetest"
	VerificationMethodCaptcha      = "captcha"
	VerificationMethodSMSCode      = "sms_code"
	VerificationMethodEmailCode    = "email_code"
	VerificationMethodEmailLink    = "email_link"
	VerificationMethodTOTP         = "totp"
	VerificationMethodRecoveryCode = "recovery_code"
	VerificationMethodPasskey      = "passkey"
)

const (
	AccountClosureStatusNone      = "none"
	AccountClosureStatusPending   = "pending"
	AccountClosureStatusCancelled = "cancelled"
)

const (
	ProviderTypeOAuth2   = "oauth2"
	ProviderTypeMiniApp  = "miniapp"
	ProviderTypePlatform = "platform"
)

const (
	SocialProviderQQOAuth         = "qq_oauth"
	SocialProviderWechatOAuth     = "wechat_oa_oauth"
	SocialProviderWechatMiniPhone = "wechat_miniapp_phone"
	SocialProviderAlipayMiniPhone = "alipay_miniapp_phone"
	SocialProviderDingTalkOAuth   = "dingtalk_oauth"
)
