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
	GroupCode    any         // 配置分组
	Name         any         // 字段名称
	Type         any         // 值类型
	FieldPath    any         // 字段路径
	Value        *string     // 当前值，NULL表示回退默认值
	Sort         any         // 排序
	Desc         any         // 描述
	Remark       any         // 备注
	Status       any         // 状态：0-禁用 1-启用
	IsSecret     any         // 是否敏感字段
	DefaultValue any         // 默认值
	CreatedAt    *gtime.Time // 创建时间
	CreatedBy    any         // 创建人ID
	UpdatedAt    *gtime.Time // 更新时间
	UpdatedBy    any         // 更新人ID
}
