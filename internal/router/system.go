package router

import (
	"context"
	"iTi-FrameGo/internal/controller/system"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/net/ghttp"
)

func System(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("/system", func(group *ghttp.RouterGroup) {
		group.Middleware(
			service.Middleware().Auth,
			service.Middleware().PermissionFilter,
		)
		group.Bind(
			// 用户管理
			system.NewUser(),
			// 角色管理
			system.NewRole(),
			// 部门管理
			system.NewDept(),
			// 菜单管理
			system.NewMenu(),
			// 岗位管理
			system.NewPost(),
			// 字典管理
			system.NewDict(),
			// 资源管理
			system.NewResource(),
			// 黑名单管理
			system.NewBlacklist(),
			// 地区管理
			system.NewArea(),
			// 审计日志
			system.NewAudit(),
			// 配置管理
			system.NewConfig(),
			// 事件管理
			system.NewEvent(),
			// 文件管理
			system.NewFile(),
		)

		// 日志管理
		group.Group("/log", func(group *ghttp.RouterGroup) {
			group.Middleware(
				service.Middleware().Auth,
				service.Middleware().PermissionFilter,
			)
			group.Bind(
				system.NewLog(),
			)
		})
	})

}
