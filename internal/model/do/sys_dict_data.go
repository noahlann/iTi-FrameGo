// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDictData is the golang structure of table sys_dict_data for DAO operations like Where/Data.
type SysDictData struct {
	g.Meta    `orm:"table:sys_dict_data, do:true"`
	Id        any         // 主键ID
	TypeCode  any         // 类型编码
	Label     any         // 标签
	I18NKey   any         // 多语言key
	Value     any         // 值
	ValueType any         // 键值数据类型：string,int,uint,bool,datetime,date
	ListClass any         // 回显样式
	IsDefault any         // 是否为系统默认
	Desc      any         // 描述
	Sort      any         // 排序
	Status    any         // 状态：0-禁用 1-启用
	CreatedAt *gtime.Time // 创建时间
	CreatedBy any         // 创建人ID
	UpdatedAt *gtime.Time // 更新时间
	UpdatedBy any         // 更新人ID
}
