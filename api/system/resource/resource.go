package resource

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 资源列表 ==========

type ListReq struct {
	g.Meta `path:"/resource/list" method:"get" tags:"Sys-Resource" perm:"system.resource.list" summary:"查询资源列表"`
	systemdto.ResourceQueryInp
}

type ListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.ResourceListModel
}

// ========== 资源分页 ==========

type PageReq struct {
	g.Meta `path:"/resource/page" method:"get" tags:"Sys-Resource" perm:"system.resource.list" summary:"分页查询资源列表"`
	systemdto.ResourceQueryInp
}

type PageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.ResourceListModel
	basedto.PageRes
}

// ========== 资源详情 ==========

type DetailReq struct {
	g.Meta `path:"/resource/{id}" method:"get" tags:"Sys-Resource" perm:"system.resource.info" summary:"查询资源详情"`
	Id     string `json:"id" p:"id" v:"required" dc:"资源ID"`
}

type DetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.ResourceDetailModel
}

// ========== 创建资源 ==========

type CreateReq struct {
	g.Meta `path:"/resource" method:"post" tags:"Sys-Resource" perm:"system.resource.add" summary:"创建资源"`
	systemdto.ResourceCreateInp
}

type CreateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新资源 ==========

type UpdateReq struct {
	g.Meta `path:"/resource/{id}" method:"put" tags:"Sys-Resource" perm:"system.resource.update" summary:"更新资源"`
	systemdto.ResourceUpdateInp
}

type UpdateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 删除资源 ==========

type DeleteReq struct {
	g.Meta `path:"/resource" method:"delete" tags:"Sys-Resource" perm:"system.resource.delete" summary:"删除资源"`
	basedto.IdsInp
}

type DeleteRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 资源分组 ==========

type GroupReq struct {
	g.Meta `path:"/resource/group" method:"get" tags:"Sys-Resource" perm:"system.resource.list" summary:"获取资源分组列表"`
}

type GroupRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.ResourceGroupModel `json:"list" dc:"资源分组列表"`
}

// ========== 更新资源状态 ==========

type StatusReq struct {
	g.Meta `path:"/resource/status" method:"put" tags:"Sys-Resource" perm:"system.resource.update" summary:"更新资源状态"`
	systemdto.ResourceStatusInp
}

type StatusRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 检查资源编码 ==========

type CheckCodeReq struct {
	g.Meta `path:"/resource/check-code" method:"get" tags:"Sys-Resource" summary:"检查资源编码是否重复"`
	systemdto.ResourceCheckCodeInp
}

type CheckCodeRes struct {
	g.Meta `mime:"application/json"`
}
