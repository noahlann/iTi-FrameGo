package commondto

import "github.com/gogf/gf/v2/frame/g"

// 发送邮件
type SendEmsInp struct {
	Event    string `json:"event"   v:"required#validation.event.required"    description:"事件"`
	Email    string `json:"email"   v:"required#validation.email.required"   description:"邮箱地址"`
	Code     string `json:"code"      description:"验证码"`
	Content  string `json:"content"      description:"邮件内容"`
	Template string `json:"-"         description:"发信模板"`
	TplData  g.Map  `json:"-" description:"模板变量"`
}

// 校验验证码
type VerifyEmsCodeInp struct {
	Event string `json:"event"   v:"required#validation.event.required"    description:"事件"`
	Email string `json:"email"   v:"required#validation.email.required"   description:"邮箱地址"`
	Code  string `json:"code"      description:"验证码"`
}
