package common

import (
	"iTi-FrameGo/internal/model/model/commondto"

	"github.com/gogf/gf/v2/frame/g"
)

type SendSmsCodeReq struct {
	g.Meta `path:"/sms/send-code" tags:"Common" method:"post" summary:"发送验证码短信"`
	*commondto.SendSmsInp
}

type SendSmsCodeRes struct {
	g.Meta `mime:"application/json"`
}
