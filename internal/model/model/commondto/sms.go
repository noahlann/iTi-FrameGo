package commondto

import (
	"github.com/gogf/gf/v2/container/gmap"
)

// 发送验证码
type SendSmsInp struct {
	Event    string        `json:"event" dc:"事件" v:"required#validation.event.required"`  // 必填
	Phone    string        `json:"phone" dc:"手机号" v:"required#validation.phone.required"` // 必填
	Code     string        `json:"code" dc:"验证码"`
	Expire   int           `json:"expire" dc:"验证码过期时间(m)"`
	Content  *gmap.ListMap `json:"content" dc:"短信模板参数"` // 模板参数 key:value
	Template string        `json:"-" dc:"短信模板 "`
}

// 校验验证码
type VerifySmsCodeInp struct {
	Event string `json:"event"     dc:"事件"`  // 必填
	Phone string `json:"phone"    dc:"手机号"`  // 必填
	Code  string `json:"code"      dc:"验证码"` // 必填
}
