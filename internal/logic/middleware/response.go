package middleware

import (
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/library/contexts"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/utility/cfg"
	"iTi-FrameGo/utility/charset"
	"iTi-FrameGo/utility/util"
	"reflect"
	"strings"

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
		result.Key, result.Message = s.resolveNoCodeError(r, err)
	} else {
		result.Key, result.Message = s.resolveCodeError(r, errCode, err)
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
func (s *sMiddleware) translateMessage(r *ghttp.Request, key, fallback string, detail ...any) string {
	if key == "" {
		return fallback
	}
	translated := g.I18n().T(r.GetCtx(), key)
	if translated == key {
		return fallback
	}
	if len(detail) > 0 && strings.Contains(translated, "%") {
		if args := convertI18nArgs(detail[0]); len(args) > 0 {
			translated = g.I18n().Tf(r.GetCtx(), key, args...)
		}
	}
	return translated
}

func (s *sMiddleware) resolveNoCodeError(r *ghttp.Request, err error) (key, message string) {
	rawMessage := gerror.Cause(err).Error()
	if translated := g.I18n().T(r.GetCtx(), rawMessage); translated != rawMessage {
		return rawMessage, translated
	}
	if isDatabaseError(rawMessage) {
		key = "common.error.db"
		return key, s.translateMessage(r, key, "数据库错误")
	}
	key = "common.error.internal"
	return key, s.translateMessage(r, key, "系统错误，请稍后重试")
}

func (s *sMiddleware) resolveCodeError(r *ghttp.Request, errCode gcode.Code, err error) (key, message string) {
	rawMessage := gerror.Cause(err).Error()
	i18nKey := errCode.Message()

	if i18nKey != "" {
		if translated := g.I18n().T(r.GetCtx(), i18nKey); translated != i18nKey {
			return i18nKey, s.translateMessage(r, i18nKey, translated, errCode.Detail())
		}
	}

	if errCode.Code() == gcode.CodeValidationFailed.Code() {
		if translatedCause := g.I18n().T(r.GetCtx(), rawMessage); translatedCause != rawMessage {
			return rawMessage, translatedCause
		}
	}

	codeKey := gconv.String(errCode.Code())
	if translated := g.I18n().T(r.GetCtx(), codeKey); translated != codeKey {
		return codeKey, translated
	}

	if errCode.Code() == gcode.CodeDbOperationError.Code() || isDatabaseError(rawMessage) {
		key = "common.error.db"
		return key, s.translateMessage(r, key, "数据库错误")
	}
	key = "common.error.internal"
	return key, s.translateMessage(r, key, "系统错误，请稍后重试")
}

func isDatabaseError(message string) bool {
	lowerMessage := strings.ToLower(message)
	databaseMarkers := []string{
		"sql",
		"mysql",
		"postgres",
		"sqlite",
		"database",
		"sqlstate",
		"duplicate entry",
		"foreign key",
		"constraint",
		"deadlock",
		"lock wait timeout",
		"bad connection",
	}
	for _, marker := range databaseMarkers {
		if strings.Contains(lowerMessage, marker) {
			return true
		}
	}
	return false
}

func convertI18nArgs(detail any) []any {
	if detail == nil {
		return nil
	}
	switch v := detail.(type) {
	case []any:
		return v
	case []string:
		args := make([]any, len(v))
		for i := range v {
			args[i] = v[i]
		}
		return args
	}
	rv := reflect.ValueOf(detail)
	if !rv.IsValid() {
		return nil
	}
	if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
		args := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			args[i] = rv.Index(i).Interface()
		}
		return args
	}
	return []any{detail}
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
