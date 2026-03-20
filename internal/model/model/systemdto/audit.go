package systemdto

import (
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// 审计日志查询参数
type AuditLogQueryInp struct {
	*basedto.PageReq
	Module       string             `json:"module" dc:"模块"`
	Action       string             `json:"action" dc:"操作"`
	Level        consts.AuditLevel  `json:"level" dc:"审计级别"`
	OperatorId   string             `json:"operatorId" dc:"操作人ID"`
	OperatorName string             `json:"operatorName" dc:"操作人名称"`
	TargetType   string             `json:"targetType" dc:"目标类型"`
	TargetId     string             `json:"targetId" dc:"目标ID"`
	Status       consts.AuditStatus `json:"status" dc:"状态"`
	Keyword      string             `json:"keyword" dc:"关键字（搜索目标名称）"`
	CreatedAt    []*gtime.Time      `json:"createdAt" dc:"创建时间范围"`
}

// 审计日志列表模型
type AuditLogListModel struct {
	List []*entity.SysAuditLog `json:"list" dc:"列表"`
}

// 审计日志详情模型
type AuditLogDetailModel struct {
	*entity.SysAuditLog
	OldValueFormatted string `json:"oldValueFormatted" dc:"格式化的旧值"`
	NewValueFormatted string `json:"newValueFormatted" dc:"格式化的新值"`
	DiffFormatted     string `json:"diffFormatted" dc:"格式化的差异"`
}

// 审计日志统计参数
type AuditLogStatsInp struct {
	Module    string        `json:"module" dc:"模块"`
	GroupBy   string        `json:"groupBy" dc:"分组字段（module/action/operator/level）"`
	CreatedAt []*gtime.Time `json:"createdAt" dc:"时间范围"`
}

// 审计日志统计模型
type AuditLogStatsModel struct {
	GroupKey     string `json:"groupKey" dc:"分组键"`
	GroupLabel   string `json:"groupLabel" dc:"分组标签"`
	TotalCount   int64  `json:"totalCount" dc:"总数"`
	SuccessCount int64  `json:"successCount" dc:"成功数"`
	FailCount    int64  `json:"failCount" dc:"失败数"`
}

// 审计日志导出模型
type AuditLogExportModel struct {
	Id           string      `json:"id" dc:"主键ID"`
	TraceId      string      `json:"traceId" dc:"追踪ID"`
	Module       string      `json:"module" dc:"模块"`
	Action       string      `json:"action" dc:"操作"`
	Level        string      `json:"level" dc:"审计级别"`
	OperatorName string      `json:"operatorName" dc:"操作人"`
	OperatorIp   string      `json:"operatorIp" dc:"操作IP"`
	TargetType   string      `json:"targetType" dc:"目标类型"`
	TargetName   string      `json:"targetName" dc:"目标名称"`
	Status       string      `json:"status" dc:"状态"`
	ErrorMsg     string      `json:"errorMsg" dc:"错误信息"`
	CreatedAt    *gtime.Time `json:"createdAt" dc:"创建时间"`
}

// 创建审计日志输入参数
type AuditLogCreateInp struct {
	TraceId          string             `json:"traceId" dc:"追踪ID"`
	Module           string             `json:"module" v:"required" dc:"模块"`
	Action           string             `json:"action" v:"required" dc:"操作"`
	Level            consts.AuditLevel  `json:"level" dc:"审计级别"`
	RiskLevel        string             `json:"riskLevel" dc:"风险等级"`
	OperatorId       string             `json:"operatorId" dc:"操作人ID"`
	OperatorName     string             `json:"operatorName" dc:"操作人名称"`
	OperatorType     string             `json:"operatorType" dc:"操作人类型"`
	OperatorIp       string             `json:"operatorIp" dc:"操作IP"`
	OperatorLocation string             `json:"operatorLocation" dc:"操作地点"`
	TargetType       string             `json:"targetType" dc:"目标类型"`
	TargetId         string             `json:"targetId" dc:"目标ID"`
	TargetName       string             `json:"targetName" dc:"目标名称"`
	TargetLabel      string             `json:"targetLabel" dc:"目标标签"`
	OperationDesc    string             `json:"operationDesc" dc:"操作描述"`
	OldValue         any                `json:"oldValue" dc:"变更前数据"`
	NewValue         any                `json:"newValue" dc:"变更后数据"`
	Diff             *gjson.Json        `json:"diff" dc:"差异数据"`
	Reason           string             `json:"reason" dc:"操作原因"`
	BusinessId       string             `json:"businessId" dc:"关联业务ID"`
	ExtraData        any                `json:"extraData" dc:"扩展数据"`
	Tags             string             `json:"tags" dc:"标签"`
	UserAgent        string             `json:"userAgent" dc:"用户代理"`
	Status           consts.AuditStatus `json:"status" dc:"状态"`
	ErrorMsg         string             `json:"errorMsg" dc:"错误信息"`
	Duration         int                `json:"duration" dc:"操作耗时（毫秒）"`
}

// 审计日志配置
type AuditLogConfig struct {
	Enabled         bool     `json:"enabled" dc:"是否启用审计日志"`
	MinLevel        int      `json:"minLevel" dc:"最小记录级别（1-4）"`
	Queue           bool     `json:"queue" dc:"是否使用队列异步写入"`
	RetentionDays   int      `json:"retentionDays" dc:"保留天数"`
	ExcludedModules []string `json:"excludedModules" dc:"排除的模块"`
	ExcludedActions []string `json:"excludedActions" dc:"排除的操作"`
	SensitiveFields []string `json:"sensitiveFields" dc:"敏感字段列表"`
}
