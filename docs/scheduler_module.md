# 本地任务调度模块使用说明

本文档基于当前项目已实现的持久化调度模块，给出三部分内容：

1. 业务 `handler` 注册示例
2. 前端字段与接口说明
3. 任务迁移与批量任务设计建议

---

## 1. 当前模块定位

当前调度模块适合这三类任务：

- 周期性后台维护任务
- 一次性延迟任务
- 批量业务触发后的异步补偿/同步任务

当前实现特性：

- 任务定义持久化到 `sys_scheduler_task`
- 执行历史持久化到 `sys_scheduler_log`
- 调度扫描与任务执行隔离，单个任务耗时不会阻塞主调度器
- 自动任务支持 `retryCount + retryInterval`
- `misfire` 采用“跳过并记录日志”策略
- 手动触发不修改 `next_fire_at` 与 `last_fire_at`
- `concurrencyPolicy=forbid` 时同一任务不会重入

---

## 2. 已内置 handler

当前系统已内置这些真实可用的 handler：

- `system.scheduler.log.clean`
- `system.audit.clean`
- `system.event_log.clean`
- `system.request_log.clean`
- `system.login_log.clean`

用途：清理系统调度日志、审计日志、事件日志、请求日志和登录日志。

参数示例：

```json
{
 "retentionDays": 30
}
```

说明：

- 若未传 `retentionDays`，则使用文件配置 `scheduler.logRetentionDays`
- `system.audit.clean` 走审计模块自身配置，不依赖 `retentionDays`
- `system.event_log.clean` 默认保留 7 天，可通过 `params.retentionDays` 覆盖
- `system.request_log.clean`、`system.login_log.clean` 默认保留 180 天，可通过 `params.retentionDays` 覆盖
- 当前项目已移除旧的裸 `gcron` 清理逻辑，统一由 scheduler 接管

---

## 2.1 启动方式

Scheduler 现在由命令层显式启动，不再在 `global.Init()` 阶段自动启动。

常用命令：

```bash
go run main.go             # 启动 Scheduler + HTTP + Queue
go run main.go scheduler   # 仅启动 Scheduler
go run main.go http        # 仅启动 HTTP
go run main.go queue       # 仅启动 Queue
```

这样做的好处：

- 部署角色更清晰，scheduler 可以单独扩缩容
- 避免任意进程在全局初始化时隐式带起调度线程
- 与 queue 的命令式启动模型保持一致

---

## 3. 业务 handler 注册示例

推荐做法：**每个业务模块在自己的初始化文件中注册 handler，handler 内只负责参数解析和调用业务 service**。

### 3.1 示例：用户状态同步任务

建议文件位置：

- `internal/logic/system/scheduler_handlers_user.go`

示例代码：

```go
package system

import (
    "context"
    libscheduler "iTi-FrameGo/internal/library/scheduler"
    "iTi-FrameGo/internal/service"

    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/util/gconv"
)

func init() {
    libscheduler.Register("system.user.status.sync", func(ctx context.Context, tc *libscheduler.TaskContext) error {
        userId := gconv.String(tc.Params["userId"])
        if userId == "" {
            return gerror.New("userId is required")
        }

        if err := service.SysUser().SyncStatus(ctx, userId); err != nil {
            return err
        }

        tc.SetResult(g.Map{
            "userId": userId,
            "status": "ok",
        })
        return nil
    }, &libscheduler.HandlerMeta{
        Name:        "用户状态同步",
        Description: "根据 userId 同步用户状态",
    })
}
```

### 3.2 handler 设计原则

建议遵循下面 6 条：

- `handler` 保持薄：只做参数解析、幂等校验、调用 service
- 业务逻辑下沉到 `service` 或已有业务方法，不在 handler 里堆流程
- 参数只放必要标识，如 `userId`、`orderId`、`batchId`
- 返回结果只放简要摘要，避免把大对象写入日志表
- 必须保证幂等，尤其是手动重试和自动重试场景
- 禁止在 handler 中直接依赖 HTTP 请求上下文对象

---

## 4. 前端字段说明

### 4.1 任务列表建议字段

任务列表建议展示：

- `name`：任务名称
- `taskKey`：处理器标识
- `groupName`：任务分组
- `scheduleType`：调度类型
- `status`：启用/禁用
- `running`：是否存在运行实例
- `concurrencyPolicy`：并发策略
- `nextFireAt`：下次触发时间
- `lastFireAt`：上次触发时间
- `retryCount`：最大重试次数
- `retryInterval`：重试间隔秒数
- `updatedAt`：更新时间

### 4.2 任务表单字段

创建/编辑任务建议使用以下字段：

| 字段 | 类型 | 必填 | 说明 |
|---|---|---:|---|
| `name` | string | 是 | 任务名称 |
| `taskKey` | string | 是 | 处理器注册键，必须来自 handler 列表 |
| `groupName` | string | 否 | 分组，默认 `default` |
| `scheduleType` | string | 是 | `cron / interval / once` |
| `cronExpr` | string | 条件必填 | `scheduleType=cron` 时必填 |
| `intervalSeconds` | number | 条件必填 | `scheduleType=interval` 时必填，且大于 0 |
| `nextFireAt` | datetime | 条件必填 | `scheduleType=once` 时必填 |
| `timezone` | string | 否 | 默认 `Asia/Shanghai` |
| `params` | string(json) | 否 | 任务参数 JSON |
| `timeoutSeconds` | number | 否 | 单次执行超时秒数 |
| `retryCount` | number | 否 | 自动任务失败后的最大重试次数 |
| `retryInterval` | number | 否 | 自动重试间隔秒数 |
| `concurrencyPolicy` | string | 否 | `forbid / allow` |
| `status` | number | 否 | `0=禁用 1=启用` |
| `description` | string | 否 | 任务描述 |

### 4.3 前端枚举建议

#### 调度类型

```ts
[
  { label: 'Cron', value: 'cron' },
  { label: '固定间隔', value: 'interval' },
  { label: '一次性', value: 'once' },
]
```

#### 并发策略

```ts
[
  { label: '禁止并发', value: 'forbid' },
  { label: '允许并发', value: 'allow' },
]
```

#### 任务状态

```ts
[
  { label: '禁用', value: 0 },
  { label: '启用', value: 1 },
]
```

#### 日志状态

```ts
[
  { label: '运行中', value: 0 },
  { label: '成功', value: 1 },
  { label: '失败', value: 2 },
  { label: '超时', value: 3 },
  { label: '跳过', value: 4 },
]
```

### 4.4 接口清单

#### 任务接口

- `GET /system/scheduler/task/page`
- `GET /system/scheduler/task/list`
- `GET /system/scheduler/task/detail`
- `POST /system/scheduler/task/create`
- `PUT /system/scheduler/task/update`
- `DELETE /system/scheduler/task/delete`
- `POST /system/scheduler/task/enable`
- `POST /system/scheduler/task/disable`
- `POST /system/scheduler/task/trigger`

#### 日志接口

- `GET /system/scheduler/log/page`
- `GET /system/scheduler/log/detail`
- `DELETE /system/scheduler/log/delete`

#### handler 接口

- `GET /system/scheduler/handler/list`

### 4.5 前端交互建议

建议前端这样做：

- 创建/编辑时，`taskKey` 必须从 handler 列表下拉选择，不允许自由输入
- `scheduleType` 切换时动态控制字段显示
- `params` 优先做 JSON 编辑器，而不是普通文本框
- 手动触发按钮需要二次确认
- 日志详情页建议突出显示 `errorMsg`、`durationMs`、`retryAttempt`

---

## 5. 批量任务与多级任务建议

### 5.1 推荐优先级

对于“单项任务”和“批量任务”并存的业务，推荐优先采用下面顺序：

1. **共享 service 逻辑**
2. **批量 handler 内部做分片/分页处理**
3. **批量 handler 拆成多个子任务**
4. **任务内再调度任务**（最后手段）

### 5.2 最推荐方案：共享 service，不共享 handler

例如：

- 单项操作：修改某值后同步状态
- 批量操作：批量修改后批量同步状态

最佳实践不是“批量 handler 去直接调用单项 handler”，而是：

- 抽出统一 service：`SyncStatus(ctx, id)`
- 单项 handler 调 `SyncStatus`
- 批量 handler 循环或分页调 `SyncStatus`

优点：

- 业务逻辑只有一份
- 不引入调度耦合
- 失败点更容易定位
- 避免“任务套任务”导致链路复杂化

### 5.3 如果批量数据量很大

若批量数据量很大，不建议一个任务里把 10 万条都跑完。

更好的方式：

- 先生成一个 `batchId`
- 批量 handler 只负责切片
- 按分页或分片生成多个子任务参数
- 每个子任务只处理一个固定分片

子任务参数示例：

```json
{
  "batchId": "b20260312001",
  "page": 3,
  "pageSize": 500
}
```

这样做的好处：

- 每个任务耗时受控
- 失败可单独重试
- 日志可按分片定位
- 更适合后续扩展为队列化执行

---

## 6. 如果一个任务必须调度另一个任务

这不是首选，但如果业务上必须这样做，建议遵循下面规则。

### 6.1 允许的场景

只在这些场景使用：

- 批处理主任务负责“拆分”，子任务负责“执行”
- 主任务只负责编排，不做重业务逻辑
- 子任务天然独立，允许失败后单独重试

### 6.2 不建议的场景

不要这样做：

- A handler 直接调用 B handler 函数
- 任务链无限递归生成任务
- 子任务是否成功决定主事务是否提交
- 在任务里串很多层“调度另一个任务”

### 6.3 最佳实践

若必须“任务调度任务”，建议：

- 主任务只负责生成子任务，不直接执行业务细节
- 子任务必须有唯一业务键，确保幂等
- 使用明确的 `batchId / shard / bizId` 参数
- 限制单次生成数量，避免瞬时打爆 worker pool
- 给每类子任务设置统一分组，方便筛选日志
- 主任务只记录“拆分结果摘要”，不要等待所有子任务完成

一句话总结：

> 可以编排子任务，但不要把“任务调度器”当工作流引擎来滥用。

---

## 7. 迁移建议

当前你说“暂不考虑现有任务”，这是正确的。迁移建议放到第二阶段做。

### 7.1 建议迁移步骤

#### 第一步：盘点旧任务

整理现有本地任务，按下面维度分类：

- 周期任务 / 一次性任务
- 纯系统维护 / 业务补偿 / 批量处理
- 是否要求幂等
- 是否允许重试
- 是否允许并发
- 是否需要拆分子任务

#### 第二步：抽业务 service

在迁移前，先把旧任务中的核心业务逻辑抽到 service。

目标是：

- 旧实现能调 service
- 新调度 handler 也能调同一个 service

#### 第三步：注册新 handler

为每类任务注册新 handler，但**先不启用线上任务**。

#### 第四步：用一次性任务做小流量验证

建议先创建：

- 一条 `once` 任务
- 一条 `interval` 测试任务
- 一条手动触发测试任务

重点验证：

- 参数解析是否正确
- 执行日志是否完整
- 重试与超时是否符合预期
- 手动触发是否不影响原计划

#### 第五步：灰度迁移

不要一次替换全部旧任务，建议：

- 新旧并行一段时间
- 新任务先禁用，手动触发验证
- 验证稳定后再启用自动调度
- 最后再下线旧任务

### 7.2 哪类任务优先迁移

建议优先迁移：

- 日志清理
- 缓存刷新
- 状态补偿
- 小体量批处理

建议后迁移：

- 强事务耦合任务
- 超长耗时批任务
- 一次触发海量子任务的任务
- 依赖很多隐式上下文的旧任务

---

## 8. 推荐的任务参数设计

参数尽量保持小而清晰，建议优先传标识，不传大对象。

推荐：

```json
{
  "bizId": "123",
  "operator": "system",
  "batchId": "b20260312001"
}
```

不推荐：

```json
{
  "fullUserObject": { "...": "..." },
  "allRows": ["...大量数据..."]
}
```

原因：

- 日志快照会膨胀
- 任务重试时数据可能已过期
- 参数过大不利于排障和迁移

---

## 9. 你接下来最值得做的事

建议按下面顺序继续：

1. 先确定首批要注册的 3~5 个业务 handler
2. 前端先做“handler 下拉 + 任务 CRUD + 日志分页”三块基础页面
3. 挑一个低风险任务做首次灰度迁移
4. 最后再决定是否要支持“批量拆子任务”的二阶段能力
