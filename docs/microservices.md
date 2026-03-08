# 微服务与服务治理

GoFrame 在 v2 版本引入 `gsvc` 等组件，支持构建云原生微服务系统，涵盖服务注册、发现、负载均衡、链路追踪等能力。

## 服务注册与发现

- `gsvc` 提供统一接口，默认适配内存、Etcd、Consul、Nacos 等注册中心。
- 服务发布：在应用启动时使用 `gsvc.Register` 注册实例，包含 `Name`、`Version`、`Metadata`。
- 服务发现：客户端使用 `gsvc.Get`、`gsvc.Search` 获取可用实例，支持标签过滤。
- 健康检查：结合定时心跳或注册中心内置检测机制。

## RPC / gRPC 支持

- `gf` 集成 `gRPC`，通过 `gf gen pb` 自动生成 Proto、Server、Client。
- 支持 `ggrpc.Server`、`ggrpc.Client` 封装认证、超时、重试。
- 支持 HTTP 与 gRPC 共存，复用配置与中间件思路。
- 提供 `pbentity` 生成器将 Proto 映射为实体模型。

## 服务治理

- **负载均衡**：轮询、权重、哈希；可自定义策略。
- **熔断限流**：结合 `gflow` 或第三方库（如 Sentinel）在中间件层实现。
- **链路追踪**：默认支持 OpenTracing/OpenTelemetry，接入 Zipkin、Jaeger。
- **日志追踪**：统一 `ctx` 注入 TraceID，结合 `glog` 输出。
- **配置中心**：与配置管理章节协同，实现动态参数调整。

## 消息与事件

- 支持 Kafka、RabbitMQ、NSQ 等消息队列，封装在 `gqueue`、`gkafka`。
- 事件总线 `gevent` 实现系统内事件发布/订阅。
- 定时任务：`gtimer` 支持分布式调度，可用于心跳、消息重试。

## 服务安全

- 身份认证：基于 JWT、OAuth2，结合中间件注入上下文。
- 服务间通信安全：TLS/Mutual TLS，或结合 API Gateway。
- 配置与密钥管理：使用外部密钥服务或安全存储。

## 部署架构建议

- 结合容器化：使用 `gf docker` + Kustomize (`manifest/deploy`) 管理 Kubernetes 部署。
- 统一可观测性：日志（ELK）、指标（Prometheus）、追踪（Jaeger）。
- 灰度发布：配合注册中心元数据、负载均衡策略控制流量。
- 健康探活：实现 `/healthz`、`/readyz`，配合 Kubernetes 探针。

## 开发流程

1. 设计 Proto 与 API 契约，使用 `gf gen pb` 生成代码。
2. 在 `internal/service` 定义接口，`internal/logic` 实现业务。
3. 编写注册发现逻辑，确保服务启动与下线流程可控。
4. 集成链路追踪、日志、指标，保障可观测性。
5. 编写集成测试/契约测试，保障服务之间的兼容性。

更多微服务实践可参考官方案例教程及社区资料：<https://goframe.org/preface>.*** End Patch

