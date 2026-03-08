package file

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

type DetailReq struct {
	g.Meta `path:"/{id}" tags:"Sys-File" method:"get" perm:"system.file.info" summary:"查询文件详情"`
	Id     string `json:"id" dc:"文件ID" v:"required"`
}

type DetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.FileDetailModel
}

type ListReq struct {
	g.Meta `path:"/list" tags:"Sys-File" method:"get" perm:"system.file.list" summary:"查询文件列表，最大限制1000"`
	*systemdto.FileQueryInp
}

type ListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.FileListModel
}

type PageReq struct {
	g.Meta `path:"/page" tags:"Sys-File" method:"get" perm:"system.file.list" summary:"分页查询文件列表"`
	*systemdto.FileQueryInp
}

type PageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.FileListModel
	basedto.PageRes
}

type UpdateReq struct {
	g.Meta `path:"/{id}" tags:"Sys-File" method:"put" perm:"system.file.update" summary:"更新文件"`
	*systemdto.FileUpdateInp
}

type UpdateRes struct {
	g.Meta `mime:"application/json"`
}

type DeleteReq struct {
	g.Meta `path:"/" tags:"Sys-File" method:"delete" perm:"system.file.delete" summary:"删除文件"`
	*basedto.IdsInp
}

type DeleteRes struct {
	g.Meta `mime:"application/json"`
}

type StatsReq struct {
	g.Meta `path:"/stats" tags:"Sys-File" method:"get" perm:"system.file.list" summary:"文件统计"`
}

type StatsRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.FileStatsModel
}

