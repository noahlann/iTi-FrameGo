// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysResources is the golang structure of table sys_resources for DAO operations like Where/Data.
type SysResources struct {
	g.Meta    `orm:"table:sys_resources, do:true"`
	Id        any         // 主键ID
	Code      any         // 权限码，格式：{模块}:{资源}:{操作}
	Module    any         // 模块名称（如：system）
	Resource  any         // 资源名称（如：user）
	Action    any         // 操作名称（如：list, create, update, delete）
	MatchType any         // 匹配类型：api/action
	Path      any         // 路由路径
	Method    any         // HTTP方法
	Summary   any         // 接口描述
	Tags      any         // 标签
	Status    any         // 状态：1-启用，0-禁用
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
	Source    any         // 来源：api-接口自动收集，manual-手动维护
}
