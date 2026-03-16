// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// NosShare is the golang structure of table nos_share for DAO operations like Where/Data.
type NosShare struct {
	g.Meta        `orm:"table:nos_share, do:true"`
	Id            any         // 主键ID
	ShareCode     any         // 分享码
	ShareType     any         // 分享类型 external/internal/public
	PasswordHash  any         // 提取码哈希(空=无密码)
	ExpiresAt     *gtime.Time // 过期时间
	Permanent     any         // 是否永久 0否 1是
	MaxAccess     any         // 最大访问次数(0不限)
	CurrentAccess any         // 当前访问次数
	AllowDownload any         // 是否允许下载 0否 1是
	Status        any         // 状态 0禁用 1启用
	CreatedBy     any         // 创建人ID
	CreatedAt     *gtime.Time // 创建时间
	UpdatedBy     any         // 更新人ID
	UpdatedAt     *gtime.Time // 更新时间
}
