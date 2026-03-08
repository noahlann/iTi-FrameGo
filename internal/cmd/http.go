package cmd

import (
	"context"
	"iTi-FrameGo/internal/library/casbin"
	"iTi-FrameGo/internal/library/permission"
	"iTi-FrameGo/internal/router"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
)

const template = `
<!doctype html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <title>iTiFrame-Go</title>
  </head>
  <body>
    <div id="openapi-ui-container" spec-url="{SwaggerUIDocUrl}" theme="light"></div>
    <script src="https://cdn.jsdelivr.net/npm/openapi-ui-dist@latest/lib/openapi-ui.umd.js"></script>
  </body>
</html>
`

const swaggerTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <meta name="description" content="SwaggerUI"/>
    <title>SwaggerUI</title>
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui@5.30.3/dist/swagger-ui.min.css" />
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://cdn.jsdelivr.net/npm/swagger-ui@5.30.3/dist/swagger-ui-bundle.js" crossorigin></script>
<script>
    window.onload = () => {
        window.ui = SwaggerUIBundle({
            url:    '{SwaggerUIDocUrl}',
            dom_id: '#swagger-ui',
        });
    };
</script>
</body>
</html>
`

const redocTemplate = `
<!DOCTYPE html>
<html>
  <head>
    <title>My Redoc</title>
    <meta charset="utf-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1">

    <style>
      body {
        margin: 0;
        padding: 0;
      }
    </style>
  </head>
  <body>
    <redoc spec-url="{SwaggerUIDocUrl}"></redoc>
    <script src="https://cdn.jsdelivr.net/npm/redoc@2.5.2/bundles/redoc.standalone.js"> </script>
  </body>
</html>
`

var (
	Http = &gcmd.Command{
		Name:  "http",
		Usage: "http",
		Brief: "HTTP服务，也可以称为主服务，包含http、websocket、tcpserver多个可对外服务",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			// 初始化http服务
			s := g.Server()

			// 初始化请求前回调
			s.BindHookHandler("/*any", ghttp.HookBeforeServe, service.Hook().BeforeServe)

			// 请求响应结束后回调
			s.BindHookHandler("/*any", ghttp.HookAfterOutput, service.Hook().AfterOutput)

			// 注册全局中间件（ResponseHandler 需在 Ctx 之后，以使用 i18n）
			globalHandlers := make([]ghttp.HandlerFunc, 0)
			globalHandlers = append(globalHandlers, service.Middleware().Ctx)
			globalHandlers = append(globalHandlers, service.Middleware().ResponseHandler)
			globalHandlers = append(globalHandlers, service.Middleware().Token)
			globalHandlers = append(globalHandlers, service.Middleware().CORS)
			globalHandlers = append(globalHandlers, service.Middleware().Blacklist)
			globalHandlers = append(globalHandlers, service.Middleware().DemoLimit)
			globalHandlers = append(globalHandlers, service.Middleware().PreFilter)
			s.BindMiddleware("/*any", globalHandlers...)

			s.Group("/", func(group *ghttp.RouterGroup) {
				// 通用路由
				router.Common(ctx, group)
				// API路由
				router.Api(ctx, group)
				// 后台路由
				router.System(ctx, group)

				// 注册websocket路由
				// router.WebSocket(ctx, group)
			})

			// 设置 Swagger UI 模板
			s.SetSwaggerUITemplate(template)

			// // 启动服务监控
			// service.AdminMonitor().StartMonitor(ctx)

			// 加载ip访问黑名单
			service.SysBlackList().Load(ctx)

			// 启动服务（非阻塞），此时路由已完全注册
			if err = s.Start(); err != nil {
				return err
			}

			// 收集并保存权限码（在路由注册完成后，传入已注册路由的 Server 实例）
			if err = permission.GetCollector().CollectAndSave(ctx, s); err != nil {
				g.Log().Error(ctx, "收集权限码失败:", err)
				// 不中断启动，只记录错误
			}

			// 初始化casbin权限
			casbin.InitEnforcer(ctx)

			serverWg.Add(1)

			// 信号监听
			signalListen(ctx, signalHandlerForOverall)

			<-serverCloseSignal
			// websocket.Stop() // 关闭websocket
			_ = s.Shutdown() // 关闭http服务，主服务建议放在最后一个关闭
			g.Log().Debug(ctx, "http successfully closed ..")
			serverWg.Done()

			return
		},
	}
)
