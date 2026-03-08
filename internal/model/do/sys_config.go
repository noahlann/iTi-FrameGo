// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysConfig is the golang structure of table sys_config for DAO operations like Where/Data.
type SysConfig struct {
	g.Meta       `orm:"table:sys_config, do:true"`
	Id           any         // 配置ID
	Group        any         // 配置分组
	Name         any         // 配置名称
	Type         any         // 键值类型:string,int,uint,bool,datetime,date
	Key          any         // 参数键名
	Value        any         // 参数键值
	Sort         any         // 排序
	Desc         any         // 描述
	Status       any         // 状态：0-禁用 1-启用
	IsDefault    any         // 是否为系统默认
	DefaultValue any         // 默认值
	CreatedAt    *gtime.Time // 创建时间
	CreatedBy    any         // 创建人ID
	UpdatedAt    *gtime.Time // 更新时间
	UpdatedBy    any         // 更新人ID
}
