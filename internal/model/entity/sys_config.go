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
	GroupCode    string      `json:"groupCode"    orm:"group_code"    description:"配置分组"`
	Name         string      `json:"name"         orm:"name"          description:"字段名称"`
	Type         string      `json:"type"         orm:"type"          description:"值类型"`
	FieldPath    string      `json:"fieldPath"    orm:"field_path"    description:"字段路径"`
	Value        *string     `json:"value"        orm:"value"         description:"当前值，NULL表示回退默认值"`
	Sort         int         `json:"sort"         orm:"sort"          description:"排序"`
	Desc         string      `json:"desc"         orm:"desc"          description:"描述"`
	Remark       string      `json:"remark"       orm:"remark"        description:"备注"`
	Status       int         `json:"status"       orm:"status"        description:"状态：0-禁用 1-启用"`
	IsSecret     int         `json:"isSecret"     orm:"is_secret"     description:"是否敏感字段"`
	DefaultValue string      `json:"defaultValue" orm:"default_value" description:"默认值"`
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`
	CreatedBy    string      `json:"createdBy"    orm:"created_by"    description:"创建人ID"`
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`
	UpdatedBy    string      `json:"updatedBy"    orm:"updated_by"    description:"更新人ID"`
}
