package systemdto

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
)

// EventLogQueryInp 事件日志查询输入
type EventLogQueryInp struct {
	*basedto.PageReq
	EventName string   `json:"eventName" dc:"事件名称"`
	Source    string   `json:"source" dc:"事件来源"`
	Status    int      `json:"status" dc:"状态：0-成功 1-部分失败 2-全部失败"`
	TraceId   string   `json:"traceId" dc:"追踪ID"`
	Tags      string   `json:"tags" dc:"标签（逗号分隔）"`
	Keyword   string   `json:"keyword" dc:"关键字（搜索事件名称）"`
	CreatedAt []string `json:"createdAt" dc:"创建时间范围"`
}

// EventLogListModel 事件日志列表模型
type EventLogListModel struct {
	List []*entity.SysEventLog `json:"list" dc:"事件日志列表"`
}

// EventLogDetailModel 事件日志详情模型
type EventLogDetailModel struct {
	*entity.SysEventLog
	HandleLogs []*entity.SysEventHandleLog `json:"handleLogs" dc:"处理日志列表"`
}

// EventHandleLogQueryInp 事件处理日志查询输入
type EventHandleLogQueryInp struct {
	*basedto.PageReq
	EventLogId  string   `json:"eventLogId" dc:"事件日志ID"`
	HandlerName string   `json:"handlerName" dc:"处理器名称"`
	Status      int      `json:"status" dc:"状态：0-成功 1-失败 2-超时"`
	CreatedAt   []string `json:"createdAt" dc:"创建时间范围"`
}

// EventHandleLogListModel 事件处理日志列表模型
type EventHandleLogListModel struct {
	List []*entity.SysEventHandleLog `json:"list" dc:"事件处理日志列表"`
}

// EventLogStatsInp 事件日志统计输入
type EventLogStatsInp struct {
	EventName string   `json:"eventName" dc:"事件名称"`
	GroupBy   string   `json:"groupBy" dc:"分组字段：event_name/status/handler"`
	CreatedAt []string `json:"createdAt" dc:"创建时间范围"`
}

// EventLogStatsModel 事件日志统计模型
type EventLogStatsModel struct {
	GroupKey     string `json:"groupKey" dc:"分组键"`
	TotalCount   int    `json:"totalCount" dc:"总数"`
	SuccessCount int    `json:"successCount" dc:"成功数"`
	FailCount    int    `json:"failCount" dc:"失败数"`
	SuccessRate  string `json:"successRate" dc:"成功率"`
}

// EventBusMetrics 事件总线监控指标
type EventBusMetrics struct {
	QueueSize          int     `json:"queueSize" dc:"队列大小"`
	QueueCapacity      int     `json:"queueCapacity" dc:"队列容量"`
	WorkerCount        int     `json:"workerCount" dc:"工作协程数"`
	TotalEvents        int64   `json:"totalEvents" dc:"总事件数"`
	SuccessEvents      int64   `json:"successEvents" dc:"成功事件数"`
	FailEvents         int64   `json:"failEvents" dc:"失败事件数"`
	SuccessRate        float64 `json:"successRate" dc:"成功率"`
	AvgExecutionTime   int64   `json:"avgExecutionTime" dc:"平均执行时间（毫秒）"`
	RegisteredEvents   int     `json:"registeredEvents" dc:"已注册事件数"`
	RegisteredHandlers int     `json:"registeredHandlers" dc:"已注册处理器数"`
}

// RegisteredEventModel 已注册的事件模型
type RegisteredEventModel struct {
	EventName    string                    `json:"eventName" dc:"事件名称"`
	HandlerCount int                       `json:"handlerCount" dc:"处理器数量"`
	Handlers     []*RegisteredHandlerModel `json:"handlers" dc:"处理器列表"`
}

// RegisteredHandlerModel 已注册的处理器模型
type RegisteredHandlerModel struct {
	Name       string `json:"name" dc:"处理器名称"`
	Order      int    `json:"order" dc:"执行顺序"`
	Timeout    int64  `json:"timeout" dc:"超时时间（秒）"`
	RetryTimes int    `json:"retryTimes" dc:"重试次数"`
}
