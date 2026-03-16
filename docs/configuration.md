# 配置管理与运行时参数

GoFrame 提供统一的配置系统（`gcfg`）以实现多环境、多源、多格式的配置管理。本篇总结框架配置的核心能力及在 `iTi-FrameGo` 项目中的应用建议。

## 配置加载流程

1. 默认读取 `manifest/config/config.yaml` 及同级多环境配置文件。
2. 支持按名称加载：`config.<name>.yaml`、`config.<env>.yaml`。
3. 可指定自定义目录（如 `resource/config`）或远程配置中心。
4. CLI 命令优先读取 `hack/config.yaml` 中的 `gfcli` 节点。
5. 支持环境变量覆盖，通过 `GF_GCFG_FILE`、`GF_APP_ENV` 控制。

## 配置格式与解析

- 支持 `YAML`、`JSON`、`TOML`、`.ini` 等多种格式，默认 YAML。
- 使用 `g.Cfg()` 或 `gcfg.Instance()` 获取配置，支持分组 `group`。
- 可映射至结构体：`cfg.MustGet(ctx, "server.address").String()` 或 `cfg.MustStruct`.
- 动态刷新：配合 `gfsnotify` 实现热加载。

## 多环境策略

- 使用 `manifest/config/config.yaml` 存放公共配置。
- 通过 `config.dev.yaml`、`config.test.yaml`、`config.prod.yaml` 覆盖差异。
- 启动时设置 `GF_APP_ENV=dev` 自动加载对应环境文件。
- 机密信息（如数据库密码）建议使用环境变量或外部密钥管理服务。

## 服务配置关键项

- `server`：HTTP 服务端口、TLS、Hook、路由前缀。
- `logger`：日志级别、输出格式、分割策略。
- `database`：多数据源、读写分离、连接池。
- `redis`、`kafka`、`rabbitmq`：中间件配置，统一通过 `gins` 快速获取实例。
- `gfcli`：CLI 命令配置。

## 参数注入与依赖

- Controller/Logic 层可通过 `service.Context` 获取配置。
- 使用 `gcfg` 的 `Adapter` 接口对接 Nacos、Consul 等配置中心。
- 在测试或脚本中可通过 `gcfg.SetPath`、`gcfg.SetData` 注入临时配置。

## 最佳实践

- 统一配置入口：提供 `internal/consts` 或 `internal/pkg/config` 封装常用读取逻辑。
- 定义配置结构体并在应用启动时校验，避免运行期间错误。
- 将敏感配置与公共配置分离，结合 CI/CD 注入。
- 对变化频繁的配置启用热更新，结合事件监听处理逻辑变更。
- 编写配置文档与示例，确保团队认知一致。

参考官方文档：<https://goframe.org/preface>（配置管理章节）。

---

## 项目配置管理 (library/config)

项目实现了双层配置管理：**文件配置**（静态）+ **数据库配置**（动态）。

### 1. 文件配置（静态配置）

用于系统级、不常变更的配置，存储在 `manifest/config/config.yaml`。

#### 1.1 读取方法

```go
// 读取单个配置值
value := config.FileGet[string](ctx, "server.address", "127.0.0.1:8080")
port := config.FileGet[int](ctx, "server.port", 8080)
debug := config.FileGet[bool](ctx, "system.debug", false)

// 读取配置结构体
tokenCfg, err := config.FileGetStruct[*model.TokenConfig](ctx, "token")
logCfg, err := config.FileGetStruct[*model.LogConfig](ctx, "system.log")

// 必须成功读取（失败panic）
eventCfg := config.FileMustGetStruct[*model.EventBusConfig](ctx, "eventBus")

// 检查配置是否存在
if config.FileExists(ctx, "redis.default") {
    // ...
}
```

#### 1.2 快捷方法

```go
// 系统配置快捷方法（utility/cfg/system.go）
appName := cfg.AppName(ctx)        // 应用名称
isDebug := cfg.Debug(ctx)          // 是否调试模式
isDemo := cfg.IsDemo(ctx)          // 是否演示环境

// 配置结构体快捷方法（internal/library/config/shortcuts.go）
logCfg, err := config.GetLog(ctx)         // 日志配置
tokenCfg, err := config.GetToken(ctx)     // 令牌配置
tcpCfg, err := config.GetTCP(ctx)         // TCP配置
eventCfg, err := config.GetEventBus(ctx)  // 事件总线配置
```

#### 1.3 配置示例

```yaml
# manifest/config/config.yaml
system:
  appName: "iTi-FrameGo"
  debug: true
  isDemo: false
  log:
    enabled: true
    queue: false
    skipCode: ["ghttp"]

token:
  default:
    tokenName: "Authorization"
    timeout: 86400
    storageType: "redis"

eventBus:
  workerCount: 10
  queueSize: 1000
  enableLog: true
  defaultTimeout: 30
```

### 2. 数据库配置（动态配置）

用于业务级、需要运行时修改的配置，存储在 `sys_config` 表。

#### 2.1 读取方法

```go
// 读取单个配置值
value, err := config.Get[string](ctx, "sms", "smsMinInterval", "60")
interval, err := config.Get[int](ctx, "sms", "smsMinInterval", 60)
enabled, err := config.Get[bool](ctx, "auth", "registerEnabled", true)

// 读取配置分组（自动填充结构体）
smsCfg, err := config.GetStruct[*model.SmsConfig](ctx, "sms")
authCfg, err := config.GetStruct[*model.AuthConfig](ctx, "auth")
storageCfg, err := config.GetStruct[*model.StorageConfig](ctx, "storage")
```

#### 2.2 快捷方法

```go
// 业务配置快捷方法（internal/library/config/shortcuts.go）
wechatCfg, err := config.GetWechat(ctx)   // 微信配置
smsCfg, err := config.GetSms(ctx)         // 短信配置
authCfg, err := config.GetAuth(ctx)       // 登录配置
storageCfg, err := config.GetStorage(ctx)  // 上传配置
smtpCfg, err := config.GetSmtp(ctx)       // 邮件配置
basicCfg, err := config.GetBasic(ctx)     // 基础配置
geoCfg, err := config.GetGeo(ctx)         // 地理配置
```

#### 2.3 配置结构体定义

在 `internal/model/config.go` 中定义配置结构体，使用 `d` 或 `default` tag 指定默认值：

```go
type SmsConfig struct {
    SmsDrive       string `json:"smsDrive" d:"aliyun"`
    SmsMinInterval int    `json:"smsMinInterval" d:"60"`
    SmsMaxIpLimit  int    `json:"smsMaxIpLimit" d:"10"`
    SmsCodeExpire  int    `json:"smsCodeExpire" d:"300"`
}

type AuthConfig struct {
    RegisterEnabled    bool     `json:"registerEnabled" d:"true"`
    LoginCaptcha       bool     `json:"loginCaptcha" d:"true"`
    RegisterAutoLogin  bool     `json:"registerAutoLogin" d:"false"`
    DefaultUserRoleIds []string `json:"defaultUserRoleIds" d:""`
    DefaultUserRoles   []string `json:"defaultUserRoles" d:"user"`
    DefaultUserDepts   []string `json:"defaultUserDepts" d:""`
    DefaultUserPosts   []string `json:"defaultUserPosts" d:""`
    DefaultPassword    string   `json:"defaultPassword" d:"123456"`
}
```

`config.GetAuth(ctx)` 会优先将 `DefaultUserRoles` 转成角色 ID，再与 `DefaultUserRoleIds` 合并去重；注册默认关系与后台新增用户的默认回落都复用这组配置。

#### 2.4 配置分组常量

在 `internal/consts/config.go` 中定义配置分组：

```go
const (
    ConfigGroupWechat = "wechat"  // 微信配置
    ConfigGroupSms    = "sms"     // 短信配置
    ConfigGroupAuth   = "auth"    // 登录配置
    ConfigGroupStorage = "storage" // 上传配置
    ConfigGroupRole    = "role"    // 角色配置
    ConfigGroupSmtp   = "smtp"    // 邮件配置
    ConfigGroupBasic  = "basic"   // 基础配置
    ConfigGroupGeo    = "geo"     // 地理配置
)
```

### 3. 核心特性

#### 3.1 永久缓存 + 事件驱动更新

- 配置读取后永久缓存（无过期时间）
- 配置更新时发布 `EventConfigChanged` 事件
- 缓存监听器自动更新缓存，无需手动清理

#### 3.2 懒加载 + 自动初始化

- 首次读取不存在的配置分组时，自动从结构体 tag 提取默认值并写入数据库
- 后续读取直接从数据库获取，支持运行时修改

#### 3.3 类型安全 + 默认值

- 使用泛型确保类型安全：`Get[T]`、`GetStruct[T]`
- 支持默认值参数，配置不存在时返回默认值
- 结构体字段支持 `d` 或 `default` tag 定义默认值

#### 3.4 配置类型转换

支持多种数据类型（`internal/consts/config.go`）：

```go
const (
    ConfigTypeString   = "string"
    ConfigTypeInt      = "int"
    ConfigTypeBool     = "bool"
    ConfigTypeFloat64  = "float64"
    ConfigTypeSliceString = "[]string"
    ConfigTypeSliceInt    = "[]int"
    // ... 更多类型
)
```

### 4. 使用示例

#### 4.1 Logic 层使用

```go
func (s *sSms) SendCode(ctx context.Context, mobile string) error {
    // 获取短信配置
    cfg, err := config.GetSms(ctx)
    if err != nil {
        return err
    }
    
    // 使用配置
    if cfg.SmsMinInterval > 0 {
        // 检查发送间隔
    }
    
    // 根据驱动类型发送短信
    switch cfg.SmsDrive {
    case "aliyun":
        return s.sendByAliyun(ctx, mobile, cfg)
    case "tencent":
        return s.sendByTencent(ctx, mobile, cfg)
    }
    
    return nil
}
```

#### 4.2 添加新配置分组

1. 在 `internal/model/config.go` 定义结构体：

```go
type PayConfig struct {
    PayDrive    string `json:"payDrive" d:"wechat"`
    PayTimeout  int    `json:"payTimeout" d:"300"`
    PayNotifyUrl string `json:"payNotifyUrl" d:""`
}
```

2. 在 `internal/consts/config.go` 添加常量：

```go
const ConfigGroupPay = "pay"
```

3. 在 `internal/library/config/shortcuts.go` 添加快捷方法：

```go
func GetPay(ctx context.Context) (*model.PayConfig, error) {
    return GetStruct[*model.PayConfig](ctx, consts.ConfigGroupPay)
}
```

4. 使用配置：

```go
payCfg, err := config.GetPay(ctx)
```

### 5. 注意事项

- **文件配置**：用于系统级配置（服务器、数据库、日志等），不可运行时修改
- **数据库配置**：用于业务级配置（短信、上传、登录等），支持运行时修改
- 配置更新后需发布 `EventConfigChanged` 事件以更新缓存
- 结构体字段的 `json` tag 必须与数据库 `key` 字段一致
- 默认值 tag 使用 `d` 或 `default`，推荐使用 `d`（更简洁）
- 配置分组名称应在 `consts.ConfigGroups` 中注册
