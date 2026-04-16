# CLAUDE.md

本文件为 Claude Code (claude.ai/code) 在此代码库中工作时提供指导。

## 项目概述

iTi-FrameGo 是基于 GoFrame V2 的企业级快速开发框架，实现了以内建 Authorizer 为核心的统一权限控制、基于 Sa-Token-Go 的多端登录管理，以及符合等保要求的全面审计日志系统。

**技术栈**: GoFrame v2, Authorizer, Sa-Token-Go, MySQL, Redis

## 常用命令

### 开发运行
```bash
# 运行应用（Scheduler + HTTP + Queue 服务）
go run main.go

# 运行指定服务
go run main.go http    # 仅 HTTP 服务
go run main.go queue   # 仅队列消费者
go run main.go scheduler # 仅任务调度器
```

### 代码生成
```bash
# 从数据库表生成 DAO/DO/Entity（会清理数据库中已不存在的旧生成文件）
make dao
# 或: gf gen dao -a

# 从 API 定义生成控制器
make ctrl
# 或: gf gen ctrl

# 从 logic 实现生成 service 接口
make service
# 或: gf gen service

# 生成枚举
make enums
# 或: gf gen enums
```

### 构建与部署
```bash
# 构建二进制文件（带监听模式）
make build
# 或: gf build -ew

# 构建 Docker 镜像
make image

# 构建并推送 Docker 镜像
make image.push

# 部署到 Kubernetes
make deploy
```

### 测试
```bash
# 运行测试
go test ./...

# 运行测试并显示覆盖率
go test -cover ./...

# 运行指定测试
go test -v ./internal/logic/user/...
```

## 架构说明

### 分层结构
```
请求 → Controller → Service (接口) → Logic (实现) → DAO → 数据库
```

- **api/**: API 定义，包含 OpenAPI 注解（请求/响应结构体）
- **internal/controller/**: 请求处理器，参数验证
- **internal/service/**: 服务接口（自动生成，禁止手动编辑）
- **internal/logic/**: 业务逻辑实现
- **internal/dao/**: 数据访问层（自动生成，禁止手动编辑）
- **internal/model/**: 数据模型
  - **do/**: 数据对象（自动生成，禁止手动编辑）
  - **entity/**: 数据库实体（自动生成，禁止手动编辑）
  - **model/**: 业务模型和 DTO（可编辑）
- **internal/router/**: 路由注册
- **internal/library/**: 核心库（token、authorizer、event、queue 等）
- **internal/global/**: 全局初始化和路由管理

### 核心库说明

**Token 管理** (`internal/library/token/`):
- 基于 Sa-Token-Go
- 支持多端登录、并发登录控制
- Redis 存储 token
- 中间件: `token.Auth()` 用于身份认证

**权限控制** (`internal/library/authorizer/`):
- 基于角色快照的统一授权器
- 支持角色继承、role-menu 导航过滤、resource/action 权限点和数据范围解析
- 中间件: `middleware.Permission()` 用于权限验证
- 权限收集器: 自动从路由注解收集 API 权限

**事件系统** (`internal/library/event/`):
- 基于 gqueue 的本地事件总线
- 支持同步/异步发布
- 超时控制、重试机制、优先级排序
- 事件日志记录到数据库

**审计系统** (`internal/library/iorm/iaudit/`):
- 符合等保三级要求的审计日志
- 自动敏感数据脱敏
- 异步队列批量写入
- 基于 r3labs/diff 的差异追踪
- 4 个审计级别: 信息(1)、警告(2)、严重(3)、安全(4)

**队列系统** (`internal/library/queue/`):
- 多种驱动: disk、redis、rocketmq、kafka
- 异步任务处理
- 通过配置文件 `queue.enabled` 启用

**存储系统** (`internal/library/storager/`):
- 统一的多存储后端接口
- 支持: 本地、阿里云 OSS、腾讯云 COS、MinIO、七牛云、UCloud

### 配置管理

双层配置系统:
1. **文件配置**（静态 YAML）: `config.FileGet[T]()`、`config.FileGetStruct[T]()`
2. **数据库配置**（动态 sys_config 表）: `config.Get[T]()`、`config.GetStruct[T]()`

快捷方法位于 `internal/library/config/shortcuts.go`:
- `config.GetSms(ctx)`、`config.GetAuth(ctx)`、`config.GetEventBus(ctx)` 等

配置结构体定义在 `internal/model/config.go`，使用 `d` 标签指定默认值。

## 开发工作流

### 添加新功能

1. **设计数据库表**（如需要）
2. **生成 DAO 层**: `make dao`
3. **在 `api/` 目录定义 API**，添加 OpenAPI 注解
4. **生成控制器**: `make ctrl`
5. **在 `internal/logic/` 实现业务逻辑**
6. **生成服务接口**: `make service`
7. **在 `internal/router/` 注册路由**

### 示例: 创建用户

```go
// 1. 定义 API (api/system/user/user.go)
type CreateReq struct {
    g.Meta   `path:"/user/create" method:"post" tags:"用户管理" summary:"创建用户"`
    Username string `v:"required|length:5,30" json:"username" dc:"用户名"`
    Password string `v:"required|length:6,30" json:"password" dc:"密码"`
}

// 2. 实现控制器 (internal/controller/system/system_user_user.go)
func (c *cUser) Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error) {
    data, err := service.SysUser().Create(ctx, &req.CreateUserInp)
    if err != nil {
        return nil, err
    }
    return &v1.CreateRes{Id: data.Id}, nil
}

// 3. 实现业务逻辑 (internal/logic/system/user/user.go)
func (s *sUser) Create(ctx context.Context, in *systemdto.CreateUserInp) (*systemdto.CreateUserModel, error) {
    // 检查用户名是否存在
    count, err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Username, in.Username).Count()
    if err != nil {
        return nil, err
    }
    if count > 0 {
        return nil, gerror.New("用户名已存在")
    }

    // 密码加密
    salt := grand.S(10)
    passwordHash := gmd5.MustEncryptString(in.Password + salt)

    // 插入用户
    id, err := dao.SysUser.Ctx(ctx).Data(do.SysUser{
        Username:     in.Username,
        Password:     passwordHash,
        PasswordSalt: salt,
    }).InsertAndGetId()

    if err != nil {
        return nil, gerror.Wrap(err, "创建用户失败")
    }

    return &systemdto.CreateUserModel{Id: uint64(id)}, nil
}
```

## 重要规则

### 禁止手动编辑
以下目录由 GoFrame CLI 自动生成，禁止手动编辑:
- `internal/service/` (由 `gf gen service` 生成)
- `internal/dao/` (由 `gf gen dao` 生成)
- `internal/model/do/` (由 `gf gen dao` 生成)
- `internal/model/entity/` (由 `gf gen dao` 生成)

### 数据库操作
始终使用 DAO 列常量:
```go
// ✅ 正确
dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Username, username)

// ❌ 错误
dao.SysUser.Ctx(ctx).Where("username", username)
```

### 错误处理
使用 `gerror` 包装错误并添加上下文:
```go
if err != nil {
    return nil, gerror.Wrap(err, "操作失败")
}
```

### 审计日志
对于安全关键操作，记录审计日志:
```go
_ = service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{
    Module:        consts.AuditModuleUser,
    Action:        consts.AuditActionCreate,
    Level:         consts.AuditLevelSecurity,
    TargetType:    "user",
    TargetId:      userId,
    OperationDesc: "创建用户",
    Status:        consts.AuditStatusSuccess,
})
```

### 事件发布
使用事件系统解耦业务逻辑:
```go
// 异步事件
event.GetDefaultBus().PublishAsync("user.registered", g.Map{
    "user_id": userId,
    "username": username,
}, event.WithContext(ctx))
```

## 关键模式

### 中间件链
定义在 `internal/logic/middleware/`:
- `PreFilter`: 请求预处理、CORS、trace ID
- `Response`: 统一响应格式化
- `Permission`: 基于 Authorizer 的权限验证
- `LimitBlacklist`: IP 黑名单和限流

### 树形结构 (iTree)
用于层级数据（菜单、部门）:
```go
// 使用 iTree DAO 包装器
treeDao := itree.NewTreeDao[*entity.SysMenu, *do.SysMenu](dao.SysMenu)
tree, err := treeDao.GetTree(ctx)
```

### 排序 (iSort)
用于拖拽排序:
```go
// 使用 iSort hook
dao.SysMenu.Hook(isort.NewHook(dao.SysMenu, isort.Config{
    OrderField: dao.SysMenu.Columns().Sort,
}))
```

## 配置文件

- `manifest/config/config.yaml`: 主配置文件
  - 服务器设置（端口、日志、pprof）
  - 数据库连接
  - Redis 配置
  - Token 设置
  - 队列配置
- `hack/config.yaml`: `gf build` 的构建配置

## 启动流程

1. `main.go` 初始化上下文并调用 `global.Init(ctx)`
2. `global.Init()` 设置时区、缓存适配器、事件总线、token、Storager 等基础设施
3. `cmd.Main.Run(ctx)` 启动所有服务（默认 Scheduler + HTTP + Queue）
4. `scheduler` 由 `cmd` 层负责启动，而不是在全局初始化阶段隐式启动
5. HTTP 服务器从 `internal/router/` 注册路由
6. 中间件链处理请求
7. 控制器委托给服务接口 → logic 实现 → DAO

## 测试

- 单元测试: 与实现放在同一目录，使用 `_test.go` 后缀
- 使用 `gtest` 或标准 `testing` 包
- 需要时 Mock 外部依赖
- 集成测试: 使用 `gtest.Client()` 进行 HTTP 测试

## 部署

- 单二进制部署: `gf build` 生成独立可执行文件
- Docker: `make image` 使用 `manifest/docker/Dockerfile` 构建容器
- Kubernetes: Kustomize 配置在 `manifest/deploy/kustomize/`
  - Base: 通用资源
  - Overlays: 环境特定配置（develop、staging、production）

## 其他说明

- **IP 定位**: 使用 `resource/ip/` 中的 qqwry 数据库进行 IP 地理定位
- **国际化**: 通过 `manifest/i18n/` 支持 zh-CN、zh-TW、en
- **验证码**: 通过 `internal/library/captcha/` 实现图片验证码
- **短信/邮件**: 提供商在 `internal/library/sms/` 和 `internal/library/ems/`
- **微信**: 集成在 `internal/library/wechat/`
- **磁盘队列**: 持久化队列存储在 `storage/diskqueue/`

详细文档请参阅 `docs/` 目录。
