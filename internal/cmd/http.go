package cmd

import (
	"context"
	"iTi-FrameGo/internal/library/casbin"
	"iTi-FrameGo/internal/library/permission"
	"iTi-FrameGo/internal/library/routemeta"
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
<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <style>body{margin:0;padding:0}</style>
</head>
<body>
  <redoc spec-url="{SwaggerUIDocUrl}"></redoc>
  <script src="https://cdn.redoc.ly/redoc/latest/bundles/redoc.standalone.js"></script>
</body>
</html>
`

const scalarTemplate = `
<!doctype html>
<html>
  <head>
    <title>API Reference</title>
    <meta charset="utf-8" />
    <meta
      name="viewport"
      content="width=device-width, initial-scale=1" />
  </head>
  <body>
    <div id="app"></div>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
    <script>
      Scalar.createApiReference('#app', {
        url: '{SwaggerUIDocUrl}',
        agent: {
          disabled: true
        },
        theme: 'moon'
      })
    </script>
  </body>
</html>
`

const stoplightTemplate = `
<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <script src="https://unpkg.com/@stoplight/elements/web-components.min.js"></script>
  <link rel="stylesheet" href="https://unpkg.com/@stoplight/elements/styles.min.css">
</head>
<body>
  <elements-api apiDescriptionUrl="{SwaggerUIDocUrl}" router="hash" layout="sidebar" />
</body>
</html>
`

var (
	Http = &gcmd.Command{
		Name:  "http",
		Usage: "http",
		Brief: "HTTP服务，也可以称为主服务，包含http、websocket、tcpserver多个可对外服务",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server()

			s.BindHookHandler("/*any", ghttp.HookBeforeServe, service.Hook().BeforeServe)
			s.BindHookHandler("/*any", ghttp.HookAfterOutput, service.Hook().AfterOutput)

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
				router.Common(ctx, group)
				router.Api(ctx, group)
				router.System(ctx, group)
			})

			s.SetSwaggerUITemplate(scalarTemplate)

			service.SysBlackList().Load(ctx)

			if err = s.Start(); err != nil {
				return err
			}

			// normalizeOpenAPISpec(s.GetOpenApi())

			if err = routemeta.Build(s); err != nil {
				g.Log().Error(ctx, "构建路由元数据缓存失败:", err)
				return err
			}

			if err = permission.GetCollector().CollectAndSave(ctx); err != nil {
				g.Log().Error(ctx, "收集权限码失败:", err)
			}

			casbin.InitEnforcer(ctx)

			serverWg.Add(1)
			signalListen(ctx, signalHandlerForOverall)

			<-serverCloseSignal
			_ = s.Shutdown()
			g.Log().Debug(ctx, "http successfully closed ..")
			serverWg.Done()

			return
		},
	}
)
