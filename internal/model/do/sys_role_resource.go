// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRoleResource is the golang structure of table sys_role_resource for DAO operations like Where/Data.
type SysRoleResource struct {
	g.Meta       `orm:"table:sys_role_resource, do:true"`
	Id           any         // 主键ID
	RoleId       any         // 角色ID
	RoleCode     any         // 角色编码（冗余字段，便于查询）
	ResourceCode any         // 权限码
	Condition    *gjson.Json // 条件表达式（JSON格式，可选）
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
}
