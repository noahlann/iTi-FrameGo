// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAuditLog is the golang structure of table sys_audit_log for DAO operations like Where/Data.
type SysAuditLog struct {
	g.Meta           `orm:"table:sys_audit_log, do:true"`
	Id               any         // 主键ID
	TraceId          any         // 追踪ID（关联请求链路）
	Module           any         // 模块（USER/ROLE/PERMISSION/DATA/SYSTEM/AUTH）
	Action           any         // 操作（CREATE/UPDATE/DELETE/GRANT/REVOKE/EXPORT/VIEW）
	Level            any         // 审计级别：1-信息 2-警告 3-严重 4-安全
	RiskLevel        any         // 风险等级（LOW/MEDIUM/HIGH/CRITICAL）
	OperatorId       any         // 操作人ID
	OperatorName     any         // 操作人名称
	OperatorType     any         // 操作人类型（USER/SYSTEM/API）
	OperatorIp       any         // 操作IP
	OperatorLocation any         // 操作地点（省市区）
	TargetType       any         // 目标类型（user/role/permission/config/data）
	TargetId         any         // 目标ID
	TargetName       any         // 目标名称
	TargetLabel      any         // 目标标签（便于搜索）
	OperationDesc    any         // 操作描述
	OldValue         *gjson.Json // 变更前数据（脱敏后）
	NewValue         *gjson.Json // 变更后数据（脱敏后）
	Diff             *gjson.Json // 差异数据
	Reason           any         // 操作原因/备注
	BusinessId       any         // 关联业务ID（工单、审批单等）
	ExtraData        *gjson.Json // 扩展数据
	Tags             any         // 标签（逗号分隔）
	UserAgent        any         // 用户代理
	Status           any         // 状态：1-成功 2-失败
	ErrorMsg         any         // 错误信息
	Duration         any         // 操作耗时（毫秒）
	CreatedAt        *gtime.Time // 创建时间
	UpdatedAt        *gtime.Time // 更新时间
}
