package apidto

import (
	"context"
	"iTi-FrameGo/utility/crypto"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
)

type SecurityTotpSetupInp struct {
}

type SecurityTotpConfirmInp struct {
	Code string `json:"code" v:"required" dc:"TOTP验证码"`
}

type SecurityTotpDisableInp struct {
	OperationToken string `json:"operationToken" v:"required" dc:"操作票据"`
}

type SecurityRecoveryCodesRegenerateInp struct {
	OperationToken string `json:"operationToken" v:"required" dc:"操作票据"`
}

type SecurityPasskeyRegisterOptionsInp struct {
	DisplayName string `json:"displayName" dc:"展示名称"`
}

type SecurityPasskeyRegisterVerifyInp struct {
	SessionID string `json:"sessionId" v:"required" dc:"会话ID"`
	Response  string `json:"response" v:"required" dc:"浏览器返回的JSON"`
}

type SecurityPasskeyDeleteInp struct {
	CredentialId   string `json:"credentialId" p:"credentialId" v:"required" dc:"凭证ID"`
	OperationToken string `json:"operationToken" v:"required" dc:"操作票据"`
}

type SecurityTotpSetupModel struct {
	Secret string `json:"secret"`
	URL    string `json:"url"`
}

type SecurityPasskeyOptionsModel struct {
	SessionID string         `json:"sessionId"`
	Options   map[string]any `json:"options"`
}

type ResetPasswordByCodeInp struct {
	Phone       string `json:"phone" dc:"手机号"`
	Email       string `json:"email" dc:"邮箱"`
	Code        string `json:"code" dc:"验证码"`
	NewPassword string `json:"newPassword" dc:"新密码"`
}

func (in *ResetPasswordByCodeInp) Filter(ctx context.Context) error {
	if in.Phone == "" && in.Email == "" {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.code_login.subject.required"))
	}
	if in.Code == "" {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.code.required"))
	}
	if in.NewPassword == "" {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.password.required"))
	}
	password, err := crypto.DecryptText(in.NewPassword)
	if err != nil {
		return err
	}
	if err = g.Validator().Data(password).Rules("password").Messages("auth.password.rule.invalid").Run(ctx); err != nil {
		return err
	}
	in.NewPassword = password
	return nil
}
