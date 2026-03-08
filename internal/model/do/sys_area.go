// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysArea is the golang structure of table sys_area for DAO operations like Where/Data.
type SysArea struct {
	g.Meta    `orm:"table:sys_area, do:true"`
	Id        any         // 省市区ID
	Title     any         // 标题
	Pinyin    any         // 拼音
	Lng       any         // 经度
	Lat       any         // 纬度
	Pid       any         // 父ID
	Level     any         // 关系树等级
	Tree      any         // 关系树递归
	Sort      any         // 排序
	Status    any         // 状态：0-禁用 1-启用
	CreatedAt *gtime.Time // 创建时间
	CreatedBy any         // 创建人ID
	UpdatedAt *gtime.Time // 更新时间
	UpdatedBy any         // 更新人ID
}
