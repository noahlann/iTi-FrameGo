package audit

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// 查询审计日志列表
type ListReq struct {
	g.Meta `path:"/audit/list" method:"get" tags:"Sys-Audit" perm:"system.audit.list" summary:"查询审计日志列表"`
	systemdto.AuditLogQueryInp
}

type ListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.AuditLogListModel
}

// 分页查询审计日志
type PageReq struct {
	g.Meta `path:"/audit/page" method:"get" tags:"Sys-Audit" perm:"system.audit.list" summary:"分页查询审计日志"`
	systemdto.AuditLogQueryInp
}

type PageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.AuditLogListModel
	basedto.PageRes
}

// 查询审计日志详情
type DetailReq struct {
	g.Meta `path:"/audit/{id}" method:"get" tags:"Sys-Audit" perm:"system.audit.info" summary:"查询审计日志详情"`
	Id     string `json:"id" p:"id" v:"required" dc:"审计日志ID"`
}

type DetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.AuditLogDetailModel
}

// 统计审计日志
type StatsReq struct {
	g.Meta `path:"/audit/stats" method:"get" tags:"Sys-Audit" perm:"system.audit.stats" summary:"统计审计日志"`
	systemdto.AuditLogStatsInp
}

type StatsRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.AuditLogStatsModel `json:"list" dc:"统计列表"`
}

// 导出审计日志
type ExportReq struct {
	g.Meta `path:"/audit/export" method:"post" tags:"Sys-Audit" perm:"system.audit.export" summary:"导出审计日志"`
	systemdto.AuditLogQueryInp
}

type ExportRes struct {
	g.Meta `mime:"application/json"`
}

// 删除审计日志
type DeleteReq struct {
	g.Meta `path:"/audit" method:"delete" tags:"Sys-Audit" perm:"system.audit.delete" summary:"删除审计日志"`
	basedto.IdsInp
}

type DeleteRes struct {
	g.Meta `mime:"application/json"`
}
