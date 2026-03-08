// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserSocial is the golang structure of table sys_user_social for DAO operations like Where/Data.
type SysUserSocial struct {
	g.Meta      `orm:"table:sys_user_social, do:true"`
	Id          any         // 主键ID
	UserId      any         // 用户ID
	Provider    any         // 提供商(wechat等)
	OpenId      any         // 开放ID
	UnionId     any         // 联合ID(微信等提供商需要)
	Nickname    any         // 用户昵称
	Avatar      any         // 头像地址
	RawUserInfo *gjson.Json // 原始用户信息数据
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
}
