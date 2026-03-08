package router

import (
	"context"
	"iTi-FrameGo/internal/controller/api"

	"github.com/gogf/gf/v2/net/ghttp"
)

func Common(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group("/", func(group *ghttp.RouterGroup) {
		group.Bind(
			api.NewCommon(),
		)
	})
}
