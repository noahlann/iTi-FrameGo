# iTi-FrameGo

> 基于 GoFrame V2 的快速开发框架

## 技术栈

|组件|技术选型|说明|
|---|---|---|
|Web框架|GoFrame v2|企业级 Go 框架|
|权限控制|内建 Authorizer|RBAC + 角色继承 + role-menu + resource/action + ABAC/CEL|
|Token管理|Sa-Token-Go|多端登录、Token管理|
|数据库|MySQL|主数据存储|
|缓存|Redis|Token存储、缓存|

## 当前后端收口状态

- 权限体系以 `internal/library/authorizer` 为唯一运行时真核，路由权限点由权限收集器自动同步到资源表。
- 认证安全链路已统一到公共验证接口、Passkey 登录、MFA challenge、个人设置与高敏操作票据模型。
- NOS 上传链路以预检秒传、分片续传、直传/中转决策和哈希校验为单一实现模型。
- 数据库结构变更以 `hack/sql/*.sql` 为真源，`internal/dao`、`internal/model/do`、`internal/model/entity` 通过 `gf gen dao -a` 重新生成。

## 目录结构

```shell
iTi-FrameGo/
├── api/                    # API 定义层（请求/响应结构体）
│   ├── api/               # 前台 API
│   └── system/            # 后台管理 API
├── internal/
│   ├── cmd/               # 命令入口（HTTP服务启动）
│   ├── consts/            # 常量定义
│   ├── controller/        # 控制器层
│   ├── dao/               # 数据访问层
│   ├── global/            # 全局变量和路由管理
│   ├── library/           # 核心库
│   │   ├── authorizer/    # 统一权限授权器
│   │   ├── permission/    # 权限收集器
│   │   └── token/         # Token 管理（Sa-Token）
│   ├── logic/             # 业务逻辑层
│   │   ├── middleware/    # 中间件
│   │   └── system/        # 系统业务逻辑
│   ├── model/             # 数据模型
│   ├── router/            # 路由注册
│   └── service/           # 服务接口层
└── manifest/config/       # 配置文件
```

## 开发提示

- 执行数据库迁移后，请使用 `gf gen dao -a` 重新生成 DAO/DO/Entity，避免保留已经脱离数据库真源的旧生成文件。
- `docs/ai/` 下的设计稿仅作为历史归档，运行时事实以当前代码、迁移脚本和配置 schema 为准。
