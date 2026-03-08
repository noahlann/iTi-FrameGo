package token

import (
	"iTi-FrameGo/internal/library/response"
	"net/http"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

const TokenNameHeader = "X-Token-Name"

// TokenMiddleware 全局 Token 中间件
func TokenMiddleware(r *ghttp.Request) {
	userType := detectUserType(r)
	if p := GetPlugin(userType); p != nil {
		p.GetSaContext(r.Context())
	}
	r.Middleware.Next()
}

// AuthMiddleware 全局登录验证中间件
func AuthMiddleware(r *ghttp.Request) {
	ctx := r.Context()
	userType := detectUserType(r)

	p := GetPlugin(userType)
	if p == nil {
		exitUnauthorized(r, ErrPluginNotFound)
		return
	}

	saCtx := p.GetSaContext(ctx)
	if saCtx == nil {
		exitUnauthorized(r, ErrContextNotInit)
		return
	}

	if err := saCtx.CheckLogin(); err != nil {
		exitUnauthorized(r, WrapSaError(err))
		return
	}

	r.Middleware.Next()
}

// TokenMiddleware 为指定 userType 创建 Token 中间件
func (p *Plugin) TokenMiddleware() ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		p.GetSaContext(r.Context())
		r.Middleware.Next()
	}
}

// AuthMiddleware 为指定 userType 创建登录验证中间件
func (p *Plugin) AuthMiddleware() ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		saCtx := p.GetSaContext(r.Context())
		if saCtx == nil {
			exitUnauthorized(r, ErrContextNotInit)
			return
		}

		if err := saCtx.CheckLogin(); err != nil {
			exitUnauthorized(r, WrapSaError(err))
			return
		}

		r.Middleware.Next()
	}
}

func detectUserType(r *ghttp.Request) string {
	tokenName := r.Header.Get(TokenNameHeader)
	if tokenName == "" {
		tokenName = r.Get(TokenNameHeader).String()
	}

	if tokenName == "" {
		return defaultUserType
	}

	for userType := range plugins {
		cfg := GetConfig(userType)
		if cfg != nil && cfg.TokenName == tokenName {
			return userType
		}
	}

	return defaultUserType
}

func exitUnauthorized(r *ghttp.Request, err error) {
	gerr, ok := err.(*gerror.Error)
	if !ok {
		gerr = gerror.Wrap(err, "").(*gerror.Error)
	}
	response.ExitWithStatus(r, http.StatusUnauthorized, gerr)
}
