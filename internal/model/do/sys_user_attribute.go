// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserAttribute is the golang structure of table sys_user_attribute for DAO operations like Where/Data.
type SysUserAttribute struct {
	g.Meta              `orm:"table:sys_user_attribute, do:true"`
	Id                  any         // 标识
	UserId              any         // 用户ID
	AttrGroup           any         // 属性分组(如: teacher,custom)
	AttrKey             any         // 属性键
	AttrValue           any         // 属性值
	AttrType            any         // 值类型(string/int/float/bool/json/encrypted)
	Description         any         // 属性描述
	SelfServiceEditable any         // 是否允许用户自助编辑
	Sort                any         // 排序
	CreatedAt           *gtime.Time // 创建时间
	UpdatedAt           *gtime.Time // 更新时间
	Remark              any         // 备注
	CreatedBy           any         // 创建人
	UpdatedBy           any         // 更新人
}
