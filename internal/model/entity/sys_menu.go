// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysMenu is the golang structure for table sys_menu.
type SysMenu struct {
	Id        string      `json:"id"        orm:"id"         description:"主键ID"`
	Pid       string      `json:"pid"       orm:"pid"        description:"父级ID"`
	Name      string      `json:"name"      orm:"name"       description:"菜单名称"`
	Type      string      `json:"type"      orm:"type"       description:"菜单类型"`
	Path      string      `json:"path"      orm:"path"       description:"路径"`
	Component string      `json:"component" orm:"component"  description:"组件"`
	Redirect  string      `json:"redirect"  orm:"redirect"   description:"跳转"`
	AuthCode  string      `json:"authCode"  orm:"auth_code"  description:"权限编码"`
	Sort      int         `json:"sort"      orm:"sort"       description:"排序"`
	Metadata  *gjson.Json `json:"metadata"  orm:"metadata"   description:"元数据"`
	Status    int         `json:"status"    orm:"status"     description:"状态：0-禁用 1-启用"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人ID"`
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"更新人ID"`
	Remark    string      `json:"remark"    orm:"remark"     description:"备注"`
}
