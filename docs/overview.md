# GoFrame 框架概览

GoFrame 是一个模块化、企业级的 Go 语言开发框架，提供一整套从快速脚手架、配置管理、服务治理、到部署运维的解决方案。本知识库旨在为 `iTi-FrameGo` 项目提供全面的框架背景与能力参考。

## 设计理念

- **模块化组件**：核心组件均保持低耦合，开发者可按需选择使用。
- **约定优于配置**：统一的目录规范和代码生成工具降低重复劳动。
- **跨端一致性**：内置 CLI 与配置体系保证开发、测试、生产环境行为一致。
- **全栈支撑**：支持 HTTP、gRPC、微服务、任务调度、消息队列等多种场景。

## 核心能力

- CLI 工具 `gf`：项目脚手架、代码生成、自动编译、跨平台构建、镜像编译等。
- 配置中心：多源合并、环境变量注入、动态热更新。
- 服务治理：中间件、鉴权、限流、熔断、链路追踪、Metrics。
- 数据访问：ORM（`gdb`）、DAO/Entity 代码生成、多库事务、读写分离。
- Web 服务：路由树、Controller 层、RESTful、模板渲染。
- 微服务生态：`gsvc` 服务治理、注册发现、RPC、事件驱动。
- 工程支持：内置打包、资源嵌入、测试工具、DevOps 集成。

## 项目结构约定

`gf init` 脚手架的默认目录约定为：

- `api/`：OpenAPI/接口契约。
- `internal/controller/`：业务暴露层，处理请求与响应。
- `internal/service/`：接口定义，面向业务能力抽象。
- `internal/logic/`：具体业务逻辑实现，调用 DAO 与外部服务。
- `internal/dao/` 与 `internal/model`：数据库访问层。
- `manifest/`：配置、部署、脚本等运维资料。
- `resource/`：静态资源与模板。

项目外部只导出 `cmd` 与 `internal` 之外的包，以确保封装性。

## 运行流程

1. `main.go` 初始化应用（配置、日志、路由、中间件）。
2. 注册命令行入口（`internal/cmd`）启动 HTTP/GRPC 等服务。
3. Controller 接受请求，通过 Service 接口调用 Logic 层。
4. Logic 操作 DAO/第三方服务，返回响应模型。
5. 中间件、链路追踪、日志在全链路中工作。

## 学习路径建议

1. 熟悉 CLI：快速管理项目生命周期。
2. 理解配置体系：掌握多环境、多租户配置策略。
3. 掌握 Controller-Service-Logic 分层模式。
4. 了解 gdb ORM 与代码生成流程。
5. 深入微服务与治理组件，构建分布式能力。

> 更多细节请结合本知识库其他文档及官方手册 <https://goframe.org/preface>、CLI 文档 <https://goframe.org/docs/cli> 学习。*** End Patch

