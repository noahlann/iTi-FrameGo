// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserSocial is the golang structure for table sys_user_social.
type SysUserSocial struct {
	Id           string      `json:"id"           orm:"id"            description:"主键ID"`
	UserId       string      `json:"userId"       orm:"user_id"       description:"用户ID"`
	ProviderKey  string      `json:"providerKey"  orm:"provider_key"  description:"提供商标识"`
	ProviderType string      `json:"providerType" orm:"provider_type" description:"提供商类型 oauth2/miniapp/platform"`
	AppId        string      `json:"appId"        orm:"app_id"        description:"应用标识"`
	Subject      string      `json:"subject"      orm:"subject"       description:"稳定主体标识"`
	OpenId       string      `json:"openId"       orm:"open_id"       description:"开放ID"`
	UnionId      string      `json:"unionId"      orm:"union_id"      description:"联合ID"`
	Nickname     string      `json:"nickname"     orm:"nickname"      description:"用户昵称"`
	Avatar       string      `json:"avatar"       orm:"avatar"        description:"头像地址"`
	ProfileJson  *gjson.Json `json:"profileJson"  orm:"profile_json"  description:"归一化用户信息"`
	ClaimsJson   *gjson.Json `json:"claimsJson"   orm:"claims_json"   description:"已验证声明"`
	BoundAt      *gtime.Time `json:"boundAt"      orm:"bound_at"      description:"绑定时间"`
	LastLoginAt  *gtime.Time `json:"lastLoginAt"  orm:"last_login_at" description:"最近登录时间"`
	Status       int         `json:"status"       orm:"status"        description:"状态 0禁用 1启用"`
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`
}
