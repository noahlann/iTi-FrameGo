package middleware

import (
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/library/contexts"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/utility/cfg"
	"iTi-FrameGo/utility/charset"
	"iTi-FrameGo/utility/util"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gmeta"
)

// ResponseHandler HTTP响应统一处理
func (s *sMiddleware) ResponseHandler(r *ghttp.Request) {
	r.Middleware.Next()

	// HTTP 错误状态码接管
	switch r.Response.Status {
	case 403:
		r.Response.Writeln("403 - 网站拒绝显示此网页")
		return
	case 404:
		r.Response.Writeln("404 - 你似乎来到了没有知识存在的荒原…")
		return
	}

	contentType := getContentType(r)
	hasError := r.GetError() != nil

	// 已存在响应且无错误时直接返回（避免 api.json 等被二次封装）
	if !hasError && r.Response.BufferLength() > 0 {
		return
	}

	// SSE 流式响应不处理
	if contentType == consts.HTTPContentTypeStream {
		return
	}

	switch contentType {
	case consts.HTTPContentTypeHtml:
		s.responseHtml(r)
	case consts.HTTPContentTypeXml:
		s.responseXml(r)
	default:
		s.responseJson(r)
	}
}

func (s *sMiddleware) responseHtml(r *ghttp.Request) {
	result := s.parseResponse(r)
	if result.Code == gcode.CodeOK.Code() {
		return
	}

	r.Response.ClearBuffer()
	_ = r.Response.WriteTplContent(util.DefaultErrorTplContent(r.Context()), g.Map{
		"code":    result.Code,
		"message": result.Message,
		"stack":   result.Error,
	})
}

func (s *sMiddleware) responseXml(r *ghttp.Request) {
	result := s.parseResponse(r)
	data := result.Data
	if result.Code != gcode.CodeOK.Code() {
		data = result.Error
	}

	r.Response.ClearBuffer()
	r.Response.WriteXml(gconv.Map(&model.Response{
		Code:      result.Code,
		Key:       result.Key,
		Message:   result.Message,
		Data:      data,
		Timestamp: result.Timestamp,
		TraceID:   result.TraceID,
	}))
	contexts.SetResponse(r.Context(), result)
}

func (s *sMiddleware) responseJson(r *ghttp.Request) {
	result := s.parseResponse(r)
	r.Response.ClearBuffer()
	r.Response.WriteJson(result)
	contexts.SetResponse(r.Context(), result)
}

// parseResponse 解析响应数据，支持 i18n 翻译
// 支持两种错误处理方式：
// 1. gerror.NewCode / gerror.WrapCode：使用错误码进行 i18n 翻译
// 2. gerror.New / gerror.Wrap：直接使用错误消息作为返回信息（code 默认为 -1）
func (s *sMiddleware) parseResponse(r *ghttp.Request) *model.Response {
	ctx := r.Context()
	err := r.GetError()

	result := &model.Response{
		Timestamp: gtime.Timestamp(),
		TraceID:   gctx.CtxId(ctx),
	}

	if err == nil {
		result.Code = gcode.CodeOK.Code()
		result.Key = "success"
		result.Message = s.translateMessage(r, "success", "操作成功")
		result.Data = r.GetHandlerResponse()
		return result
	}

	// 解析错误信息
	errCode := gerror.Code(err)
	result.Code = errCode.Code()

	// 判断是否使用了 NewCode/WrapCode（有明确的错误码）
	// gcode.CodeNil.Code() == -1 表示使用的是 New/Wrap（无错误码）
	if errCode.Code() == gcode.CodeNil.Code() {
		// 无错误码模式：直接使用错误消息
		result.Key = ""
		result.Message = err.Error()
	} else {
		// 有错误码模式：使用 i18n 翻译
		i18nKey := errCode.Message()
		if i18nKey == "" {
			i18nKey = gconv.String(result.Code)
		}
		result.Key = i18nKey

		// i18n 翻译消息
		originalMsg := gerror.Cause(err).Error()
		result.Message = s.translateMessage(r, i18nKey, originalMsg)
	}

	// Debug 模式下额外返回错误堆栈
	if cfg.Debug(ctx) {
		if getContentType(r) == consts.HTTPContentTypeHtml {
			result.Error = charset.SerializeStack(err)
		} else {
			result.Error = charset.ParseErrStack(err)
		}
	}

	s.logError(ctx, result.Code, err)
	return result
}

// translateMessage 翻译消息，未找到翻译时使用 fallback
func (s *sMiddleware) translateMessage(r *ghttp.Request, key, fallback string) string {
	if key == "" {
		return fallback
	}
	translated := g.I18n().T(r.GetCtx(), key)
	if translated == key {
		return fallback
	}
	return translated
}

func (s *sMiddleware) logError(ctx g.Ctx, code int, err error) {
	if code == gcode.CodeNil.Code() {
		g.Log().Stdout(false).Infof(ctx, "exception:%v", err)
	} else {
		g.Log().Errorf(ctx, "exception:%v", err)
	}
}

func getContentType(r *ghttp.Request) (contentType string) {
	contentType = r.Response.Header().Get("Content-Type")
	if contentType != "" {
		return
	}
	mime := gmeta.Get(r.GetHandlerResponse(), "mime").String()
	if mime == "" {
		contentType = consts.HTTPContentTypeJson
	} else {
		contentType = mime
	}
	return
}
