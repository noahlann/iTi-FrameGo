// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysBlacklist is the golang structure of table sys_blacklist for DAO operations like Where/Data.
type SysBlacklist struct {
	g.Meta    `orm:"table:sys_blacklist, do:true"`
	Id        any         // 黑名单ID
	Ip        any         // IP地址
	Desc      any         // 描述
	Status    any         // 状态：0-禁用 1-启用
	CreatedAt *gtime.Time // 创建时间
	CreatedBy any         // 创建人ID
	UpdatedAt *gtime.Time // 更新时间
	UpdatedBy any         // 更新人ID
}
