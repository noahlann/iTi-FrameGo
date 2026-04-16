// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysResources is the golang structure for table sys_resources.
type SysResources struct {
	Id        string      `json:"id"        orm:"id"         description:"主键ID"`
	Code      string      `json:"code"      orm:"code"       description:"权限码，格式：{模块}:{资源}:{操作}"`
	Module    string      `json:"module"    orm:"module"     description:"模块名称（如：system）"`
	Resource  string      `json:"resource"  orm:"resource"   description:"资源名称（如：user）"`
	Action    string      `json:"action"    orm:"action"     description:"操作名称（如：list, create, update, delete）"`
	MatchType string      `json:"matchType" orm:"match_type" description:"匹配类型：api/action"`
	Path      string      `json:"path"      orm:"path"       description:"路由路径"`
	Method    string      `json:"method"    orm:"method"     description:"HTTP方法"`
	Summary   string      `json:"summary"   orm:"summary"    description:"接口描述"`
	Tags      string      `json:"tags"      orm:"tags"       description:"标签"`
	Status    int         `json:"status"    orm:"status"     description:"状态：1-启用，0-禁用"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`
	Source    string      `json:"source"    orm:"source"     description:"来源：api-接口自动收集，manual-手动维护"`
}
