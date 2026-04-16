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
	g.Meta             `orm:"table:sys_user, do:true"`
	Id                 any         // 主键ID
	Type               any         // 用户类型
	Username           any         // 用户名
	Phone              any         // 手机号码
	PhoneVerifiedAt    *gtime.Time // 手机验证时间
	Email              any         // 邮箱
	EmailVerifiedAt    *gtime.Time // 邮箱验证时间
	Password           any         // 密码
	PasswordUpdatedAt  *gtime.Time // 密码最近更新时间
	Realname           any         // 真实姓名
	Avatar             any         // 头像
	Bio                any         // 个人简介
	Gender             any         // 性别
	Status             any         // 状态：0-禁用 1-启用
	ActivatedAt        *gtime.Time // 账号激活时间
	ActivationRequired any         // 是否需要激活 0否 1是
	MfaEnabled         any         // 是否启用二次验证 0否 1是
	LastLoginAt        *gtime.Time // 最近登录时间
	LastLoginMethod    any         // 最近登录方式
	RegisterSource     any         // 注册来源
	CreatedAt          *gtime.Time // 创建时间
	UpdatedAt          *gtime.Time // 更新时间
	Desc               any         // 描述
	Remark             any         // 备注
}
