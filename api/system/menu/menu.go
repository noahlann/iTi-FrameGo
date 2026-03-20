package menu

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 菜单列表 ==========

type ListReq struct {
	g.Meta `path:"/menu/list" method:"get" tags:"Sys-Menu" perm:"system.menu.list" summary:"查询菜单列表"`
	systemdto.MenuQueryInp
}

type ListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.MenuListModel
}

// ========== 菜单分页 ==========

type PageReq struct {
	g.Meta `path:"/menu/page" method:"get" tags:"Sys-Menu" perm:"system.menu.list" summary:"分页查询菜单列表"`
	systemdto.MenuQueryInp
}

type PageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.MenuListModel
	basedto.PageRes
}

// ========== 菜单详情 ==========

type DetailReq struct {
	g.Meta `path:"/menu/{id}" method:"get" tags:"Sys-Menu" perm:"system.menu.info" summary:"查询菜单详情"`
	Id     string `json:"id" p:"id" dc:"菜单ID"`
}

type DetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.MenuDetailModel
}

// ========== 创建菜单 ==========

type CreateReq struct {
	g.Meta `path:"/menu" method:"post" tags:"Sys-Menu" perm:"system.menu.add" summary:"创建菜单"`
	systemdto.MenuCreateInp
}

type CreateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新菜单 ==========

type UpdateReq struct {
	g.Meta `path:"/menu/{id}" method:"put" tags:"Sys-Menu" perm:"system.menu.update" summary:"更新菜单"`
	systemdto.MenuUpdateInp
}

type UpdateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 删除菜单 ==========

type DeleteReq struct {
	g.Meta `path:"/menu" method:"delete" tags:"Sys-Menu" perm:"system.menu.delete" summary:"删除菜单"`
	basedto.IdsInp
}

type DeleteRes struct {
	g.Meta `mime:"application/json"`
}

type DeleteByIdReq struct {
	g.Meta `path:"/menu/{id}" method:"delete" tags:"Sys-Menu" perm:"system.menu.delete" summary:"删除单个菜单"`
	Id     string `json:"id" p:"id" dc:"菜单ID"`
}

type DeleteByIdRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 菜单树 ==========

type TreeReq struct {
	g.Meta `path:"/menu/tree" method:"get" tags:"Sys-Menu" perm:"system.menu.list" summary:"获取菜单树"`
	Pid    string `json:"pid" dc:"父菜单ID（为空则获取全部）"`
}

type TreeRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.MenuTreeNode `json:"list" dc:"菜单树"`
}

// ========== 用户菜单树 ==========

type UserMenuTreeReq struct {
	g.Meta `path:"/menu/user-menu-tree" method:"get" tags:"Sys-Menu" summary:"获取用户菜单树"`
	systemdto.UserMenuTreeInp
}

type UserMenuTreeRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.MenuTreeNode `json:"list" dc:"用户菜单树"`
}

// ========== 更新菜单状态 ==========

type StatusReq struct {
	g.Meta `path:"/menu/status" method:"put" tags:"Sys-Menu" perm:"system.menu.update" summary:"更新菜单状态"`
	systemdto.MenuStatusInp
}

type StatusRes struct {
	g.Meta `mime:"application/json"`
}

type CheckReq struct {
	g.Meta `path:"/menu/check" method:"get" tags:"Sys-Menu" summary:"检查菜单名称或路径是否重复"`
	systemdto.MenuCheckDuplicatedInp
}

type CheckRes struct {
	g.Meta `mime:"application/json"`
	Exists bool `json:"exists" dc:"是否已存在"`
}
