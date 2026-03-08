# 审计日志系统使用文档

## 📋 系统概述

审计日志系统是一个符合等保三级要求的安全审计系统，用于记录系统中的安全相关操作和敏感数据访问。

### 核心特性

- ✅ 手动调用，细粒度控制
- ✅ 基于配置的审计级别控制
- ✅ 敏感数据自动脱敏
- ✅ 异步队列批量写入
- ✅ 差异对比（基于 r3labs/diff）
- ✅ 定时清理（保留6个月）
- ✅ 符合等保三级要求

---

## 🎯 审计级别说明

审计级别基于信息敏感度和影响范围划分：

| 级别 | 名称 | 定义 | 示例 |
|------|------|------|------|
| 1 | 信息级 | 一般性操作，影响范围小 | 修改个人资料、查看配置 |
| 2 | 警告级 | 敏感操作，需要关注 | 查看他人敏感信息、数据导入 |
| 3 | 严重级 | 高风险操作，必须审计 | 修改用户信息、删除数据、导出数据 |
| 4 | 安全级 | 安全相关，等保要求 | 登录/登出、创建/删除用户、权限分配 |

---

## 📖 使用示例

### 1. 记录用户创建审计日志

```go
import (
    "iTi-FrameGo/internal/consts"
    "iTi-FrameGo/internal/model/model/systemdto"
    "iTi-FrameGo/internal/service"
)

func CreateUser(ctx context.Context, in *UserCreateInp) error {
    startTime := gtime.Now()
    
    // 1. 执行业务逻辑
    userId, err := doCreateUser(ctx, in)
    
    // 2. 记录审计日志
    status := consts.AuditStatusSuccess
    errorMsg := ""
    if err != nil {
        status = consts.AuditStatusFail
        errorMsg = err.Error()
    }
    
    _ = service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{
        Module:        consts.AuditModuleUser,
        Action:        consts.AuditActionCreate,
        Level:         consts.AuditLevelSecurity, // 安全级
        RiskLevel:     consts.RiskLevelMedium,
        TargetType:    "user",
        TargetId:      userId,
        TargetName:    in.Username,
        NewValue:      in,
        OperationDesc: fmt.Sprintf("创建用户【%s】", in.Username),
        Reason:        in.Reason, // 操作原因
        Status:        status,
        ErrorMsg:      errorMsg,
        Duration:      int(gtime.Now().Sub(startTime).Milliseconds()),
    })
    
    return err
}
```

### 2. 记录权限变更审计日志

```go
func UpdateRolePermissions(ctx context.Context, in *RolePermissionInp) error {
    // 1. 获取旧数据
    oldRole, _ := dao.SysRole.Ctx(ctx).WherePri(in.RoleId).One()
    oldResources, _ := service.RoleResource().GetByRoleId(ctx, in.RoleId)
    
    // 2. 执行业务逻辑
    err := doUpdatePermissions(ctx, in)
    if err != nil {
        return err
    }
    
    // 3. 获取新数据
    newResources, _ := service.RoleResource().GetByRoleId(ctx, in.RoleId)
    
    // 4. 记录审计日志
    _ = service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{
        Module:        consts.AuditModulePermission,
        Action:        consts.AuditActionGrant,
        Level:         consts.AuditLevelSecurity, // 安全级
        RiskLevel:     consts.RiskLevelHigh,
        TargetType:    "role",
        TargetId:      in.RoleId,
        TargetName:    oldRole.RoleName,
        OldValue:      oldResources,
        NewValue:      newResources,
        OperationDesc: fmt.Sprintf("修改角色【%s】的权限", oldRole.RoleName),
        Reason:        in.Reason,
        BusinessId:    in.ApprovalId, // 关联审批单
        Status:        consts.AuditStatusSuccess,
    })
    
    return nil
}
```

### 3. 记录敏感数据查看审计日志

```go
func ViewUserSensitiveInfo(ctx context.Context, userId string) (*UserDetailModel, error) {
    // 1. 查询数据
    user, err := service.User().GetDetail(ctx, userId)
    if err != nil {
        return nil, err
    }
    
    // 2. 记录审计日志（查看他人敏感信息）
    currentUserId := token.UserId(ctx)
    if currentUserId != userId {
        _ = service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{
            Module:        consts.AuditModuleUser,
            Action:        consts.AuditActionView,
            Level:         consts.AuditLevelWarning, // 警告级
            RiskLevel:     consts.RiskLevelMedium,
            TargetType:    "user",
            TargetId:      userId,
            TargetName:    user.Username,
            OperationDesc: fmt.Sprintf("查看用户【%s】的敏感信息", user.Username),
            Status:        consts.AuditStatusSuccess,
        })
    }
    
    return user, nil
}
```

### 4. 记录数据导出审计日志

```go
func ExportUserData(ctx context.Context, in *UserQueryInp) error {
    // 1. 导出数据
    list, err := service.User().GetList(ctx, in)
    if err != nil {
        return err
    }
    
    // 2. 记录审计日志
    _ = service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{
        Module:        consts.AuditModuleData,
        Action:        consts.AuditActionExport,
        Level:         consts.AuditLevelCritical, // 严重级
        RiskLevel:     consts.RiskLevelHigh,
        TargetType:    "user",
        TargetLabel:   fmt.Sprintf("导出 %d 条用户数据", len(list)),
        OperationDesc: "导出用户数据",
        ExtraData: map[string]any{
            "count":  len(list),
            "filter": in,
        },
        Status: consts.AuditStatusSuccess,
    })
    
    return nil
}
```

---

## 🔧 API 接口说明

### 1. 分页查询审计日志

**接口**: `GET /system/audit/page`

**权限**: `system.audit.list`

**请求参数**:
```json
{
  "page": 1,
  "pageSize": 20,
  "module": "USER",
  "action": "CREATE",
  "level": 4,
  "operatorId": "user123",
  "operatorName": "张三",
  "targetType": "user",
  "targetId": "target123",
  "status": 1,
  "keyword": "关键字",
  "createdAt": ["2024-01-01 00:00:00", "2024-12-31 23:59:59"]
}
```

**响应示例**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [...],
    "page": 1,
    "pageSize": 20,
    "totalCount": 100
  }
}
```

### 2. 查询审计日志详情

**接口**: `GET /system/audit/{id}`

**权限**: `system.audit.info`

**响应示例**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": "xxx",
    "module": "USER",
    "action": "CREATE",
    "level": 4,
    "operatorName": "张三",
    "targetName": "李四",
    "operationDesc": "创建用户【李四】",
    "diffFormatted": "[新增] username = \"李四\"\n[新增] email = \"test@example.com\"",
    ...
  }
}
```

### 3. 统计审计日志

**接口**: `GET /system/audit/stats`

**权限**: `system.audit.stats`

**请求参数**:
```json
{
  "module": "USER",
  "groupBy": "action",
  "createdAt": ["2024-01-01 00:00:00", "2024-12-31 23:59:59"]
}
```

### 4. 删除审计日志

**接口**: `DELETE /system/audit/`

**权限**: `system.audit.delete`

**说明**: 仅超级管理员可删除，删除操作本身也会被审计。

---

## ⚙️ 配置说明

审计日志配置存储在 `sys_config` 表中，配置键为 `audit_log`。

### 配置项说明

```json
{
  "enabled": true,           // 是否启用审计日志
  "minLevel": 1,             // 最小记录级别（1-4）
  "queue": true,             // 是否使用队列异步写入
  "retentionDays": 180,      // 保留天数（6个月）
  "excludedModules": [],     // 排除的模块
  "excludedActions": [],     // 排除的操作
  "sensitiveFields": [       // 敏感字段列表
    "password",
    "phone",
    "email",
    "id_card",
    "bank_card"
  ]
}
```

### 配置示例

**只记录安全级别的审计日志**:
```json
{
  "enabled": true,
  "minLevel": 4,
  "queue": true,
  "retentionDays": 180
}
```

**排除某些模块**:
```json
{
  "enabled": true,
  "minLevel": 1,
  "excludedModules": ["SYSTEM"],
  "excludedActions": ["VIEW"]
}
```

---

## 🔐 敏感数据脱敏

审计日志会自动对敏感数据进行脱敏处理：

| 字段类型 | 脱敏规则 | 示例 |
|---------|---------|------|
| 密码 | 全部替换为 **** | mypassword → **** |
| 手机号 | 保留前3后4位 | 13812345678 → 138****5678 |
| 邮箱 | 保留前2位和@后内容 | test@example.com → te****@example.com |
| 身份证 | 保留前6后4位 | 110101199001011234 → 110101********1234 |
| 银行卡 | 保留后4位 | 6222021234567890123 → ***************0123 |

---

## 📅 定时任务

系统会自动清理过期的日志数据：

| 日志类型 | 清理时间 | 保留时长 |
|---------|---------|---------|
| 审计日志 | 每天凌晨3点 | 6个月 |
| 事件日志 | 每天凌晨4点 | 7天 |
| 请求日志 | 每天凌晨5点 | 6个月 |
| 登录日志 | 每天凌晨6点 | 6个月 |

---

## ❓ 常见问题

### 1. 审计日志写入失败会影响业务吗？

不会。审计日志写入失败只会记录错误日志，不会影响主业务流程。

### 2. 如何查看某个用户的所有操作记录？

使用 `operatorId` 参数查询：
```
GET /system/audit/page?operatorId=user123
```

### 3. 如何追踪某次操作的完整链路？

使用 `traceId` 参数，可以关联到请求日志：
```
GET /system/audit/page?traceId=xxx
GET /system/log/page?traceId=xxx
```

### 4. 审计日志可以删除吗？

只有超级管理员可以删除审计日志，且删除操作本身也会被审计。

### 5. 如何导出审计日志？

使用导出接口：
```
POST /system/audit/export
```

---

## 📚 参考资料

- [等保三级要求 GB/T 22239-2019](https://www.tc260.org.cn/)
- [审计日志合规说明](./audit_compliance.md)
- [GoFrame 官方文档](https://goframe.org)

