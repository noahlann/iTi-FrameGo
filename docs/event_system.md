# 事件系统使用指南

## 1. 概述

事件系统是基于 GoFrame gqueue 实现的本地事件总线，支持同步/异步事件发布、超时控制、重试机制和事件日志记录。

### 1.1 核心特性

- ✅ **同步/异步事件发布** - 支持同步阻塞和异步非阻塞两种发布模式
- ✅ **超时控制** - 为每个处理器设置独立的超时时间
- ✅ **重试机制** - 失败自动重试，可配置重试次数
- ✅ **优先级排序** - 通过 Order 字段控制处理器执行顺序
- ✅ **优雅关闭** - 基于 gqueue.Close() 实现工作协程的优雅退出
- ✅ **事件日志** - 记录事件发布和处理结果到数据库
- ✅ **配置管理** - 支持从配置文件或数据库加载配置

### 1.2 目录结构

```
internal/library/event/
├── bus.go          # 事件总线核心实现
├── types.go        # 类型定义
├── config.go       # 配置管理
├── init.go         # 初始化函数
└── bus_test.go     # 单元测试
```

## 2. 快速开始

### 2.1 初始化事件总线

事件总线在应用启动时自动初始化：

```go
// internal/global/init.go
func init() {
    // 事件总线初始化
    event.InitEventBus(ctx)
}
```

### 2.2 订阅事件

在业务逻辑层注册事件监听器：

```go
// internal/logic/user/user.go
func init() {
    // 注册用户相关事件监听器
    registerUserEvents()
}

func registerUserEvents() {
    bus := event.GetDefaultBus()
    
    // 订阅用户注册事件
    bus.Subscribe("user.registered", &event.HandlerConfig{
        Name:       "SendWelcomeEmail",
        Handler:    handleUserRegistered,
        Timeout:    5 * time.Second,
        RetryTimes: 2,
        Order:      1,
    })
    
    // 订阅用户登录事件
    bus.Subscribe("user.login", &event.HandlerConfig{
        Name:    "RecordLoginLog",
        Handler: handleUserLogin,
        Order:   0,
    })
}

// 事件处理器
func handleUserRegistered(ctx context.Context, e *event.Event) error {
    // 获取事件数据
    userData := e.Data.(map[string]interface{})
    userId := userData["user_id"].(uint64)
    email := userData["email"].(string)
    
    // 发送欢迎邮件
    err := sendWelcomeEmail(ctx, email)
    if err != nil {
        return gerror.Wrap(err, "发送欢迎邮件失败")
    }
    
    g.Log().Info(ctx, "欢迎邮件发送成功", g.Map{"userId": userId})
    return nil
}
```

### 2.3 发布事件

#### 同步发布（阻塞等待）

```go
// 发布同步事件
result, err := event.GetDefaultBus().PublishSync(
    "user.registered",
    g.Map{
        "user_id": user.Id,
        "username": user.Username,
        "email": user.Email,
    },
    event.WithContext(ctx),
)

if err != nil {
    return err
}

// 检查执行结果
if !result.Success {
    g.Log().Warning(ctx, "事件处理失败", g.Map{
        "event": "user.registered",
        "results": result.HandlerResults,
    })
}
```

#### 异步发布（立即返回）

```go
// 发布异步事件
err := event.GetDefaultBus().PublishAsync(
    "user.login",
    g.Map{
        "user_id": user.Id,
        "ip": ip,
        "user_agent": userAgent,
    },
    event.WithContext(ctx),
    event.WithSource("web"),
)

if err != nil {
    g.Log().Error(ctx, "发布事件失败", err)
}
```

## 3. 核心 API

### 3.1 事件总线

#### 获取默认总线

```go
bus := event.GetDefaultBus()
```

#### 创建自定义总线

```go
config := &model.EventBusConfig{
    WorkerNum: 20,
    QueueSize: 2000,
}
bus := event.NewEventBus(config)
```

### 3.2 订阅事件

```go
err := bus.Subscribe(eventName string, config *HandlerConfig) error
```

**HandlerConfig 参数：**

```go
type HandlerConfig struct {
    Name       string        // 处理器名称（必填）
    Handler    Handler       // 处理器函数（必填）
    Timeout    time.Duration // 超时时间（0表示不限制）
    RetryTimes int           // 重试次数（0表示不重试）
    Order      int           // 执行顺序（数值越小优先级越高）
}
```

### 3.3 取消订阅

```go
err := bus.Unsubscribe(eventName string, handlerName string) error
```

### 3.4 发布事件

#### 同步发布

```go
result, err := bus.PublishSync(
    eventName string,
    data any,
    opts ...EventOption,
) (*EventResult, error)
```

#### 异步发布

```go
err := bus.PublishAsync(
    eventName string,
    data any,
    opts ...EventOption,
) error
```

### 3.5 事件选项

```go
// 设置上下文
event.WithContext(ctx)

// 设置事件来源
event.WithSource("api")

// 设置追踪ID
event.WithTraceID("custom-trace-id")

// 设置标签
event.WithTags("important", "user")

// 设置元数据
event.WithMetadata(g.Map{
    "ip": "192.168.1.1",
    "device": "mobile",
})
```

## 4. 高级用法

### 4.1 多处理器执行顺序

通过 `Order` 字段控制处理器执行顺序：

```go
// Order 值越小，优先级越高
bus.Subscribe("order.created", &event.HandlerConfig{
    Name:    "ValidateOrder",
    Handler: validateOrder,
    Order:   1, // 第一个执行
})

bus.Subscribe("order.created", &event.HandlerConfig{
    Name:    "DeductInventory",
    Handler: deductInventory,
    Order:   2, // 第二个执行
})

bus.Subscribe("order.created", &event.HandlerConfig{
    Name:    "SendNotification",
    Handler: sendNotification,
    Order:   3, // 第三个执行
})
```

### 4.2 超时控制

为处理器设置超时时间：

```go
bus.Subscribe("payment.process", &event.HandlerConfig{
    Name:    "CallPaymentGateway",
    Handler: callPaymentGateway,
    Timeout: 10 * time.Second, // 10秒超时
})
```

### 4.3 重试机制

配置失败重试：

```go
bus.Subscribe("email.send", &event.HandlerConfig{
    Name:       "SendEmail",
    Handler:    sendEmail,
    RetryTimes: 3, // 失败后重试3次
    Timeout:    5 * time.Second,
})
```

### 4.4 事件数据传递

推荐使用 `g.Map` 传递结构化数据：

```go
// 发布事件
bus.PublishAsync("order.created", g.Map{
    "order_id": orderId,
    "user_id": userId,
    "amount": amount,
    "items": []g.Map{
        {"product_id": 1, "quantity": 2},
        {"product_id": 2, "quantity": 1},
    },
})

// 处理事件
func handleOrderCreated(ctx context.Context, e *event.Event) error {
    data := e.Data.(g.Map)
    orderId := gconv.Uint64(data["order_id"])
    userId := gconv.Uint64(data["user_id"])
    amount := gconv.Float64(data["amount"])
    
    // 业务处理...
    return nil
}
```

## 5. 配置管理

### 5.1 配置文件

在 `manifest/config/config.yaml` 中添加配置：

```yaml
# 事件总线配置
eventBus:
  workerNum: 10      # 工作协程数量
  queueSize: 1000    # 队列大小
```

### 5.2 数据库配置

配置会自动从 `sys_config` 表加载：

```sql
INSERT INTO `sys_config` (`config_name`, `config_key`, `config_value`, `config_type`, `remark`)
VALUES ('事件总线配置', 'event_bus', '{"workerNum":10,"queueSize":1000}', 'json', '事件总线配置');
```

### 5.3 配置优先级

1. 数据库配置（最高优先级）
2. 配置文件
3. 默认配置（WorkerNum: 10, QueueSize: 1000）

## 6. 事件日志

### 6.1 数据库表结构

事件系统会自动记录事件日志到数据库：

- `sys_event_log` - 事件发布日志
- `sys_event_handle_log` - 事件处理日志

### 6.2 日志记录

日志记录在 logic 层实现（需要手动实现）：

```go
// internal/logic/event_log/event_log.go
func RecordEventLog(ctx context.Context, event *event.Event, result *event.EventResult) error {
    // 记录事件日志
    eventLogId, err := dao.SysEventLog.Ctx(ctx).Data(do.SysEventLog{
        EventName: event.Name,
        EventData: gjson.MustEncodeString(event.Data),
        TraceId:   event.TraceID,
        Source:    event.Source,
        Status:    getEventStatus(result),
        CreatedAt: gtime.Now(),
    }).InsertAndGetId()
    
    if err != nil {
        return err
    }
    
    // 记录处理器日志
    for _, hr := range result.HandlerResults {
        dao.SysEventHandleLog.Ctx(ctx).Data(do.SysEventHandleLog{
            EventLogId:    gconv.String(eventLogId),
            HandlerName:   hr.HandlerName,
            Status:        hr.Status,
            ErrorMsg:      getErrorMsg(hr.Error),
            RetryTimes:    hr.RetryTimes,
            ExecutionTime: hr.ExecutionTime.Milliseconds(),
            CreatedAt:     gtime.Now(),
        }).Insert()
    }
    
    return nil
}
```

## 7. 最佳实践

### 7.1 事件命名规范

使用 `模块.动作` 格式命名事件：

```go
// 用户模块
"user.registered"   // 用户注册
"user.login"        // 用户登录
"user.logout"       // 用户登出
"user.updated"      // 用户信息更新

// 订单模块
"order.created"     // 订单创建
"order.paid"        // 订单支付
"order.shipped"     // 订单发货
"order.completed"   // 订单完成
```

### 7.2 处理器命名规范

使用清晰的动词短语命名处理器：

```go
"SendWelcomeEmail"      // 发送欢迎邮件
"UpdateUserStatistics"  // 更新用户统计
"NotifyAdmin"           // 通知管理员
"RecordLoginLog"        // 记录登录日志
```

### 7.3 错误处理

处理器应该返回明确的错误信息：

```go
func handlePayment(ctx context.Context, e *event.Event) error {
    orderId := gconv.Uint64(e.Data.(g.Map)["order_id"])
    
    // 业务处理
    err := processPayment(ctx, orderId)
    if err != nil {
        // 返回包装后的错误，包含上下文信息
        return gerror.Wrapf(err, "处理订单支付失败: orderId=%d", orderId)
    }
    
    return nil
}
```

### 7.4 同步 vs 异步选择

**使用同步事件的场景：**
- 需要立即知道处理结果
- 处理失败需要回滚主流程
- 处理时间短（< 100ms）

**使用异步事件的场景：**
- 不需要立即知道处理结果
- 处理失败不影响主流程
- 处理时间长或涉及外部调用

### 7.5 避免循环依赖

不要在事件处理器中发布会触发自己的事件：

```go
// ❌ 错误示例
func handleUserUpdated(ctx context.Context, e *event.Event) error {
    // 更新用户信息
    updateUser(ctx, userId)
    
    // 又发布了 user.updated 事件，造成循环
    event.GetDefaultBus().PublishAsync("user.updated", data)
    return nil
}

// ✅ 正确示例
func handleUserUpdated(ctx context.Context, e *event.Event) error {
    // 只做必要的处理，不再发布相同事件
    updateUserStatistics(ctx, userId)
    return nil
}
```

### 7.6 性能优化

1. **合理设置工作协程数**：根据事件处理的 CPU/IO 密集程度调整
2. **控制队列大小**：避免内存溢出
3. **使用异步事件**：减少主流程阻塞
4. **批量处理**：对于大量相似事件，考虑批量处理

## 8. 常见问题

### 8.1 事件丢失

**问题**：异步事件在应用关闭时可能丢失

**解决方案**：
- 重要事件使用同步发布
- 或在应用关闭前调用 `bus.Close()` 等待队列处理完成

### 8.2 处理器超时

**问题**：处理器执行时间过长导致超时

**解决方案**：
- 增加 Timeout 时间
- 优化处理器逻辑
- 将耗时操作拆分为多个事件

### 8.3 内存占用过高

**问题**：队列积压导致内存占用过高

**解决方案**：
- 减小 QueueSize
- 增加 WorkerNum
- 优化处理器性能

## 9. 完整示例

### 9.1 用户注册流程

```go
// 1. 注册事件监听器
func init() {
    bus := event.GetDefaultBus()
    
    // 发送欢迎邮件
    bus.Subscribe("user.registered", &event.HandlerConfig{
        Name:       "SendWelcomeEmail",
        Handler:    sendWelcomeEmail,
        Timeout:    5 * time.Second,
        RetryTimes: 2,
        Order:      1,
    })
    
    // 赠送新人优惠券
    bus.Subscribe("user.registered", &event.HandlerConfig{
        Name:    "GiveNewUserCoupon",
        Handler: giveNewUserCoupon,
        Order:   2,
    })
    
    // 更新统计数据
    bus.Subscribe("user.registered", &event.HandlerConfig{
        Name:    "UpdateStatistics",
        Handler: updateStatistics,
        Order:   3,
    })
}

// 2. 用户注册逻辑
func (s *sUser) Register(ctx context.Context, in *model.RegisterInp) error {
    // 创建用户
    userId, err := createUser(ctx, in)
    if err != nil {
        return err
    }
    
    // 发布用户注册事件
    event.GetDefaultBus().PublishAsync("user.registered", g.Map{
        "user_id": userId,
        "username": in.Username,
        "email": in.Email,
        "mobile": in.Mobile,
    }, event.WithContext(ctx))
    
    return nil
}

// 3. 事件处理器实现
func sendWelcomeEmail(ctx context.Context, e *event.Event) error {
    data := e.Data.(g.Map)
    email := gconv.String(data["email"])
    username := gconv.String(data["username"])
    
    return emailService.Send(ctx, email, "欢迎注册", 
        fmt.Sprintf("欢迎 %s 加入我们！", username))
}

func giveNewUserCoupon(ctx context.Context, e *event.Event) error {
    data := e.Data.(g.Map)
    userId := gconv.Uint64(data["user_id"])
    
    return couponService.GiveNewUserCoupon(ctx, userId)
}

func updateStatistics(ctx context.Context, e *event.Event) error {
    return statisticsService.IncrementUserCount(ctx)
}
```

## 10. 与其他事件系统对比

项目中存在两个事件系统：

### 10.1 本地事件总线（internal/library/event）

**特点：**
- 基于 gqueue 实现
- 支持同步/异步发布
- 支持超时、重试、优先级
- 适合进程内事件通信

**使用场景：**
- 业务流程解耦
- 异步任务处理
- 模块间通信

### 10.2 工具事件系统（utility/util/event.go）

**特点：**
- 简单的观察者模式
- 只支持同步调用
- 轻量级实现

**使用场景：**
- 简单的事件通知
- 工具函数回调

**建议：**
- 业务逻辑使用 `internal/library/event`
- 工具函数使用 `utility/util/event.go`
- 两者职责分离，互不干扰

