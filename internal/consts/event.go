package consts

// EventName 事件名称常量
const (
	EventServerClose   = "server.close"   // 服务关闭事件
	EventConfigChanged = "config.changed" // 配置变更事件

	// 权限相关事件
	EventRoleResourcesChanged = "role.resources.changed"  // 角色资源权限变更
	EventRoleMenusChanged     = "role.menus.changed"      // 角色菜单变更
	EventRoleDataScopeChanged = "role.data_scope.changed" // 角色数据范围变更
	EventRoleCreated          = "role.created"            // 角色创建
	EventRoleDeleted          = "role.deleted"            // 角色删除
	EventUserRolesChanged     = "user.roles.changed"      // 用户角色变更
	EventMenuChanged          = "menu.changed"            // 菜单定义变更
	EventResourceChanged      = "resource.changed"        // 资源定义变更
	EventDeptChanged          = "dept.changed"            // 部门变更
	EventPostChanged          = "post.changed"            // 岗位变更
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
