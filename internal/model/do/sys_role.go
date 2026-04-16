// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRole is the golang structure of table sys_role for DAO operations like Where/Data.
type SysRole struct {
	g.Meta         `orm:"table:sys_role, do:true"`
	Id             any         // 主键ID
	ParentId       any         // 父角色ID
	Level          any         // 层级（1-N）
	Path           any         // 路径（/id1/id2/id3/）
	Ancestors      any         // 祖先ID列表（id1,id2,id3）
	Name           any         // 角色名称
	Code           any         // 角色编码
	DataScope      any         // 数据范围
	DataScopeValue *gjson.Json // 数据范围扩展配置
	Desc           any         // 角色描述
	Remark         any         // 备注
	Sort           any         // 排序
	Status         any         // 状态：0-禁用 1-启用
	CreatedAt      *gtime.Time // 创建时间
	CreatedBy      any         // 创建人ID
	UpdatedAt      *gtime.Time // 更新时间
	UpdatedBy      any         // 更新人ID
}
