package authdto

import (
	"context"
	"iTi-FrameGo/utility/crypto"
	"iTi-FrameGo/utility/errs"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
)

// 密码登录
type PasswordLoginInp struct {
	Username        string `json:"username" dc:"用户名"`
	Phone           string `json:"phone" dc:"手机号码"`
	Email           string `json:"email" dc:"邮箱"`
	Password        string `json:"password" v:"required#validation.password.required" dc:"密码"`
	Device          string `json:"device" v:"required#validation.device.required" dc:"登录设备类型"`
	UserType        string `json:"userType" dc:"账号类型"`
	BotSessionToken string `json:"botSessionToken" dc:"BOT验证会话"`
}

func (in *PasswordLoginInp) Filter(ctx context.Context) (err error) {
	if in.Username == "" && in.Phone == "" && in.Email == "" {
		err = errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.login.subject.required"))
	}
	if in.Password != "" {
		if password, err2 := crypto.DecryptText(in.Password); err2 == nil {
			in.Password = password
		}
	}
	return
}

// 验证码登录
type CodeLoginInp struct {
	Phone           string `json:"phone" dc:"手机号"`
	Email           string `json:"email" dc:"邮箱"`
	Code            string `json:"code" v:"required#validation.code.required" dc:"验证码"`
	Device          string `json:"device" v:"required#validation.device.required" dc:"登录设备类型"`
	UserType        string `json:"userType" dc:"账号类型"`
	BotSessionToken string `json:"botSessionToken" dc:"BOT验证会话"`
}

func (in *CodeLoginInp) Filter(ctx context.Context) (err error) {
	if in.Phone == "" && in.Email == "" {
		err = errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.code_login.subject.required"))
	}
	return
}

// 注册
type RegisterInp struct {
	Username        string `json:"username" dc:"用户名"`
	Phone           string `json:"phone" dc:"手机号码"`
	Email           string `json:"email" dc:"邮箱"`
	Password        string `json:"password" dc:"密码"`
	Code            string `json:"code" dc:"验证码"`
	Device          string `json:"device" dc:"登录设备类型"`
	UserType        string `json:"userType" dc:"账号类型"`
	BotSessionToken string `json:"botSessionToken" dc:"BOT验证会话"`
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
	if in.Password != "" && in.Username == "" {
		err = errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.register.username.required"))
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

type ActivateEmailInp struct {
	Ticket string `json:"ticket" v:"required#validation.code.required" dc:"激活票据"`
}

type ForgotPasswordInp struct {
	Phone           string `json:"phone" dc:"手机号"`
	Email           string `json:"email" dc:"邮箱"`
	BotSessionToken string `json:"botSessionToken" dc:"BOT验证会话"`
}

func (in *ForgotPasswordInp) Filter(ctx context.Context) (err error) {
	if in.Phone == "" && in.Email == "" {
		err = errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.code_login.subject.required"))
	}
	return
}

type SendLinkInp struct {
	Scene           string `json:"scene" v:"required" dc:"场景"`
	Email           string `json:"email" v:"required#validation.email.required" dc:"邮箱"`
	BotSessionToken string `json:"botSessionToken" dc:"BOT验证会话"`
}

type ResetPasswordInp struct {
	Ticket      string `json:"ticket" dc:"邮箱票据"`
	Phone       string `json:"phone" dc:"手机号"`
	Email       string `json:"email" dc:"邮箱"`
	Code        string `json:"code" dc:"验证码"`
	NewPassword string `json:"newPassword" dc:"新密码"`
}

func (in *ResetPasswordInp) Filter(ctx context.Context) (err error) {
	if in.Ticket == "" {
		if in.Phone == "" && in.Email == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "auth.code_login.subject.required"))
		}
		if in.Code == "" {
			return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.code.required"))
		}
	}
	if in.NewPassword == "" {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.password.required"))
	}
	password, err2 := crypto.DecryptText(in.NewPassword)
	if err2 != nil {
		return err2
	}
	if err = g.Validator().Data(password).Rules("password").Messages("auth.password.rule.invalid").Run(ctx); err != nil {
		return
	}
	in.NewPassword = password
	return
}

type MFAVerifyInp struct {
	ChallengeToken   string `json:"challengeToken" v:"required#validation.code.required" dc:"挑战票据"`
	Method           string `json:"method" dc:"验证方法"`
	Code             string `json:"code" dc:"验证码"`
	RecoveryCode     string `json:"recoveryCode" dc:"恢复码"`
	PasskeySessionID string `json:"passkeySessionId" dc:"通行密钥会话ID"`
	PasskeyResponse  string `json:"passkeyResponse" dc:"通行密钥响应"`
	UserType         string `json:"userType" dc:"账号类型"`
}

func (in *MFAVerifyInp) Filter(ctx context.Context) error {
	if in.Method == "" {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.code.required"))
	}
	return nil
}

type MFAChallengeSendCodeInp struct {
	ChallengeToken string `json:"challengeToken" v:"required#validation.code.required" dc:"挑战票据"`
	Method         string `json:"method" v:"required#validation.code.required" dc:"验证方法"`
	UserType       string `json:"userType" dc:"账号类型"`
}

type SocialLoginInp struct {
	ProviderKey  string `json:"providerKey" dc:"提供商标识" v:"required"`
	Code         string `json:"code" dc:"授权码"`
	RedirectURI  string `json:"redirectUri" dc:"回调地址"`
	State        string `json:"state" dc:"状态值"`
	CodeVerifier string `json:"codeVerifier" dc:"PKCE验证码"`
	AppId        string `json:"appId" dc:"应用标识"`
	Payload      g.Map  `json:"payload" dc:"扩展载荷"`
	Device       string `json:"device" dc:"登录设备类型"`
	UserType     string `json:"userType" dc:"账号类型"`
}

type SocialLoginStartInp struct {
	ProviderKey string `json:"providerKey" dc:"提供商标识" v:"required"`
	RedirectURI string `json:"redirectUri" dc:"回调地址"`
	AppId       string `json:"appId" dc:"应用标识"`
}

type SocialLoginStartModel struct {
	ProviderKey  string `json:"providerKey"`
	AuthorizeURL string `json:"authorizeUrl,omitempty"`
	FlowType     string `json:"flowType"`
}

type PasskeyLoginOptionsInp struct {
	Username string `json:"username" dc:"用户名"`
	Phone    string `json:"phone" dc:"手机号"`
	Email    string `json:"email" dc:"邮箱"`
	UserType string `json:"userType" dc:"账号类型"`
}

func (in *PasskeyLoginOptionsInp) Filter(ctx context.Context) error {
	return nil
}

type PasskeyLoginVerifyInp struct {
	SessionID string `json:"sessionId" v:"required" dc:"会话ID"`
	Response  string `json:"response" v:"required" dc:"浏览器返回的JSON"`
	UserType  string `json:"userType" dc:"账号类型"`
	Device    string `json:"device" dc:"登录设备"`
}

type AccountClosureCancelInp struct {
	ChallengeToken   string `json:"challengeToken" v:"required#validation.code.required" dc:"挑战票据"`
	Method           string `json:"method" dc:"验证方法"`
	Code             string `json:"code" dc:"验证码"`
	RecoveryCode     string `json:"recoveryCode" dc:"恢复码"`
	PasskeySessionID string `json:"passkeySessionId" dc:"通行密钥会话ID"`
	PasskeyResponse  string `json:"passkeyResponse" dc:"通行密钥响应"`
	UserType         string `json:"userType" dc:"账号类型"`
	Device           string `json:"device" dc:"登录设备"`
}

func (in *AccountClosureCancelInp) Filter(ctx context.Context) error {
	if in.Method == "" {
		return errs.New(errs.Code(gcode.CodeBusinessValidationFailed.Code(), "validation.code.required"))
	}
	return nil
}

type ChallengeModel struct {
	ChallengeToken string      `json:"challengeToken" dc:"挑战票据"`
	Methods        []string    `json:"methods" dc:"可用验证方法"`
	ExpiresAt      *gtime.Time `json:"expiresAt,omitempty" dc:"过期时间"`
	MaskedTarget   string      `json:"maskedTarget,omitempty" dc:"掩码目标"`
}

type AccountStateModel struct {
	ActivationRequired bool        `json:"activationRequired"`
	ActivatedAt        *gtime.Time `json:"activatedAt,omitempty"`
	EmailVerifiedAt    *gtime.Time `json:"emailVerifiedAt,omitempty"`
	PhoneVerifiedAt    *gtime.Time `json:"phoneVerifiedAt,omitempty"`
	MFAEnabled         bool        `json:"mfaEnabled"`
}

type SocialBindPreview struct {
	ProviderKey string `json:"providerKey"`
	Nickname    string `json:"nickname,omitempty"`
	Avatar      string `json:"avatar,omitempty"`
	Subject     string `json:"subject,omitempty"`
}

type ClosureStateModel struct {
	Status        string      `json:"status"`
	RequestedAt   *gtime.Time `json:"requestedAt,omitempty"`
	EffectiveAt   *gtime.Time `json:"effectiveAt,omitempty"`
	RemainingDays int         `json:"remainingDays"`
	CanCancel     bool        `json:"canCancel"`
}

type AuthFlowResult struct {
	Outcome      string             `json:"outcome" dc:"认证结果态"`
	Token        *TokenModel        `json:"token,omitempty" dc:"令牌"`
	Challenge    *ChallengeModel    `json:"challenge,omitempty" dc:"挑战信息"`
	AccountState *AccountStateModel `json:"accountState,omitempty" dc:"账号状态"`
	ClosureState *ClosureStateModel `json:"closureState,omitempty" dc:"注销状态"`
	NextAction   string             `json:"nextAction,omitempty" dc:"建议下一步"`
	BindPreview  *SocialBindPreview `json:"bindPreview,omitempty" dc:"待绑定预览"`
	Message      string             `json:"message,omitempty" dc:"附加消息"`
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
