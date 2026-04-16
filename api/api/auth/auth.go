package auth

import (
	"iTi-FrameGo/internal/library/passkey"
	"iTi-FrameGo/internal/model/model/authdto"

	"github.com/gogf/gf/v2/frame/g"
)

type PasswordLoginReq struct {
	g.Meta `path:"/auth/login/password" tags:"Auth" method:"post" summary:"密码登录"`
	*authdto.PasswordLoginInp
}

type PasswordLoginRes struct {
	g.Meta `mime:"application/json"`
	*authdto.AuthFlowResult
}

type CodeLoginReq struct {
	g.Meta `path:"/auth/login/code" tags:"Auth" method:"post" summary:"验证码登录"`
	*authdto.CodeLoginInp
}

type CodeLoginRes struct {
	g.Meta `mime:"application/json"`
	*authdto.AuthFlowResult
}

type RegisterReq struct {
	g.Meta `path:"/auth/register" tags:"Auth" method:"post" summary:"用户注册"`
	*authdto.RegisterInp
}

type RegisterRes struct {
	g.Meta `mime:"application/json"`
	*authdto.AuthFlowResult
}

type SendLinkReq struct {
	g.Meta `path:"/auth/proof/send-link" tags:"Auth" method:"post" summary:"发送链接验证邮件"`
	*authdto.SendLinkInp
}

type SendLinkRes struct {
	g.Meta `mime:"application/json"`
	*authdto.AuthFlowResult
}

type ActivateEmailReq struct {
	g.Meta `path:"/auth/activate/email" tags:"Auth" method:"post" summary:"激活邮箱"`
	*authdto.ActivateEmailInp
}

type ActivateEmailRes struct {
	g.Meta `mime:"application/json"`
	*authdto.AuthFlowResult
}

type ForgotPasswordReq struct {
	g.Meta `path:"/auth/password/forgot" tags:"Auth" method:"post" summary:"发起找回密码"`
	*authdto.ForgotPasswordInp
}

type ForgotPasswordRes struct {
	g.Meta `mime:"application/json"`
	*authdto.AuthFlowResult
}

type ResetPasswordReq struct {
	g.Meta `path:"/auth/password/reset/submit" tags:"Auth" method:"post" summary:"提交新密码"`
	*authdto.ResetPasswordInp
}

type ResetPasswordRes struct {
	g.Meta `mime:"application/json"`
	*authdto.AuthFlowResult
}

type SocialLoginReq struct {
	g.Meta `path:"/auth/login/social" tags:"Auth" method:"post" summary:"社交登录"`
	*authdto.SocialLoginInp
}

type SocialLoginRes struct {
	g.Meta `mime:"application/json"`
	*authdto.AuthFlowResult
}

type SocialLoginStartReq struct {
	g.Meta `path:"/auth/login/social/start" tags:"Auth" method:"post" summary:"开始社交登录"`
	*authdto.SocialLoginStartInp
}

type SocialLoginStartRes struct {
	g.Meta `mime:"application/json"`
	*authdto.SocialLoginStartModel
}

type MFAVerifyReq struct {
	g.Meta `path:"/auth/mfa/challenge/verify" tags:"Auth" method:"post" summary:"验证二次认证挑战"`
	*authdto.MFAVerifyInp
}

type MFAVerifyRes struct {
	g.Meta `mime:"application/json"`
	*authdto.AuthFlowResult
}

type MFAChallengeSendCodeReq struct {
	g.Meta `path:"/auth/mfa/challenge/send-code" tags:"Auth" method:"post" summary:"发送二次认证验证码"`
	*authdto.MFAChallengeSendCodeInp
}

type MFAChallengeSendCodeRes struct {
	g.Meta `mime:"application/json"`
}

type MFAPasskeyOptionsReq struct {
	g.Meta         `path:"/auth/mfa/challenge/passkey/options" tags:"Auth" method:"post" summary:"获取MFA通行密钥挑战"`
	ChallengeToken string `json:"challengeToken" v:"required#validation.code.required" dc:"挑战票据"`
	UserType       string `json:"userType" dc:"账号类型"`
}

type MFAPasskeyOptionsRes struct {
	g.Meta `mime:"application/json"`
	*passkey.BeginLoginResult
}

type PasskeyLoginOptionsReq struct {
	g.Meta `path:"/auth/login/passkey/options" tags:"Auth" method:"post" summary:"通行密钥登录选项"`
	*authdto.PasskeyLoginOptionsInp
}

type PasskeyLoginOptionsRes struct {
	g.Meta `mime:"application/json"`
	*passkey.BeginLoginResult
}

type PasskeyLoginVerifyReq struct {
	g.Meta `path:"/auth/login/passkey/verify" tags:"Auth" method:"post" summary:"通行密钥登录验证"`
	*authdto.PasskeyLoginVerifyInp
}

type PasskeyLoginVerifyRes struct {
	g.Meta `mime:"application/json"`
	*authdto.AuthFlowResult
}

type RefreshTokenReq struct {
	g.Meta `path:"/auth/token/refresh" tags:"Auth" method:"post" summary:"刷新Token"`
	*authdto.RefreshTokenInp
}

type RefreshTokenRes struct {
	g.Meta `mime:"application/json"`
	*authdto.TokenModel
}

type LogoutReq struct {
	g.Meta `path:"/auth/logout" tags:"Auth" method:"post" summary:"退出登录"`
}

type LogoutRes struct {
	g.Meta `mime:"application/json"`
}

type AccountClosureCancelReq struct {
	g.Meta `path:"/auth/account-closure/cancel" tags:"Auth" method:"post" summary:"取消待注销账号"`
	*authdto.AccountClosureCancelInp
}

type AccountClosureCancelRes struct {
	g.Meta `mime:"application/json"`
	*authdto.AuthFlowResult
}
