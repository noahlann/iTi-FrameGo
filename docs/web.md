# Web 服务开发

GoFrame 的 Web 能力围绕 HTTP Server、路由、中间件、模板渲染等展开，适用于 RESTful、WebSocket、静态资源服务等场景。

## HTTP Server

- 默认启动 `g.Server()`，支持多实例、端口及协议配置。
- 常用配置：
  - `Address` / `Port`：监听地址。
  - `HTTPS`：证书、密钥。
  - `OpenapiPath`：自动生成 OpenAPI/Swagger 文档。
  - `PProfEnabled`：性能分析。
- 启动方式：`g.Server().Run()` 或 `s.Start()` + `g.Wait()`。

## 路由系统

- 支持 `s.BindHandler`、`s.BindObject`, `s.Group` 创建路由组。
- Controller 推荐方式：使用 `g.Meta` 定义路由/方法绑定。
- 多版本 API：通过路由分组与命名空间 `api/hello/v1` 管理。
- 支持正则路由、优先级、动态参数、自动 RESTful。

## 中间件

- 注册：`s.Use(middleware1, middleware2)` 或 `group.Middleware`.
- 常见内置中间件：`ghttp.MiddlewareHandlerResponse`, `ghttp.MiddlewareCORS`, `ghttp.MiddlewareAuth`.
- 支持链式执行、错误捕捉、请求上下文增强。
- 可自定义 Recovery、日志、限流、熔断等中间件。

## 请求/响应处理

- 上下文：`r.GetCtx()` 获取 `context.Context`，在 Service/DAO 间传递。
- 参数绑定：`r.Get`, `r.GetQuery`, `r.Parse`，支持结构体自动校验与转换。
- 输出：`r.Response.WriteJson`, `r.Response.WriteHtml`, `r.Response.Redirect`.
- 错误处理：统一返回格式，建议封装响应结构。

## 静态资源与模板

- 静态资源目录：`resource/public`，可通过 `s.SetServerRoot`.
- 模板引擎：`gview`，支持模板继承、函数注册、缓存。
- 模板配置：`resource/template` 或自定义目录，支持多语言。

## WebSocket 与 SSE

- 使用 `r.WebSocket()` 建立双向通信。
- 支持中间件、心跳检测、广播、订阅模型。
- 可结合 `gconv`、`gjson` 处理消息格式。

## 文件上传/下载

- 上传：`r.GetUploadFile`, `r.SaveUploadFile`，支持多文件、自动目录。
- 下载：`r.Response.ServeFile`, `r.Response.Download`.

## 安全与治理

- CSRF：使用 `ghttp.MiddlewareCSRF` 或自定义 Token。
- CORS：`ghttp.MiddlewareCORS` 或配置 `Server.CORS*`.
- 鉴权：结合中间件与 `ghttp.Request` 会话/Token。
- Rate Limiting：可接入 `gflow`、自定义中间件，结合 Redis。

## 测试与调试

- `gtest` 提供 HTTP 请求模拟，可编写端到端测试。
- `gf run` 支持实时编译刷新，提升开发效率。
- PProf、OpenAPI、Access Log 辅助调试。

更多细节参见官方 Web 开发章节：<https://goframe.org/preface>.*** End Patch

