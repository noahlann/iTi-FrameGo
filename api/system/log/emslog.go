package log

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 邮件日志列表 ==========

type EmsLogListReq struct {
	g.Meta `path:"/log/email/list" method:"get" tags:"Sys-EmsLog" perm:"system.emslog.list" summary:"查询邮件日志列表"`
	systemdto.EmsLogQueryInp
}

type EmsLogListRes struct {
	g.Meta `mime:"application/json"`
	List   []*entity.SysEmsLog `json:"list"`
}

// ========== 邮件日志分页 ==========

type EmsLogPageReq struct {
	g.Meta `path:"/log/email/page" method:"get" tags:"Sys-EmsLog" perm:"system.emslog.list" summary:"分页查询邮件日志列表"`
	systemdto.EmsLogQueryInp
}

type EmsLogPageRes struct {
	g.Meta `mime:"application/json"`
	List   []*entity.SysEmsLog `json:"list"`
	basedto.PageRes
}

// ========== 邮件日志详情 ==========

type EmsLogDetailReq struct {
	g.Meta `path:"/log/email/{id}" method:"get" tags:"Sys-EmsLog" perm:"system.emslog.info" summary:"查询邮件日志详情"`
	basedto.IdInp
}

type EmsLogDetailRes struct {
	g.Meta `mime:"application/json"`
	*entity.SysEmsLog
}

// ========== 删除邮件日志 ==========

type EmsLogDeleteReq struct {
	g.Meta `path:"/log/email" method:"delete" tags:"Sys-EmsLog" perm:"system.emslog.delete" summary:"删除邮件日志"`
	basedto.IdsInp
}

type EmsLogDeleteRes struct {
	g.Meta `mime:"application/json"`
}
