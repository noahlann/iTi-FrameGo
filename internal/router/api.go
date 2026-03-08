package router

import (
	"context"
	"iTi-FrameGo/internal/controller/api"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/net/ghttp"
)

func Api(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("/", func(group *ghttp.RouterGroup) {
		group.Bind(
			api.NewAuth(),
		)
		group.Middleware(
			service.Middleware().Auth,
			service.Middleware().PermissionFilter,
		)
		group.Bind(api.NewUser())
	})
}
