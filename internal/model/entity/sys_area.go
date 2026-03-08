// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysArea is the golang structure for table sys_area.
type SysArea struct {
	Id        int64       `json:"id"        orm:"id"         description:"省市区ID"`
	Title     string      `json:"title"     orm:"title"      description:"标题"`
	Pinyin    string      `json:"pinyin"    orm:"pinyin"     description:"拼音"`
	Lng       string      `json:"lng"       orm:"lng"        description:"经度"`
	Lat       string      `json:"lat"       orm:"lat"        description:"纬度"`
	Pid       int64       `json:"pid"       orm:"pid"        description:"父ID"`
	Level     int         `json:"level"     orm:"level"      description:"关系树等级"`
	Tree      string      `json:"tree"      orm:"tree"       description:"关系树递归"`
	Sort      int         `json:"sort"      orm:"sort"       description:"排序"`
	Status    int         `json:"status"    orm:"status"     description:"状态：0-禁用 1-启用"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人ID"`
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"更新人ID"`
}
