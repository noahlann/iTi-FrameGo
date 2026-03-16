package event

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// 查询事件日志列表
type ListReq struct {
	g.Meta `path:"/event/list" method:"get" tags:"Sys-Event" perm:"system.event.list" summary:"查询事件日志列表"`
	systemdto.EventLogQueryInp
}

type ListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.EventLogListModel
}

// 分页查询事件日志
type PageReq struct {
	g.Meta `path:"/event/page" method:"get" tags:"Sys-Event" perm:"system.event.list" summary:"分页查询事件日志"`
	systemdto.EventLogQueryInp
}

type PageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.EventLogListModel
	basedto.PageRes
}

// 查询事件日志详情
type DetailReq struct {
	g.Meta `path:"/event/{id}" method:"get" tags:"Sys-Event" perm:"system.event.info" summary:"查询事件日志详情"`
	Id     string `json:"id" p:"id" v:"required" dc:"事件日志ID"`
}

type DetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.EventLogDetailModel
}

// 查询事件处理日志列表
type HandleListReq struct {
	g.Meta `path:"/event/handle/list" method:"get" tags:"Sys-Event" perm:"system.event.list" summary:"查询事件处理日志列表"`
	systemdto.EventHandleLogQueryInp
}

type HandleListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.EventHandleLogListModel
}

// 分页查询事件处理日志
type HandlePageReq struct {
	g.Meta `path:"/event/handle/page" method:"get" tags:"Sys-Event" perm:"system.event.list" summary:"分页查询事件处理日志"`
	systemdto.EventHandleLogQueryInp
}

type HandlePageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.EventHandleLogListModel
	basedto.PageRes
}

// 统计事件日志
type StatsReq struct {
	g.Meta `path:"/event/stats" method:"get" tags:"Sys-Event" perm:"system.event.stats" summary:"统计事件日志"`
	systemdto.EventLogStatsInp
}

type StatsRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.EventLogStatsModel `json:"list" dc:"统计列表"`
}

// 重试失败的事件
type RetryReq struct {
	g.Meta      `path:"/event/retry" method:"post" tags:"Sys-Event" perm:"system.event.retry" summary:"重试失败的事件"`
	EventId     string `json:"eventId" v:"required" dc:"事件日志ID"`
	HandlerName string `json:"handlerName" dc:"处理器名称（为空则重试所有失败的处理器）"`
}

type RetryRes struct {
	g.Meta  `mime:"application/json"`
	Success bool   `json:"success" dc:"是否成功"`
	Message string `json:"message" dc:"消息"`
}

// 批量重试失败的事件
type BatchRetryReq struct {
	g.Meta   `path:"/event/batch-retry" method:"post" tags:"Sys-Event" perm:"system.event.retry" summary:"批量重试失败的事件"`
	EventIds []string `json:"eventIds" v:"required" dc:"事件日志ID列表"`
}

type BatchRetryRes struct {
	g.Meta       `mime:"application/json"`
	SuccessCount int      `json:"successCount" dc:"成功数量"`
	FailCount    int      `json:"failCount" dc:"失败数量"`
	Messages     []string `json:"messages" dc:"消息列表"`
}

// 获取事件总线监控指标
type MetricsReq struct {
	g.Meta `path:"/event/metrics" method:"get" tags:"Sys-Event" perm:"system.event.metrics" summary:"获取事件总线监控指标"`
}

type MetricsRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.EventBusMetrics
}

// 获取所有已注册的事件
type RegisteredEventsReq struct {
	g.Meta `path:"/event/registered" method:"get" tags:"Sys-Event" perm:"system.event.list" summary:"获取所有已注册的事件"`
}

type RegisteredEventsRes struct {
	g.Meta `mime:"application/json"`
	Events []*systemdto.RegisteredEventModel `json:"events" dc:"已注册的事件列表"`
}

// 删除事件日志
type DeleteReq struct {
	g.Meta `path:"/event" method:"delete" tags:"Sys-Event" perm:"system.event.delete" summary:"删除事件日志"`
	basedto.IdsInp
}

type DeleteRes struct {
	g.Meta `mime:"application/json"`
}
