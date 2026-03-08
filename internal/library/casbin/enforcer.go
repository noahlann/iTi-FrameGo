package casbin

import (
	"context"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gres"
)

var Enforcer *casbin.Enforcer

// InitEnforcer 初始化 Casbin Enforcer (RBAC3 with Pattern and Conditions)
func InitEnforcer(ctx context.Context) {
	var (
		link   = getDbLink(ctx)
		a, err = NewAdapter(link.String())
	)

	if err != nil {
		g.Log().Panicf(ctx, "casbin.NewAdapter err: %v", err)
		return
	}

	path := "manifest/config/casbin-rbac3.conf"

	modelContent := gfile.GetContents(path)
	if len(modelContent) == 0 {
		if !gres.IsEmpty() && gres.Contains(path) {
			modelContent = string(gres.GetContent(path))
		}
	}

	if len(modelContent) == 0 {
		g.Log().Panicf(ctx, "casbin model file does not exist: %v", path)
	}

	m, err := model.NewModelFromString(modelContent)
	if err != nil {
		g.Log().Panicf(ctx, "casbin NewModelFromString err: %v", err)
	}

	Enforcer, err = casbin.NewEnforcer(m, a)
	if err != nil {
		g.Log().Panicf(ctx, "casbin NewEnforcer err: %v", err)
	}

	// 注册自定义函数
	RegisterCustomFunctions(Enforcer)

	// 从业务表同步策略到 Casbin（首次同步）
	if err = SyncRoleResourcesToCasbin(ctx); err != nil {
		g.Log().Warning(ctx, "首次同步角色权限到 Casbin 失败:", err)
		// 不中断启动，只记录警告
	}
}

// getDbLink 获取数据库链接
func getDbLink(ctx context.Context) *gvar.Var {
	link := g.Cfg().MustGet(ctx, "database.default")
	// 读写分离
	if !link.IsSlice() {
		return g.Cfg().MustGet(ctx, "database.default.link")
	}

	for _, v := range link.Array() {
		// 只获取主库
		val := v.(map[string]any)
		if val["role"] == "master" {
			return gvar.New(val["link"])
		}
	}
	return gvar.New("database.default.0.link")
}
