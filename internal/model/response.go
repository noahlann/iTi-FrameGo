package model

// Response 自定义 HTTP 响应结构
type Response struct {
	Code      int    `json:"code" example:"0" d:"0" description:"状态码"`
	Key       string `json:"key,omitempty" example:"success" description:"i18n消息键，供前端自行翻译使用"`
	Message   string `json:"message,omitempty" example:"操作成功" description:"提示消息（已翻译）"`
	Data      any    `json:"data,omitempty" description:"数据"`
	Error     any    `json:"error,omitempty" description:"错误数据"`
	Timestamp int64  `json:"timestamp" example:"1640966400" description:"服务器时间戳"`
	TraceID   string `json:"traceID" v:"0" example:"d0bb93048bc5c9164cdee845dcb7f820" description:"链路ID"`
}
