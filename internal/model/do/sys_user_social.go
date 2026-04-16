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
	g.Meta       `orm:"table:sys_user_social, do:true"`
	Id           any         // 主键ID
	UserId       any         // 用户ID
	ProviderKey  any         // 提供商标识
	ProviderType any         // 提供商类型 oauth2/miniapp/platform
	AppId        any         // 应用标识
	Subject      any         // 稳定主体标识
	OpenId       any         // 开放ID
	UnionId      any         // 联合ID
	Nickname     any         // 用户昵称
	Avatar       any         // 头像地址
	ProfileJson  *gjson.Json // 归一化用户信息
	ClaimsJson   *gjson.Json // 已验证声明
	BoundAt      *gtime.Time // 绑定时间
	LastLoginAt  *gtime.Time // 最近登录时间
	Status       any         // 状态 0禁用 1启用
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
}
