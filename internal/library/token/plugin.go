package token

import (
	"context"

	"github.com/click33/sa-token-go/core"
	"github.com/click33/sa-token-go/stputil"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Plugin Sa-Token 插件
// 持有 Manager 与 StpLogic，负责创建和管理 SaTokenContext
// 业务层优先通过 Logic() 访问认证能力；Manager 作为底层兼容接口保留。
type Plugin struct {
	manager  *core.Manager
	logic    *stputil.StpLogic
	userType string
}

// plugins 全局插件注册表
var plugins = make(map[string]*Plugin)

// NewPlugin 创建插件
func NewPlugin(manager *core.Manager, userType string) *Plugin {
	return &Plugin{
		manager:  manager,
		logic:    stputil.NewStpLogic(manager),
		userType: userType,
	}
}

// RegisterPlugin 注册插件
func RegisterPlugin(p *Plugin) {
	if p == nil {
		return
	}
	plugins[p.userType] = p
}

// GetPlugin 获取插件
func GetPlugin(userType string) *Plugin {
	if userType == "" {
		userType = defaultUserType
	}
	return plugins[userType]
}

// GetAllPlugins 获取所有插件
func GetAllPlugins() map[string]*Plugin {
	return plugins
}

// GetPluginByTokenName 根据 TokenName 获取插件
func GetPluginByTokenName(tokenName string) *Plugin {
	if tokenName == "" {
		return plugins[defaultUserType]
	}
	for userType, plugin := range plugins {
		cfg := GetConfig(userType)
		if cfg != nil && cfg.TokenName == tokenName {
			return plugin
		}
	}
	return plugins[defaultUserType]
}

// ============ Plugin 方法 ============

// UserType 获取用户类型
func (p *Plugin) UserType() string {
	return p.userType
}

// Logic 获取 StpLogic 业务门面
func (p *Plugin) Logic() *stputil.StpLogic {
	return p.logic
}

// GetManager 获取底层 Manager
func (p *Plugin) GetManager() *core.Manager {
	return p.manager
}

// ctxKey 获取存储 SaTokenContext 的 key
func (p *Plugin) ctxKey() string {
	return "saCtx-" + p.userType
}

// GetSaContext 获取或创建 SaTokenContext
// SaTokenContext 存储在 Go context 中，每个请求只创建一次
func (p *Plugin) GetSaContext(ctx context.Context) *core.SaTokenContext {
	key := p.ctxKey()

	if v := ctx.Value(key); v != nil {
		if saCtx, ok := v.(*core.SaTokenContext); ok {
			return saCtx
		}
	}

	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return nil
	}
	saCtx := core.NewContext(NewGFAdapter(r), p.manager)
	r.SetCtxVar(key, saCtx)
	return saCtx
}

// NewSaContext 创建新的 SaTokenContext（不缓存）
func (p *Plugin) NewSaContext(r *ghttp.Request) *core.SaTokenContext {
	if r == nil {
		return nil
	}
	return core.NewContext(NewGFAdapter(r), p.manager)
}
