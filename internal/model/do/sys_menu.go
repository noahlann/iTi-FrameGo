// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysMenu is the golang structure of table sys_menu for DAO operations like Where/Data.
type SysMenu struct {
	g.Meta    `orm:"table:sys_menu, do:true"`
	Id        any         // 主键ID
	Pid       any         // 父级ID
	Name      any         // 菜单名称
	Type      any         // 菜单类型
	Path      any         // 路径
	Component any         // 组件
	Redirect  any         // 跳转
	AuthCode  any         // 权限编码
	Sort      any         // 排序
	Metadata  *gjson.Json // 元数据
	Status    any         // 状态：0-禁用 1-启用
	CreatedAt *gtime.Time // 创建时间
	CreatedBy any         // 创建人ID
	UpdatedAt *gtime.Time // 更新时间
	UpdatedBy any         // 更新人ID
	Remark    any         // 备注
}
