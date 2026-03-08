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
	Id          string      `json:"id"          orm:"id"            description:"主键ID"`
	UserId      string      `json:"userId"      orm:"user_id"       description:"用户ID"`
	Provider    string      `json:"provider"    orm:"provider"      description:"提供商(wechat等)"`
	OpenId      string      `json:"openId"      orm:"open_id"       description:"开放ID"`
	UnionId     string      `json:"unionId"     orm:"union_id"      description:"联合ID(微信等提供商需要)"`
	Nickname    string      `json:"nickname"    orm:"nickname"      description:"用户昵称"`
	Avatar      string      `json:"avatar"      orm:"avatar"        description:"头像地址"`
	RawUserInfo *gjson.Json `json:"rawUserInfo" orm:"raw_user_info" description:"原始用户信息数据"`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"    description:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"    description:"更新时间"`
}
