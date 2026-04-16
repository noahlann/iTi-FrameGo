package role

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 角色列表 ==========

type ListReq struct {
	g.Meta `path:"/role/list" method:"get" tags:"Sys-Role" perm:"system.role.list" summary:"查询角色列表"`
	systemdto.RoleQueryInp
}

type ListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.RoleListModel
}

// ========== 角色分页 ==========

type PageReq struct {
	g.Meta `path:"/role/page" method:"get" tags:"Sys-Role" perm:"system.role.list" summary:"分页查询角色列表"`
	systemdto.RoleQueryInp
}

type PageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.RoleListModel
	basedto.PageRes
}

// ========== 角色详情 ==========

type DetailReq struct {
	g.Meta `path:"/role/{id}" method:"get" tags:"Sys-Role" perm:"system.role.info" summary:"查询角色详情"`
	Id     string `json:"id" p:"id" dc:"角色ID"`
}

type DetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.RoleDetailModel
}

// ========== 角色授权详情 ==========

type AuthorizationDetailReq struct {
	g.Meta `path:"/role/{id}/authorization" method:"get" tags:"Sys-Role" perm:"system.role.grant" summary:"查询角色授权详情"`
	Id     string `json:"id" p:"id" dc:"角色ID"`
}

type AuthorizationDetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.RoleAuthorizationDetailModel
}

// ========== 创建角色 ==========

type CreateReq struct {
	g.Meta `path:"/role" method:"post" tags:"Sys-Role" perm:"system.role.add" summary:"创建角色"`
	systemdto.RoleCreateInp
}

type CreateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新角色 ==========

type UpdateReq struct {
	g.Meta `path:"/role/{id}" method:"put" tags:"Sys-Role" perm:"system.role.update" summary:"更新角色"`
	systemdto.RoleUpdateInp
}

type UpdateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新角色菜单授权 ==========

type UpdateMenusReq struct {
	g.Meta `path:"/role/{id}/menus" method:"put" tags:"Sys-Role" perm:"system.role.grant" summary:"更新角色菜单授权"`
	systemdto.RoleMenusUpdateInp
}

type UpdateMenusRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新角色数据范围 ==========

type UpdateDataScopeReq struct {
	g.Meta `path:"/role/{id}/data-scope" method:"put" tags:"Sys-Role" perm:"system.role.grant" summary:"更新角色数据范围"`
	systemdto.RoleDataScopeUpdateInp
}

type UpdateDataScopeRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新角色资源授权 ==========

type UpdateResourceGrantsReq struct {
	g.Meta `path:"/role/{id}/resource-grants" method:"put" tags:"Sys-Role" perm:"system.role.grant" summary:"更新角色资源授权"`
	systemdto.RoleResourceGrantsUpdateInp
}

type UpdateResourceGrantsRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 删除角色 ==========

type DeleteReq struct {
	g.Meta `path:"/role" method:"delete" tags:"Sys-Role" perm:"system.role.delete" summary:"删除角色"`
	basedto.IdsInp
}

type DeleteRes struct {
	g.Meta `mime:"application/json"`
}

type DeleteByIdReq struct {
	g.Meta `path:"/role/{id}" method:"delete" tags:"Sys-Role" perm:"system.role.delete" summary:"删除单个角色"`
	Id     string `json:"id" p:"id" dc:"角色ID"`
}

type DeleteByIdRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 角色树 ==========

type TreeReq struct {
	g.Meta   `path:"/role/tree" method:"get" tags:"Sys-Role" perm:"system.role.list" summary:"获取角色树"`
	ParentId string `json:"parentId" dc:"父角色ID（为空则获取全部）"`
}

type TreeRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.RoleTreeNode `json:"list" dc:"角色树"`
}

// ========== 更新角色状态 ==========

type StatusReq struct {
	g.Meta `path:"/role/status" method:"put" tags:"Sys-Role" perm:"system.role.update" summary:"更新角色状态"`
	systemdto.RoleStatusInp
}

type StatusRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 检查角色编码 ==========

type CheckCodeReq struct {
	g.Meta `path:"/role/check-code" method:"get" tags:"Sys-Role" summary:"检查角色编码是否重复"`
	systemdto.RoleCheckCodeInp
}

type CheckCodeRes struct {
	g.Meta `mime:"application/json"`
}
