package post

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 岗位列表 ==========

type ListReq struct {
	g.Meta `path:"/post/list" method:"get" tags:"Sys-Post" perm:"system.post.list" summary:"查询岗位列表"`
	systemdto.PostQueryInp
}

type ListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.PostListModel
}

// ========== 岗位分页 ==========

type PageReq struct {
	g.Meta `path:"/post/page" method:"get" tags:"Sys-Post" perm:"system.post.list" summary:"分页查询岗位列表"`
	systemdto.PostQueryInp
}

type PageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.PostListModel
	basedto.PageRes
}

// ========== 岗位详情 ==========

type DetailReq struct {
	g.Meta `path:"/post/{id}" method:"get" tags:"Sys-Post" perm:"system.post.info" summary:"查询岗位详情"`
	Id     string `json:"id" p:"id" v:"required" dc:"岗位ID"`
}

type DetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.PostDetailModel
}

// ========== 创建岗位 ==========

type CreateReq struct {
	g.Meta `path:"/post" method:"post" tags:"Sys-Post" perm:"system.post.add" summary:"创建岗位"`
	systemdto.PostCreateInp
}

type CreateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新岗位 ==========

type UpdateReq struct {
	g.Meta `path:"/post/{id}" method:"put" tags:"Sys-Post" perm:"system.post.update" summary:"更新岗位"`
	systemdto.PostUpdateInp
}

type UpdateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 删除岗位 ==========

type DeleteReq struct {
	g.Meta `path:"/post" method:"delete" tags:"Sys-Post" perm:"system.post.delete" summary:"删除岗位"`
	basedto.IdsInp
}

type DeleteRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新岗位状态 ==========

type StatusReq struct {
	g.Meta `path:"/post/status" method:"put" tags:"Sys-Post" perm:"system.post.update" summary:"更新岗位状态"`
	systemdto.PostStatusInp
}

type StatusRes struct {
	g.Meta `mime:"application/json"`
}
