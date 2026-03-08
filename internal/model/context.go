package model

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Context 自定义业务上下文
type Context struct {
	Response *Response `json:"response"` // 请求响应
	Data     g.Map     `json:"data"`     // 自定义KV
}
