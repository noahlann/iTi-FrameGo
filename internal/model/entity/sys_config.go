// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysConfig is the golang structure for table sys_config.
type SysConfig struct {
	Id           string      `json:"id"           orm:"id"            description:"配置ID"`
	Group        string      `json:"group"        orm:"group"         description:"配置分组"`
	Name         string      `json:"name"         orm:"name"          description:"配置名称"`
	Type         string      `json:"type"         orm:"type"          description:"键值类型:string,int,uint,bool,datetime,date"`
	Key          string      `json:"key"          orm:"key"           description:"参数键名"`
	Value        string      `json:"value"        orm:"value"         description:"参数键值"`
	Sort         int         `json:"sort"         orm:"sort"          description:"排序"`
	Desc         string      `json:"desc"         orm:"desc"          description:"描述"`
	Status       int         `json:"status"       orm:"status"        description:"状态：0-禁用 1-启用"`
	IsDefault    bool        `json:"isDefault"    orm:"is_default"    description:"是否为系统默认"`
	DefaultValue string      `json:"defaultValue" orm:"default_value" description:"默认值"`
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`
	CreatedBy    string      `json:"createdBy"    orm:"created_by"    description:"创建人ID"`
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`
	UpdatedBy    string      `json:"updatedBy"    orm:"updated_by"    description:"更新人ID"`
}
