// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserAttribute is the golang structure for table sys_user_attribute.
type SysUserAttribute struct {
	Id                  string      `json:"id"                  orm:"id"                    description:"标识"`
	UserId              string      `json:"userId"              orm:"user_id"               description:"用户ID"`
	AttrGroup           string      `json:"attrGroup"           orm:"attr_group"            description:"属性分组(如: teacher,custom)"`
	AttrKey             string      `json:"attrKey"             orm:"attr_key"              description:"属性键"`
	AttrValue           string      `json:"attrValue"           orm:"attr_value"            description:"属性值"`
	AttrType            string      `json:"attrType"            orm:"attr_type"             description:"值类型(string/int/float/bool/json/encrypted)"`
	Description         string      `json:"description"         orm:"description"           description:"属性描述"`
	SelfServiceEditable int         `json:"selfServiceEditable" orm:"self_service_editable" description:"是否允许用户自助编辑"`
	Sort                int         `json:"sort"                orm:"sort"                  description:"排序"`
	CreatedAt           *gtime.Time `json:"createdAt"           orm:"created_at"            description:"创建时间"`
	UpdatedAt           *gtime.Time `json:"updatedAt"           orm:"updated_at"            description:"更新时间"`
	Remark              string      `json:"remark"              orm:"remark"                description:"备注"`
	CreatedBy           string      `json:"createdBy"           orm:"created_by"            description:"创建人"`
	UpdatedBy           string      `json:"updatedBy"           orm:"updated_by"            description:"更新人"`
}
