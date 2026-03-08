package token

import (
	"net/http"

	"github.com/click33/sa-token-go/core/adapter"
	"github.com/gogf/gf/v2/net/ghttp"
)

// GFAdapter Sa-Token GoFrame 请求适配器
type GFAdapter struct {
	r       *ghttp.Request
	aborted bool
}

// NewGFAdapter 创建 GoFrame 请求适配器
func NewGFAdapter(r *ghttp.Request) adapter.RequestContext {
	return &GFAdapter{r: r}
}

// ============ 基础方法 ============

// Get implements adapter.RequestContext.
func (a *GFAdapter) Get(key string) (interface{}, bool) {
	v := a.r.Get(key)
	return v, !v.IsNil()
}

// GetString implements adapter.RequestContext.
func (a *GFAdapter) GetString(key string) string {
	return a.r.Get(key).String()
}

// MustGet implements adapter.RequestContext.
func (a *GFAdapter) MustGet(key string) any {
	v := a.r.Get(key)
	if v.IsNil() {
		panic("key not found: " + key)
	}
	return v
}

// Set implements adapter.RequestContext.
func (a *GFAdapter) Set(key string, value interface{}) {
	a.r.SetCtxVar(key, value)
}

// ============ 请求信息 ============

// GetClientIP implements adapter.RequestContext.
func (a *GFAdapter) GetClientIP() string {
	return a.r.GetClientIp()
}

// GetMethod implements adapter.RequestContext.
func (a *GFAdapter) GetMethod() string {
	return a.r.Method
}

// GetPath implements adapter.RequestContext.
func (a *GFAdapter) GetPath() string {
	return a.r.Request.URL.Path
}

// GetURL implements adapter.RequestContext.
func (a *GFAdapter) GetURL() string {
	return a.r.Request.URL.String()
}

// GetUserAgent implements adapter.RequestContext.
func (a *GFAdapter) GetUserAgent() string {
	return a.r.Header.Get("User-Agent")
}

// ============ Header ============

// GetHeader implements adapter.RequestContext.
func (a *GFAdapter) GetHeader(key string) string {
	return a.r.Header.Get(key)
}

// GetHeaders implements adapter.RequestContext.
func (a *GFAdapter) GetHeaders() map[string][]string {
	return a.r.Header
}

// SetHeader implements adapter.RequestContext.
func (a *GFAdapter) SetHeader(key string, value string) {
	a.r.Header.Set(key, value)
}

// ============ Query ============

// GetQuery implements adapter.RequestContext.
func (a *GFAdapter) GetQuery(key string) string {
	return a.r.Request.URL.Query().Get(key)
}

// GetQueryAll implements adapter.RequestContext.
func (a *GFAdapter) GetQueryAll() map[string][]string {
	return a.r.Request.URL.Query()
}

// ============ Form & Body ============

// GetPostForm implements adapter.RequestContext.
func (a *GFAdapter) GetPostForm(key string) string {
	return a.r.GetForm(key).String()
}

// GetBody implements adapter.RequestContext.
func (a *GFAdapter) GetBody() ([]byte, error) {
	return a.r.GetBody(), nil
}

// ============ Cookie ============

// GetCookie implements adapter.RequestContext.
func (a *GFAdapter) GetCookie(key string) string {
	return a.r.Cookie.Get(key).String()
}

// SetCookie implements adapter.RequestContext.
func (a *GFAdapter) SetCookie(name string, value string, maxAge int, path string, domain string, secure bool, httpOnly bool) {
	a.r.Cookie.SetHttpCookie(&http.Cookie{
		Name:     name,
		Value:    value,
		MaxAge:   maxAge,
		Path:     path,
		Domain:   domain,
		Secure:   secure,
		HttpOnly: httpOnly,
	})
}

// SetCookieWithOptions implements adapter.RequestContext.
func (a *GFAdapter) SetCookieWithOptions(options *adapter.CookieOptions) {
	cookie := &http.Cookie{
		Name:     options.Name,
		Value:    options.Value,
		MaxAge:   options.MaxAge,
		Path:     options.Path,
		Domain:   options.Domain,
		Secure:   options.Secure,
		HttpOnly: options.HttpOnly,
	}

	switch options.SameSite {
	case "Strict":
		cookie.SameSite = http.SameSiteStrictMode
	case "Lax":
		cookie.SameSite = http.SameSiteLaxMode
	case "None":
		cookie.SameSite = http.SameSiteNoneMode
	default:
		cookie.SameSite = http.SameSiteDefaultMode
	}

	a.r.Cookie.SetHttpCookie(cookie)
}

// ============ 流程控制 ============

// Abort implements adapter.RequestContext.
func (a *GFAdapter) Abort() {
	a.aborted = true
}

// IsAborted implements adapter.RequestContext.
func (a *GFAdapter) IsAborted() bool {
	return a.aborted
}

