// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDept is the golang structure of table sys_dept for DAO operations like Where/Data.
type SysDept struct {
	g.Meta    `orm:"table:sys_dept, do:true"`
	Id        any         // 主键ID
	Pid       any         // 上级部门
	Name      any         // 部门名称
	Desc      any         // 描述
	Sort      any         // 排序
	LeaderId  any         // 负责人ID
	Status    any         // 状态：0-禁用 1-启用
	CreatedAt *gtime.Time // 创建时间
	CreatedBy any         // 创建人ID
	UpdatedAt *gtime.Time // 更新时间
	UpdatedBy any         // 更新人ID
}
