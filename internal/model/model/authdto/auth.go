package authdto

import (
	"context"
	"iTi-FrameGo/utility/crypto"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// 密码登录
type PasswordLoginInp struct {
	Username string `json:"username" dc:"用户名"`
	Phone    string `json:"phone" dc:"手机号码"`
	Email    string `json:"email" dc:"邮箱"`
	Password string `json:"password" v:"required#密码必填" dc:"密码"`
	Device   string `json:"device" v:"required#设备必填" dc:"登录设备类型"`
}

func (in *PasswordLoginInp) Filter(ctx context.Context) (err error) {
	if in.Username == "" && in.Phone == "" && in.Email == "" {
		err = gerror.New("至少需要提供一种登录主体（用户名、手机号、邮箱）")
	}
	return
}

// 验证码登录
type CodeLoginInp struct {
	Phone  string `json:"phone" dc:"手机号"`
	Email  string `json:"email" dc:"邮箱"`
	Code   string `json:"code" v:"required#验证码必填" dc:"验证码"`
	Device string `json:"device" v:"required#设备必填" dc:"登录设备类型"`
}

func (in *CodeLoginInp) Filter(ctx context.Context) (err error) {
	if in.Phone == "" && in.Email == "" {
		err = gerror.New("至少需要提供一种登录主体（手机号、邮箱）")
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
}

func (in *RegisterInp) Filter(ctx context.Context) (err error) {
	if in.Username == "" && in.Phone == "" && in.Email == "" {
		err = gerror.New("至少需要提供一种注册主体（用户名、手机号、邮箱）")
		return
	}

	if in.Password == "" && in.Code == "" {
		err = gerror.New("密码或验证码不能同时为空")
		return
	}

	if in.Code != "" && in.Phone == "" && in.Email == "" {
		err = gerror.New("验证码注册时，必须提供手机号或邮箱")
		return
	}

	if in.Password != "" {
		// 解密密码
		password, err2 := crypto.DecryptText(in.Password)
		if err2 != nil {
			return err2
		}

		if err = g.Validator().Data(password).Rules("password").Messages("密码长度在6~18之间").Run(ctx); err != nil {
			return
		}
		in.Password = password
	}
	return
}

// 统一Token模型
type TokenModel struct {
	*SaTokenModel
}

// SaToken风格 登录模型
type SaTokenModel struct {
	Token     string `json:"token" dc:"访问凭证"`
	TokenName string `json:"tokenName" dc:"凭证名称"`
	AutoRenew bool   `json:"autoRenew" dc:"是否自动续签"`
	ExpiresIn int64  `json:"expiresIn" dc:"访问凭证过期时间(s)"`
	UserType  string `json:"userType" dc:"账号类型，多账号体系"`
	Device    string `json:"device" dc:"登录设备类型"`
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
