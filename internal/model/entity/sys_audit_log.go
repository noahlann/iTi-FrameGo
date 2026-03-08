// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAuditLog is the golang structure for table sys_audit_log.
type SysAuditLog struct {
	Id               string      `json:"id"               orm:"id"                description:"主键ID"`
	TraceId          string      `json:"traceId"          orm:"trace_id"          description:"追踪ID（关联请求链路）"`
	Module           string      `json:"module"           orm:"module"            description:"模块（USER/ROLE/PERMISSION/DATA/SYSTEM/AUTH）"`
	Action           string      `json:"action"           orm:"action"            description:"操作（CREATE/UPDATE/DELETE/GRANT/REVOKE/EXPORT/VIEW）"`
	Level            int         `json:"level"            orm:"level"             description:"审计级别：1-信息 2-警告 3-严重 4-安全"`
	RiskLevel        string      `json:"riskLevel"        orm:"risk_level"        description:"风险等级（LOW/MEDIUM/HIGH/CRITICAL）"`
	OperatorId       string      `json:"operatorId"       orm:"operator_id"       description:"操作人ID"`
	OperatorName     string      `json:"operatorName"     orm:"operator_name"     description:"操作人名称"`
	OperatorType     string      `json:"operatorType"     orm:"operator_type"     description:"操作人类型（USER/SYSTEM/API）"`
	OperatorIp       string      `json:"operatorIp"       orm:"operator_ip"       description:"操作IP"`
	OperatorLocation string      `json:"operatorLocation" orm:"operator_location" description:"操作地点（省市区）"`
	TargetType       string      `json:"targetType"       orm:"target_type"       description:"目标类型（user/role/permission/config/data）"`
	TargetId         string      `json:"targetId"         orm:"target_id"         description:"目标ID"`
	TargetName       string      `json:"targetName"       orm:"target_name"       description:"目标名称"`
	TargetLabel      string      `json:"targetLabel"      orm:"target_label"      description:"目标标签（便于搜索）"`
	OperationDesc    string      `json:"operationDesc"    orm:"operation_desc"    description:"操作描述"`
	OldValue         *gjson.Json `json:"oldValue"         orm:"old_value"         description:"变更前数据（脱敏后）"`
	NewValue         *gjson.Json `json:"newValue"         orm:"new_value"         description:"变更后数据（脱敏后）"`
	Diff             *gjson.Json `json:"diff"             orm:"diff"              description:"差异数据"`
	Reason           string      `json:"reason"           orm:"reason"            description:"操作原因/备注"`
	BusinessId       string      `json:"businessId"       orm:"business_id"       description:"关联业务ID（工单、审批单等）"`
	ExtraData        *gjson.Json `json:"extraData"        orm:"extra_data"        description:"扩展数据"`
	Tags             string      `json:"tags"             orm:"tags"              description:"标签（逗号分隔）"`
	UserAgent        string      `json:"userAgent"        orm:"user_agent"        description:"用户代理"`
	Status           int         `json:"status"           orm:"status"            description:"状态：1-成功 2-失败"`
	ErrorMsg         string      `json:"errorMsg"         orm:"error_msg"         description:"错误信息"`
	Duration         int         `json:"duration"         orm:"duration"          description:"操作耗时（毫秒）"`
	CreatedAt        *gtime.Time `json:"createdAt"        orm:"created_at"        description:"创建时间"`
	UpdatedAt        *gtime.Time `json:"updatedAt"        orm:"updated_at"        description:"更新时间"`
}
