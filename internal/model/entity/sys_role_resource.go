// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRoleResource is the golang structure for table sys_role_resource.
type SysRoleResource struct {
	Id            string      `json:"id"            orm:"id"             description:"主键ID"`
	RoleId        string      `json:"roleId"        orm:"role_id"        description:"角色ID"`
	RoleCode      string      `json:"roleCode"      orm:"role_code"      description:"角色编码（冗余字段，便于查询）"`
	ResourceCode  string      `json:"resourceCode"  orm:"resource_code"  description:"权限码"`
	Effect        string      `json:"effect"        orm:"effect"         description:"授权效果：allow/deny"`
	ConditionExpr string      `json:"conditionExpr" orm:"condition_expr" description:"CEL条件表达式"`
	ScopeMode     string      `json:"scopeMode"     orm:"scope_mode"     description:"数据范围模式"`
	ScopeValue    *gjson.Json `json:"scopeValue"    orm:"scope_value"    description:"数据范围扩展配置"`
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     description:"创建时间"`
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     description:"更新时间"`
}
