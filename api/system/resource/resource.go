package resource

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 资源列表 ==========

type ListReq struct {
	g.Meta `path:"/list" method:"get" tags:"Sys-Resource" perm:"system.resource.list" summary:"查询资源列表"`
	*systemdto.ResourceQueryInp
}

type ListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.ResourceListModel
}

// ========== 资源分页 ==========

type PageReq struct {
	g.Meta `path:"/page" method:"get" tags:"Sys-Resource" perm:"system.resource.list" summary:"分页查询资源列表"`
	*systemdto.ResourceQueryInp
}

type PageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.ResourceListModel
	basedto.PageRes
}

// ========== 资源详情 ==========

type DetailReq struct {
	g.Meta `path:"/{id}" method:"get" tags:"Sys-Resource" perm:"system.resource.info" summary:"查询资源详情"`
	Id     string `json:"id" v:"required" dc:"资源ID"`
}

type DetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.ResourceDetailModel
}

// ========== 创建资源 ==========

type CreateReq struct {
	g.Meta `path:"/" method:"post" tags:"Sys-Resource" perm:"system.resource.add" summary:"创建资源"`
	*systemdto.ResourceCreateInp
}

type CreateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新资源 ==========

type UpdateReq struct {
	g.Meta `path:"/{id}" method:"put" tags:"Sys-Resource" perm:"system.resource.update" summary:"更新资源"`
	*systemdto.ResourceUpdateInp
}

type UpdateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 删除资源 ==========

type DeleteReq struct {
	g.Meta `path:"/" method:"delete" tags:"Sys-Resource" perm:"system.resource.delete" summary:"删除资源"`
	*basedto.IdsInp
}

type DeleteRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 同步资源 ==========

type SyncReq struct {
	g.Meta `path:"/sync" method:"post" tags:"Sys-Resource" perm:"system.resource.sync" summary:"同步资源（从路由自动收集）"`
	*systemdto.ResourceSyncInp
}

type SyncRes struct {
	g.Meta      `mime:"application/json"`
	AddedCount  int `json:"addedCount" dc:"新增数量"`
	UpdateCount int `json:"updateCount" dc:"更新数量"`
}

// ========== 资源分组 ==========

type GroupReq struct {
	g.Meta `path:"/group" method:"get" tags:"Sys-Resource" perm:"system.resource.list" summary:"获取资源分组列表"`
}

type GroupRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.ResourceGroupModel `json:"list" dc:"资源分组列表"`
}

// ========== 更新资源状态 ==========

type StatusReq struct {
	g.Meta `path:"/status" method:"put" tags:"Sys-Resource" perm:"system.resource.update" summary:"更新资源状态"`
	*systemdto.ResourceStatusInp
}

type StatusRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 检查资源编码 ==========

type CheckCodeReq struct {
	g.Meta `path:"/check-code" method:"get" tags:"Sys-Resource" summary:"检查资源编码是否重复"`
	*systemdto.ResourceCheckCodeInp
}

type CheckCodeRes struct {
	g.Meta `mime:"application/json"`
}

