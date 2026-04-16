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
	g.Meta        `orm:"table:sys_role_resource, do:true"`
	Id            any         // 主键ID
	RoleId        any         // 角色ID
	RoleCode      any         // 角色编码（冗余字段，便于查询）
	ResourceCode  any         // 权限码
	Effect        any         // 授权效果：allow/deny
	ConditionExpr any         // CEL条件表达式
	ScopeMode     any         // 数据范围模式
	ScopeValue    *gjson.Json // 数据范围扩展配置
	CreatedAt     *gtime.Time // 创建时间
	UpdatedAt     *gtime.Time // 更新时间
}
