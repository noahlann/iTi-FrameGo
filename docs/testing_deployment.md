# 测试、打包与部署

GoFrame 在工程化方面提供一整套工具，帮助项目构建可靠的交付流水线。

## 测试策略

- **单元测试**：使用 `gtest`/`testing`，为 Service、Logic、DAO 编写测试。
- **集成测试**：使用 `gtest.Client()` 模拟 HTTP 请求；gRPC 可使用官方客户端。
- **契约测试**：结合 `api/` 契约文件，验证跨服务兼容性。
- **Mock 支持**：通过接口注入、`gtrace` Mock、`gredis`/`gdb` 内存模式。
- **测试配置**：使用 `config.test.yaml` 或 `.env.test`。

## 构建与打包

- `gf build`：跨平台构建，常用参数：
  - `-a amd64 -s linux`：指定目标架构与系统。
  - `--ldflags`：注入版本、Git 提交信息。
  - `--pack`：结合资源打包。
- `gf pack`：资源嵌入二进制，减少部署文件。
- `gf docker`：以 Dockerfile 模板快速构建镜像，配合 `manifest/docker`。

## 配置与环境

- 使用 `manifest/config` 管理环境配置，CI/CD 通过变量注入机密。
- `hack` 目录维护 CLI 配置、构建脚本，确保可重复执行。
- `Makefile`/`taskfile` 定义统一命令：`make run`, `make build`.

## 部署流程

- 单机部署：直接运行可执行文件，结合 Supervisor/systemd。
- 容器化：使用 `manifest/deploy/kustomize` 管理 Kubernetes 配置，多环境通过 Overlays 切换。
- 监控告警：接入 Prometheus、Grafana，使用 `glog` 输出结构化日志。
- 日志管理：配置日志分割、归档，确保审计能力。
- 灰度升级：配合注册中心、负载均衡控制流量，保障平滑迁移。

## 运维与调试

- `gf run --watch`：开发调试。
- `gdebug`、`pprof`：定位内存、CPU、阻塞问题。
- 健康检查：实现 `/healthz`、`/readyz` 接口，与 K8s 探针对接。
- 配置热更新：结合配置中心和事件回调。

## CI/CD 建议

- 步骤：`lint → test → gf gen → gf build → 安全扫描 → 发布`.
- 对生成代码进行缓存或差异化处理，避免无效提交。
- 将 CLI 版本锁定在 `go.mod`，确保构建一致性。

更多 DevOps 细节参考官方部署章节：<https://goframe.org/preface>.*** End Patch

