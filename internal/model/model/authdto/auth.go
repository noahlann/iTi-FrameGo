package authdto

import (
	"context"
	"iTi-FrameGo/utility/crypto"
	"iTi-FrameGo/utility/errs"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// 密码登录
type PasswordLoginInp struct {
	Username string `json:"username" dc:"用户名"`
	Phone    string `json:"phone" dc:"手机号码"`
	Email    string `json:"email" dc:"邮箱"`
	Password string `json:"password" v:"required#validation.password.required" dc:"密码"`
	Device   string `json:"device" v:"required#validation.device.required" dc:"登录设备类型"`
	UserType string `json:"userType" dc:"账号类型"`
}

func (in *PasswordLoginInp) Filter(ctx context.Context) (err error) {
	if in.Username == "" && in.Phone == "" && in.Email == "" {
		err = errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.login.subject.required"))
	}
	return
}

// 验证码登录
type CodeLoginInp struct {
	Phone    string `json:"phone" dc:"手机号"`
	Email    string `json:"email" dc:"邮箱"`
	Code     string `json:"code" v:"required#validation.code.required" dc:"验证码"`
	Device   string `json:"device" v:"required#validation.device.required" dc:"登录设备类型"`
	UserType string `json:"userType" dc:"账号类型"`
}

func (in *CodeLoginInp) Filter(ctx context.Context) (err error) {
	if in.Phone == "" && in.Email == "" {
		err = errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.code_login.subject.required"))
	}
	return
}

// 注册
type RegisterInp struct {
	Username string `json:"username" dc:"用户名"`
	Phone    string `json:"phone" dc:"手机号码"`
	Email    string `json:"email" dc:"邮箱"`
	Password string `json:"password" dc:"密码"`
	Code     string `json:"code" dc:"验证码"`
	Device   string `json:"device" dc:"登录设备类型"`
	UserType string `json:"userType" dc:"账号类型"`
}

func (in *RegisterInp) Filter(ctx context.Context) (err error) {
	if in.Username == "" && in.Phone == "" && in.Email == "" {
		err = errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.register.subject.required"))
		return
	}

	if in.Password == "" && in.Code == "" {
		err = errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.register.credential.required"))
		return
	}

	if in.Code != "" && in.Phone == "" && in.Email == "" {
		err = errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.register.code.subject.required"))
		return
	}

	if in.Password != "" {
		password, err2 := crypto.DecryptText(in.Password)
		if err2 != nil {
			return err2
		}

		if err = g.Validator().Data(password).Rules("password").Messages("auth.password.rule.invalid").Run(ctx); err != nil {
			return
		}
		in.Password = password
	}
	return
}

// 刷新Token
type RefreshTokenInp struct {
	RefreshToken string `json:"refreshToken" v:"required#validation.refresh_token.required" dc:"刷新凭证"`
	UserType     string `json:"userType" dc:"账号类型"`
}

func (in *RefreshTokenInp) Filter(ctx context.Context) (err error) {
	if in.RefreshToken == "" {
		if r := ghttp.RequestFromCtx(ctx); r != nil {
			in.RefreshToken = extractRefreshToken(r.GetHeader("Authorization"))
			if in.RefreshToken == "" {
				in.RefreshToken = extractRefreshToken(r.GetHeader("X-Refresh-Token"))
			}
		}
	}
	if in.RefreshToken == "" {
		err = errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.refresh_token.required"))
	}
	return
}

func extractRefreshToken(headerValue string) string {
	headerValue = strings.TrimSpace(headerValue)
	if headerValue == "" {
		return ""
	}
	if len(headerValue) >= 7 && strings.EqualFold(headerValue[:7], "Bearer ") {
		return strings.TrimSpace(headerValue[7:])
	}
	return headerValue
}

// 统一Token模型
type TokenModel struct {
	*SaTokenModel
}

// SaToken风格 登录模型
type SaTokenModel struct {
	Token            string `json:"token" dc:"访问凭证"`
	TokenName        string `json:"tokenName" dc:"凭证名称"`
	AutoRenew        bool   `json:"autoRenew" dc:"是否自动续签"`
	ExpiresIn        int64  `json:"expiresIn" dc:"访问凭证过期时间(s)"`
	UserType         string `json:"userType" dc:"账号类型，多账号体系"`
	Device           string `json:"device" dc:"登录设备类型"`
	RefreshToken     string `json:"refreshToken,omitempty" dc:"刷新凭证"`
	RefreshExpiresIn int64  `json:"refreshExpiresIn,omitempty" dc:"刷新凭证过期时间(s)"`
}

// JWT风格 登录模型
type JwtTokenModel struct {
	AccessToken      string `json:"access_token" dc:"访问凭证"`
	RefreshToken     string `json:"refresh_token" dc:"刷新凭证"`
	ExpiresIn        int64  `json:"expires_in" dc:"访问凭证过期时间(s)"`
	RefreshExpiresIn int64  `json:"refresh_expires_in" dc:"刷新凭证过期时间(s)"`
	TokenType        string `json:"token_type" dc:"凭证类型 通常为Bearer"`
	Scope            string `json:"scope" dc:"授权范围"`
	IssuedAt         int64  `json:"issued_at" dc:"签发时间"`
}
