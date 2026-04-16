// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDictData is the golang structure for table sys_dict_data.
type SysDictData struct {
	Id        string      `json:"id"        orm:"id"         description:"主键ID"`
	TypeCode  string      `json:"typeCode"  orm:"type_code"  description:"类型编码"`
	Label     string      `json:"label"     orm:"label"      description:"标签"`
	I18NKey   string      `json:"i18NKey"   orm:"i18n_key"   description:"多语言key"`
	Value     string      `json:"value"     orm:"value"      description:"值"`
	ValueType string      `json:"valueType" orm:"value_type" description:"键值数据类型：string,int,uint,bool,datetime,date"`
	ListClass string      `json:"listClass" orm:"list_class" description:"回显样式"`
	IsDefault bool        `json:"isDefault" orm:"is_default" description:"是否为系统默认"`
	Desc      string      `json:"desc"      orm:"desc"       description:"描述"`
	Sort      int         `json:"sort"      orm:"sort"       description:"排序"`
	Status    int         `json:"status"    orm:"status"     description:"状态：0-禁用 1-启用"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`
	CreatedBy string      `json:"createdBy" orm:"created_by" description:"创建人ID"`
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`
	UpdatedBy string      `json:"updatedBy" orm:"updated_by" description:"更新人ID"`
}
