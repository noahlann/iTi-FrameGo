package common

import (
	"github.com/gogf/gf/v2/frame/g"
)

type BotInitReq struct {
	g.Meta `path:"/verification/bot/init" tags:"Common-Verification" method:"post" summary:"初始化BOT验证"`
	Scene  string `json:"scene" v:"required" dc:"场景"`
}

type BotInitRes struct {
	g.Meta        `mime:"application/json"`
	ProviderKey   string `json:"providerKey"`
	SessionToken  string `json:"sessionToken"`
	CaptchaID     string `json:"captchaId,omitempty"`
	CaptchaBase64 string `json:"captchaBase64,omitempty"`
}

type BotVerifyReq struct {
	g.Meta       `path:"/verification/bot/verify" tags:"Common-Verification" method:"post" summary:"提交BOT验证结果"`
	SessionToken string `json:"sessionToken" v:"required" dc:"验证会话"`
	Answer       string `json:"answer" dc:"验证码答案"`
}

type BotVerifyRes struct {
	g.Meta   `mime:"application/json"`
	Verified bool `json:"verified"`
}

type VerificationSmsSendCodeReq struct {
	g.Meta          `path:"/verification/sms/send-code" tags:"Common-Verification" method:"post" summary:"发送短信验证码"`
	Scene           string `json:"scene" v:"required" dc:"场景"`
	Phone           string `json:"phone" v:"required" dc:"手机号"`
	BotSessionToken string `json:"botSessionToken" dc:"BOT验证会话"`
}

type VerificationSmsSendCodeRes struct {
	g.Meta  `mime:"application/json"`
	Sent    bool   `json:"sent"`
	Channel string `json:"channel"`
	Scene   string `json:"scene"`
}

type VerificationEmailSendCodeReq struct {
	g.Meta          `path:"/verification/email/send-code" tags:"Common-Verification" method:"post" summary:"发送邮件验证码"`
	Scene           string `json:"scene" v:"required" dc:"场景"`
	Email           string `json:"email" v:"required" dc:"邮箱"`
	BotSessionToken string `json:"botSessionToken" dc:"BOT验证会话"`
}

type VerificationEmailSendCodeRes struct {
	g.Meta  `mime:"application/json"`
	Sent    bool   `json:"sent"`
	Channel string `json:"channel"`
	Scene   string `json:"scene"`
}
