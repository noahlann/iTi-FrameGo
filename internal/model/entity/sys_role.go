// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRole is the golang structure for table sys_role.
type SysRole struct {
	Id             string      `json:"id"             orm:"id"               description:"主键ID"`
	ParentId       string      `json:"parentId"       orm:"parent_id"        description:"父角色ID"`
	Level          int         `json:"level"          orm:"level"            description:"层级（1-N）"`
	Path           string      `json:"path"           orm:"path"             description:"路径（/id1/id2/id3/）"`
	Ancestors      string      `json:"ancestors"      orm:"ancestors"        description:"祖先ID列表（id1,id2,id3）"`
	Name           string      `json:"name"           orm:"name"             description:"角色名称"`
	Code           string      `json:"code"           orm:"code"             description:"角色编码"`
	DataScope      string      `json:"dataScope"      orm:"data_scope"       description:"数据范围"`
	DataScopeValue *gjson.Json `json:"dataScopeValue" orm:"data_scope_value" description:"数据范围扩展配置"`
	Desc           string      `json:"desc"           orm:"desc"             description:"角色描述"`
	Remark         string      `json:"remark"         orm:"remark"           description:"备注"`
	Sort           int         `json:"sort"           orm:"sort"             description:"排序"`
	Status         int         `json:"status"         orm:"status"           description:"状态：0-禁用 1-启用"`
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"       description:"创建时间"`
	CreatedBy      string      `json:"createdBy"      orm:"created_by"       description:"创建人ID"`
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"       description:"更新时间"`
	UpdatedBy      string      `json:"updatedBy"      orm:"updated_by"       description:"更新人ID"`
}
