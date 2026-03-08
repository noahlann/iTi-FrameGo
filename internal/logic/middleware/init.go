package middleware

import (
	"iTi-FrameGo/internal/library/contexts"
	"iTi-FrameGo/internal/library/response"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/cfg"
	http2 "iTi-FrameGo/utility/http"
	"net/http"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/i18n/gi18n"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/os/gctx"
	"go.opentelemetry.io/otel/attribute"
)

const (
	CodeDemoLimit = 40302
	I18nDemoLimit = "demo.limit"
)

type sMiddleware struct {
	LoginUrl         string
	DemoWhiteList    g.Map
	NotRecordRequest g.Map
}

func init() {
	service.RegisterMiddleware(NewMiddleware())
}

func NewMiddleware() *sMiddleware {
	return &sMiddleware{
		LoginUrl: "/system/auth/*",
	}
}

// Ctx 初始化请求上下文
func (s *sMiddleware) Ctx(r *ghttp.Request) {
	r.SetCtx(gi18n.WithLanguage(r.Context(), http2.GetLocale(r.Context())))

	if g.Cfg().MustGet(r.Context(), "jaeger.switch").Bool() {
		ctx, span := gtrace.NewSpan(r.Context(), "middleware.ctx")
		span.SetAttributes(attribute.KeyValue{
			Key:   "traceId",
			Value: attribute.StringValue(gctx.CtxId(ctx)),
		})
		span.End()
		r.SetCtx(ctx)
	}

	data := make(g.Map)
	if _, ok := s.NotRecordRequest[r.URL.Path]; ok {
		data["request.body"] = gjson.New(nil)
	} else {
		data["request.body"] = gjson.New(r.GetBodyString())
	}

	contexts.Init(r, &model.Context{Data: data})

	if len(r.Cookie.GetSessionId()) == 0 {
		r.Cookie.SetSessionId(gctx.CtxId(r.Context()))
	}

	r.SetCtx(r.GetNeverDoneCtx())
	r.Middleware.Next()
}

// Token 全局Token中间件
func (s *sMiddleware) Token(r *ghttp.Request) {
	token.TokenMiddleware(r)
}

// Auth 全局Auth中间件
func (s *sMiddleware) Auth(r *ghttp.Request) {
	token.AuthMiddleware(r)
}

// CORS 跨域处理
func (s *sMiddleware) CORS(r *ghttp.Request) {
	r.Response.CORSDefault()
	r.Middleware.Next()
}

// DemoLimit 演示系统操作限制
func (s *sMiddleware) DemoLimit(r *ghttp.Request) {
	if !cfg.IsDemo(r.Context()) {
		r.Middleware.Next()
		return
	}

	if r.Method == http.MethodPost {
		if _, ok := s.DemoWhiteList[r.URL.Path]; ok {
			r.Middleware.Next()
			return
		}
		response.ExitWithCode(r, CodeDemoLimit, I18nDemoLimit)
		return
	}

	r.Middleware.Next()
}
