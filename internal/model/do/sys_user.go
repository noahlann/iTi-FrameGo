// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUser is the golang structure of table sys_user for DAO operations like Where/Data.
type SysUser struct {
	g.Meta    `orm:"table:sys_user, do:true"`
	Id        any         // 主键ID
	Type      any         // 用户类型
	Username  any         // 用户名
	Phone     any         // 手机号码
	Email     any         // 邮箱
	Password  any         // 密码
	Realname  any         // 真实姓名
	Avatar    any         // 头像
	Gender    any         // 性别
	Status    any         // 状态：0-禁用 1-启用
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Desc      any         // 描述
	Remark    any         // 备注
}
