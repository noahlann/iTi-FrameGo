# 核心组件与扩展

GoFrame 提供丰富的基础组件，覆盖常见开发需求。本篇对关键组件做纵览与使用建议。

## 公共工具

- `glog`：结构化日志，支持分级、输出到文件/终端、异步写入、Hook。
- `gtrace`：基于 OpenTelemetry 的链路追踪。
- `gerror`：错误包装，支持堆栈、分类、国际化消息。
- `gctx`：上下文辅助，方便传递自定义键值。
- `gconv`：类型转换，支持自定义转换器。
- `gutil`：集合、字符串、时间等常用工具。

## 并发与协程

- `gmap`、`gvar`、`garray`：线程安全容器。
- `gpool`：协程池，控制并发数量。
- `gtimer`：定时任务管理，支持分布式。
- `gqueue`：阻塞队列，适合生产者/消费者模型。

## 校验与国际化

- `gvalid`：结构体验证，支持标签、规则组合、自定义验证器。
- `gi18n`：国际化组件，基于资源文件/数据库，支持动态语言切换。

## 缓存与存储

- `gcache`：多策略缓存，支持 LRU、LFU、本地/分布式。
- `gredis`：Redis 客户端，支持链式操作、连接池。
- `gfile`、`gres`：文件系统与内嵌资源访问。

## 事件与任务

- `gevent`：事件发布/订阅，支持异步。
- `gtimer`：轻量定时器组件，适合进程内简单周期任务。

> 本项目的持久化任务调度统一使用自研 `internal/library/scheduler`，而不是裸 `gcron`。
> 原因是 scheduler 支持任务持久化、执行日志、手动触发、重试、依赖与内置任务同步，更适合生产环境治理。

## 网络通信

- `gclient`：HTTP 客户端，内置重试、超时、链路追踪。
- `gudp`、`gtcp`：UDP/TCP 网络封装。
- `ghttp`：HTTP 服务基础，详见 Web 章节。

## 调试与测试

- `gtest`：测试框架，兼容 `testing`，提供断言与 HTTP 模拟。
- `gdebug`：调试工具，支持内存、性能分析。

## 扩展生态

- 社区组件：如 `gcfg-remote`、`gflow`、`gtrace-jaeger`.
- 第三方集成：Prometheus、Grafana、Jaeger、Zipkin。
- 官方案例：多模块微服务、电商平台、后台系统模板。

在项目中应结合需求按需引入组件，避免无意义依赖，保持模块化。更多组件详见官方组件列表：<https://goframe.org/preface>.*** End Patch

