// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUser is the golang structure for table sys_user.
type SysUser struct {
	Id        string      `json:"id"        orm:"id"         description:"主键ID"`
	Type      string      `json:"type"      orm:"type"       description:"用户类型"`
	Username  string      `json:"username"  orm:"username"   description:"用户名"`
	Phone     string      `json:"phone"     orm:"phone"      description:"手机号码"`
	Email     string      `json:"email"     orm:"email"      description:"邮箱"`
	Password  string      `json:"password"  orm:"password"   description:"密码"`
	Realname  string      `json:"realname"  orm:"realname"   description:"真实姓名"`
	Avatar    string      `json:"avatar"    orm:"avatar"     description:"头像"`
	Gender    string      `json:"gender"    orm:"gender"     description:"性别"`
	Status    int         `json:"status"    orm:"status"     description:"状态：0-禁用 1-启用"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`
	Desc      string      `json:"desc"      orm:"desc"       description:"描述"`
	Remark    string      `json:"remark"    orm:"remark"     description:"备注"`
}
