package systemdto

import (
	"iTi-FrameGo/internal/library/scheduler"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"

	"github.com/gogf/gf/v2/os/gtime"
)

type SchedulerTaskQueryInp struct {
	*basedto.PageReq
	Name         string `json:"name" dc:"任务名称"`
	TaskKey      string `json:"taskKey" dc:"任务标识"`
	GroupName    string `json:"groupName" dc:"任务分组"`
	ScheduleType string `json:"scheduleType" dc:"调度类型"`
	Status       *int   `json:"status" dc:"任务状态"`
}

type SchedulerTaskCreateInp struct {
	Name              string      `json:"name" v:"required#validation.required" dc:"任务名称"`
	TaskKey           string      `json:"taskKey" v:"required#validation.required" dc:"任务标识"`
	GroupName         string      `json:"groupName" d:"default" dc:"任务分组"`
	ScheduleType      string      `json:"scheduleType" v:"required#validation.required" dc:"调度类型"`
	CronExpr          string      `json:"cronExpr" dc:"Cron表达式"`
	IntervalSeconds   int         `json:"intervalSeconds" dc:"间隔秒数"`
	Timezone          string      `json:"timezone" d:"Asia/Shanghai" dc:"时区"`
	Params            string      `json:"params" dc:"任务参数JSON"`
	TimeoutSeconds    int         `json:"timeoutSeconds" d:"300" dc:"超时秒数"`
	RetryCount        int         `json:"retryCount" d:"0" dc:"重试次数"`
	RetryInterval     int         `json:"retryInterval" d:"10" dc:"退避间隔秒数"`
	ConcurrencyPolicy string      `json:"concurrencyPolicy" d:"forbid" dc:"并发策略"`
	Status            int         `json:"status" d:"1" dc:"状态"`
	NextFireAt        *gtime.Time `json:"nextFireAt" dc:"下次执行时间(once必填)"`
	DependsOn         string      `json:"dependsOn" dc:"前置依赖task_key列表（逗号分隔）"`
	Description       string      `json:"description" dc:"任务描述"`
}

type SchedulerTaskUpdateInp struct {
	Id                string      `json:"id" v:"required#validation.id.required" dc:"任务ID"`
	Name              string      `json:"name" v:"required#validation.required" dc:"任务名称"`
	TaskKey           string      `json:"taskKey" v:"required#validation.required" dc:"任务标识"`
	GroupName         string      `json:"groupName" d:"default" dc:"任务分组"`
	ScheduleType      string      `json:"scheduleType" v:"required#validation.required" dc:"调度类型"`
	CronExpr          string      `json:"cronExpr" dc:"Cron表达式"`
	IntervalSeconds   int         `json:"intervalSeconds" dc:"间隔秒数"`
	Timezone          string      `json:"timezone" d:"Asia/Shanghai" dc:"时区"`
	Params            string      `json:"params" dc:"任务参数JSON"`
	TimeoutSeconds    int         `json:"timeoutSeconds" d:"300" dc:"超时秒数"`
	RetryCount        int         `json:"retryCount" d:"0" dc:"重试次数"`
	RetryInterval     int         `json:"retryInterval" d:"10" dc:"退避间隔秒数"`
	ConcurrencyPolicy string      `json:"concurrencyPolicy" d:"forbid" dc:"并发策略"`
	Status            int         `json:"status" d:"1" dc:"状态"`
	NextFireAt        *gtime.Time `json:"nextFireAt" dc:"下次执行时间(once必填)"`
	DependsOn         string      `json:"dependsOn" dc:"前置依赖task_key列表（逗号分隔）"`
	Description       string      `json:"description" dc:"任务描述"`
}

type SchedulerTaskDetailInp struct {
	Id string `json:"id" v:"required#validation.id.required" dc:"任务ID"`
}

type SchedulerTaskActionInp struct {
	Ids []string `json:"ids" v:"required#validation.ids.required" dc:"任务ID列表"`
}

type SchedulerTaskTriggerInp struct {
	Id string `json:"id" v:"required#validation.id.required" dc:"任务ID"`
}

type SchedulerLogQueryInp struct {
	*basedto.PageReq
	TaskId      string        `json:"taskId" dc:"任务ID"`
	TaskKey     string        `json:"taskKey" dc:"任务标识"`
	TaskName    string        `json:"taskName" dc:"任务名称"`
	TriggerType string        `json:"triggerType" dc:"触发方式"`
	Status      *int          `json:"status" dc:"执行状态"`
	CreatedAt   []*gtime.Time `json:"createdAt" dc:"创建时间范围"`
}

type SchedulerLogDetailInp struct {
	Id string `json:"id" v:"required#validation.id.required" dc:"日志ID"`
}

type SchedulerTaskListModel struct {
	List []*entity.SysSchedulerTask `json:"list" dc:"任务列表"`
}

type SchedulerTaskDetailModel struct {
	*entity.SysSchedulerTask
}

type SchedulerLogListModel struct {
	List []*entity.SysSchedulerLog `json:"list" dc:"日志列表"`
}

type SchedulerTriggerModel struct {
	LogId string `json:"logId" dc:"执行日志ID"`
}

type SchedulerHandlerListModel struct {
	List []*scheduler.HandlerMeta `json:"list" dc:"已注册处理器列表"`
}
