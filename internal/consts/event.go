package consts

// EventName 事件名称常量
const (
	EventServerClose   = "server.close"   // 服务关闭事件
	EventConfigChanged = "config.changed" // 配置变更事件

	// 权限相关事件
	EventRolePermissionUpdated = "role.permission.updated" // 角色权限更新
	EventRoleCreated           = "role.created"            // 角色创建
	EventRoleDeleted           = "role.deleted"            // 角色删除
	EventUserRoleChanged       = "user.role.changed"       // 用户角色变更
)

// EventLogStatus 事件日志状态
type EventLogStatus = int

const (
	EventLogStatusSuccess     EventLogStatus = 0 // 成功
	EventLogStatusPartialFail EventLogStatus = 1 // 部分失败
	EventLogStatusAllFail     EventLogStatus = 2 // 全部失败
)

// EventHandleLogStatus 事件处理日志状态
type EventHandleLogStatus = int

const (
	EventHandleLogStatusSuccess EventHandleLogStatus = 0 // 成功
	EventHandleLogStatusFail    EventHandleLogStatus = 1 // 失败
	EventHandleLogStatusTimeout EventHandleLogStatus = 2 // 超时
)
