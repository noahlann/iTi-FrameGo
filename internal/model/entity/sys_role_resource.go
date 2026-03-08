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
	Id           string      `json:"id"           orm:"id"            description:"主键ID"`
	RoleId       string      `json:"roleId"       orm:"role_id"       description:"角色ID"`
	RoleCode     string      `json:"roleCode"     orm:"role_code"     description:"角色编码（冗余字段，便于查询）"`
	ResourceCode string      `json:"resourceCode" orm:"resource_code" description:"权限码"`
	Condition    *gjson.Json `json:"condition"    orm:"condition"     description:"条件表达式（JSON格式，可选）"`
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`
}
