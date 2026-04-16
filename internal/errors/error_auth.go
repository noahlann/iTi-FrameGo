package errors

import "github.com/gogf/gf/v2/errors/gcode"

// Auth异常
var (
	ErrAuthConfigGetFailed         = gcode.New(CodeAuthConfigGetFailed, "auth.config.get.failed", nil)
	ErrAuthLoginFailed             = gcode.New(CodeAuthLoginFailed, "auth.login.failed", nil)
	ErrAuthSessionGetFailed        = gcode.New(CodeAuthSessionGetFailed, "auth.session.get.failed", nil)
	ErrAuthUserLoadFailed          = gcode.New(CodeAuthUserLoadFailed, "auth.user.load.failed", nil)
	ErrAuthActivationRequired      = gcode.New(CodeAuthActivationRequired, "auth.activation.required", nil)
	ErrAuthMFAVerifyRequired       = gcode.New(CodeAuthMFAVerifyRequired, "auth.mfa.required", nil)
	ErrAuthMFACodeInvalid          = gcode.New(CodeAuthMFACodeInvalid, "auth.mfa.code.invalid", nil)
	ErrAuthMFATokenInvalid         = gcode.New(CodeAuthMFATokenInvalid, "auth.mfa.token.invalid", nil)
	ErrAuthProofInvalid            = gcode.New(CodeAuthProofInvalid, "auth.proof.invalid", nil)
	ErrAuthProofExpired            = gcode.New(CodeAuthProofExpired, "auth.proof.expired", nil)
	ErrAuthVerificationRequired    = gcode.New(CodeAuthVerificationRequired, "auth.verification.required", nil)
	ErrAuthSocialProviderInvalid   = gcode.New(CodeAuthSocialProviderInvalid, "auth.social.provider.invalid", nil)
	ErrAuthSocialBindRequired      = gcode.New(CodeAuthSocialBindRequired, "auth.social.bind.required", nil)
	ErrAuthPasskeyNotReady         = gcode.New(CodeAuthPasskeyNotReady, "auth.passkey.not_ready", nil)
	ErrAuthRecoveryRequestRequired = gcode.New(CodeAuthRecoveryRequestRequired, "auth.recovery.request.required", nil)
)
