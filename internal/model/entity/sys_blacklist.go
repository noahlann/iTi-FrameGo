// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysBlacklist is the golang structure for table sys_blacklist.
type SysBlacklist struct {
	Id        string      `json:"id"        orm:"id"         description:"黑名单ID"`
	Ip        string      `json:"ip"        orm:"ip"         description:"IP地址"`
	Desc      string      `json:"desc"      orm:"desc"       description:"描述"`
	Status    int         `json:"status"    orm:"status"     description:"状态：0-禁用 1-启用"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人ID"`
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"更新人ID"`
}
