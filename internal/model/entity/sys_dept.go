// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDept is the golang structure for table sys_dept.
type SysDept struct {
	Id        string      `json:"id"        orm:"id"         description:"主键ID"`
	Pid       string      `json:"pid"       orm:"pid"        description:"上级部门"`
	Name      string      `json:"name"      orm:"name"       description:"部门名称"`
	Desc      string      `json:"desc"      orm:"desc"       description:"描述"`
	Sort      int         `json:"sort"      orm:"sort"       description:"排序"`
	LeaderId  string      `json:"leaderId"  orm:"leader_id"  description:"负责人ID"`
	Status    int         `json:"status"    orm:"status"     description:"状态：0-禁用 1-启用"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人ID"`
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"更新人ID"`
}
