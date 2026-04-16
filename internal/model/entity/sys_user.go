// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUser is the golang structure for table sys_user.
type SysUser struct {
	Id                 string      `json:"id"                 orm:"id"                  description:"主键ID"`
	Type               string      `json:"type"               orm:"type"                description:"用户类型"`
	Username           string      `json:"username"           orm:"username"            description:"用户名"`
	Phone              string      `json:"phone"              orm:"phone"               description:"手机号码"`
	PhoneVerifiedAt    *gtime.Time `json:"phoneVerifiedAt"    orm:"phone_verified_at"   description:"手机验证时间"`
	Email              string      `json:"email"              orm:"email"               description:"邮箱"`
	EmailVerifiedAt    *gtime.Time `json:"emailVerifiedAt"    orm:"email_verified_at"   description:"邮箱验证时间"`
	Password           string      `json:"password"           orm:"password"            description:"密码"`
	PasswordUpdatedAt  *gtime.Time `json:"passwordUpdatedAt"  orm:"password_updated_at" description:"密码最近更新时间"`
	Realname           string      `json:"realname"           orm:"realname"            description:"真实姓名"`
	Avatar             string      `json:"avatar"             orm:"avatar"              description:"头像"`
	Bio                string      `json:"bio"                orm:"bio"                 description:"个人简介"`
	Gender             string      `json:"gender"             orm:"gender"              description:"性别"`
	Status             int         `json:"status"             orm:"status"              description:"状态：0-禁用 1-启用"`
	ActivatedAt        *gtime.Time `json:"activatedAt"        orm:"activated_at"        description:"账号激活时间"`
	ActivationRequired int         `json:"activationRequired" orm:"activation_required" description:"是否需要激活 0否 1是"`
	MfaEnabled         int         `json:"mfaEnabled"         orm:"mfa_enabled"         description:"是否启用二次验证 0否 1是"`
	LastLoginAt        *gtime.Time `json:"lastLoginAt"        orm:"last_login_at"       description:"最近登录时间"`
	LastLoginMethod    string      `json:"lastLoginMethod"    orm:"last_login_method"   description:"最近登录方式"`
	RegisterSource     string      `json:"registerSource"     orm:"register_source"     description:"注册来源"`
	CreatedAt          *gtime.Time `json:"createdAt"          orm:"created_at"          description:"创建时间"`
	UpdatedAt          *gtime.Time `json:"updatedAt"          orm:"updated_at"          description:"更新时间"`
	Desc               string      `json:"desc"               orm:"desc"                description:"描述"`
	Remark             string      `json:"remark"             orm:"remark"              description:"备注"`
}
