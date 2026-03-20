package log

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 请求日志列表 ==========

type AccessLogListReq struct {
	g.Meta `path:"/log/access/list" method:"get" tags:"Sys-Log" perm:"system.log.list" summary:"查询请求日志列表"`
	systemdto.SysLogQueryInp
}

type AccessLogListRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.SysLogModel `json:"list"`
}

// ========== 请求日志分页 ==========

type AccessLogPageReq struct {
	g.Meta `path:"/log/access/page" method:"get" tags:"Sys-Log" perm:"system.log.list" summary:"分页查询请求日志列表"`
	systemdto.SysLogQueryInp
}

type AccessLogPageRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.SysLogModel `json:"list"`
	basedto.PageRes
}

// ========== 请求日志详情 ==========

type AccessLogDetailReq struct {
	g.Meta `path:"/log/access/{id}" method:"get" tags:"Sys-Log" perm:"system.log.info" summary:"查询请求日志详情"`
	basedto.IdInp
}

type AccessLogDetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.SysLogModel
}

// ========== 删除请求日志 ==========

type AccessLogDeleteReq struct {
	g.Meta `path:"/log/access" method:"delete" tags:"Sys-Log" perm:"system.log.delete" summary:"删除请求日志"`
	basedto.IdsInp
}

type AccessLogDeleteRes struct {
	g.Meta `mime:"application/json"`
}

type AccessLogDeleteByIdReq struct {
	g.Meta `path:"/log/access/{id}" method:"delete" tags:"Sys-Log" perm:"system.log.delete" summary:"删除单个请求日志"`
	basedto.IdInp
}

type AccessLogDeleteByIdRes struct {
	g.Meta `mime:"application/json"`
}
