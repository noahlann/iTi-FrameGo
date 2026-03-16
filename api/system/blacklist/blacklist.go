package blacklist

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 黑名单列表 ==========

type ListReq struct {
	g.Meta `path:"/blacklist/list" method:"get" tags:"Sys-Blacklist" perm:"system.blacklist.list" summary:"查询黑名单列表"`
	systemdto.BlacklistListInp
}

type ListRes struct {
	g.Meta `mime:"application/json"`
	List   []*entity.SysBlacklist `json:"list"`
}

// ========== 黑名单分页 ==========

type PageReq struct {
	g.Meta `path:"/blacklist/page" method:"get" tags:"Sys-Blacklist" perm:"system.blacklist.list" summary:"分页查询黑名单列表"`
	systemdto.BlacklistListInp
}

type PageRes struct {
	g.Meta `mime:"application/json"`
	List   []*entity.SysBlacklist `json:"list"`
	basedto.PageRes
}

// ========== 黑名单详情 ==========

type DetailReq struct {
	g.Meta `path:"/blacklist/{id}" method:"get" tags:"Sys-Blacklist" perm:"system.blacklist.info" summary:"查询黑名单详情"`
	basedto.IdInp
}

type DetailRes struct {
	g.Meta `mime:"application/json"`
	*entity.SysBlacklist
}

// ========== 创建/编辑黑名单 ==========

type CreateOrEditReq struct {
	g.Meta `path:"/blacklist" method:"post" tags:"Sys-Blacklist" perm:"system.blacklist.add" summary:"创建或编辑黑名单"`
	entity.SysBlacklist
}

type CreateOrEditRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 删除黑名单 ==========

type DeleteReq struct {
	g.Meta `path:"/blacklist" method:"delete" tags:"Sys-Blacklist" perm:"system.blacklist.delete" summary:"删除黑名单"`
	basedto.IdsInp
}

type DeleteRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新黑名单状态 ==========

type StatusReq struct {
	g.Meta `path:"/blacklist/status" method:"put" tags:"Sys-Blacklist" perm:"system.blacklist.update" summary:"更新黑名单状态"`
	systemdto.BlacklistStatusInp
}

type StatusRes struct {
	g.Meta `mime:"application/json"`
}
