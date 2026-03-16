package response

import (
	"iTi-FrameGo/internal/library/contexts"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/utility/errs"
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

// Exit 设置错误，由 ResponseHandler 统一处理
func Exit(r *ghttp.Request, err error) {
	r.SetError(err)
	r.Exit()
}

// ExitWithCode 使用错误码设置错误，key 为 i18n 消息键
func ExitWithCode(r *ghttp.Request, code int, key string, message ...string) {
	msg := key
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	r.SetError(gerror.NewCode(errs.Code(code, key), msg))
	r.Exit()
}

// ExitWithStatus 设置错误并指定 HTTP 状态码
func ExitWithStatus(r *ghttp.Request, httpStatus int, err error) {
	r.Response.WriteStatus(httpStatus)
	r.SetError(err)
	r.Exit()
}

// ExitWithCodeAndStatus 使用错误码和指定 HTTP 状态码
func ExitWithCodeAndStatus(r *ghttp.Request, httpStatus, code int, key string, message ...string) {
	msg := key
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	r.Response.WriteStatus(httpStatus)
	r.SetError(gerror.NewCode(errs.Code(code, key), msg))
	r.Exit()
}

// ExitUnauthorized 401 未认证
func ExitUnauthorized(r *ghttp.Request, code int, key string, message ...string) {
	ExitWithCodeAndStatus(r, http.StatusUnauthorized, code, key, message...)
}

// ExitForbidden 403 无权限
func ExitForbidden(r *ghttp.Request, code int, key string, message ...string) {
	ExitWithCodeAndStatus(r, http.StatusForbidden, code, key, message...)
}

// JsonExit 返回JSON数据并退出
// Deprecated: 建议使用 Exit，让 ResponseHandler 统一处理
func JsonExit(r *ghttp.Request, code int, message string, data ...any) {
	RJson(r, code, "", message, data...)
	r.Exit()
}

// JsonExitWithKey 返回JSON数据并退出，支持 i18n key
func JsonExitWithKey(r *ghttp.Request, code int, key, message string, data ...any) {
	RJson(r, code, key, message, data...)
	r.Exit()
}

// RXml xml响应
func RXml(r *ghttp.Request, code int, key, message string, data ...any) {
	res := buildResponse(r, code, key, message, data...)
	r.Response.ClearBuffer()
	r.Response.WriteXml(gconv.Map(res))
	contexts.SetResponse(r.Context(), res)
}

// RJson 标准JSON响应
func RJson(r *ghttp.Request, code int, key, message string, data ...any) {
	res := buildResponse(r, code, key, message, data...)
	r.Response.ClearBuffer()
	r.Response.WriteJson(res)
	contexts.SetResponse(r.Context(), res)
}

// RJsonWithI18n 带 i18n 翻译的 JSON 响应
func RJsonWithI18n(r *ghttp.Request, code int, key string, data ...any) {
	ctx := r.Context()
	t := g.I18n()

	message := t.T(ctx, key)
	if message == key {
		message = t.T(ctx, gconv.String(code))
	}

	res := buildResponse(r, code, key, message, data...)
	r.Response.ClearBuffer()
	r.Response.WriteJson(res)
	contexts.SetResponse(r.Context(), res)
}

// buildResponse 构建响应结构
func buildResponse(r *ghttp.Request, code int, key, message string, data ...any) *model.Response {
	responseData := any(nil)
	if len(data) > 0 {
		responseData = data[0]
	}

	res := &model.Response{
		Code:      code,
		Key:       key,
		Message:   message,
		Timestamp: gtime.Timestamp(),
		TraceID:   gctx.CtxId(r.Context()),
	}

	if gcode.CodeOK.Code() == code {
		res.Data = responseData
	} else {
		res.Error = responseData
	}

	return res
}

// CustomJson 自定义JSON响应
func CustomJson(r *ghttp.Request, content any) {
	r.Response.ClearBuffer()
	r.Response.WriteJson(content)
	contexts.SetResponse(r.Context(), &model.Response{
		Code:      0,
		Message:   "",
		Data:      content,
		Error:     nil,
		Timestamp: gtime.Timestamp(),
		TraceID:   gctx.CtxId(r.Context()),
	})
}

// Redirect 重定向
func Redirect(r *ghttp.Request, location string, code ...int) {
	r.Response.RedirectTo(location, code...)
}

// RText 返回文本
func RText(r *ghttp.Request, message string) {
	r.Response.ClearBuffer()
	r.Response.Write(message)
}
