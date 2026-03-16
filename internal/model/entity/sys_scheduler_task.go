// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysSchedulerTask is the golang structure for table sys_scheduler_task.
type SysSchedulerTask struct {
	Id                string      `json:"id"                orm:"id"                 description:"主键ID"`
	Name              string      `json:"name"              orm:"name"               description:"任务名称"`
	TaskKey           string      `json:"taskKey"           orm:"task_key"           description:"任务处理器标识（handler注册键）"`
	TaskCode          string      `json:"taskCode"          orm:"task_code"          description:"任务实例唯一编码"`
	GroupName         string      `json:"groupName"         orm:"group_name"         description:"任务分组"`
	ScheduleType      string      `json:"scheduleType"      orm:"schedule_type"      description:"调度类型: cron/interval/once"`
	CronExpr          string      `json:"cronExpr"          orm:"cron_expr"          description:"Cron表达式（5字段标准格式）"`
	IntervalSeconds   int         `json:"intervalSeconds"   orm:"interval_seconds"   description:"间隔秒数（interval类型）"`
	Timezone          string      `json:"timezone"          orm:"timezone"           description:"时区"`
	Params            string      `json:"params"            orm:"params"             description:"任务参数JSON"`
	TimeoutSeconds    int         `json:"timeoutSeconds"    orm:"timeout_seconds"    description:"执行超时秒数"`
	RetryCount        int         `json:"retryCount"        orm:"retry_count"        description:"失败重试次数"`
	RetryInterval     int         `json:"retryInterval"     orm:"retry_interval"     description:"重试间隔秒数"`
	CurrentRetry      int         `json:"currentRetry"      orm:"current_retry"      description:"当前重试次数"`
	ConcurrencyPolicy string      `json:"concurrencyPolicy" orm:"concurrency_policy" description:"并发策略: forbid/allow"`
	Status            int         `json:"status"            orm:"status"             description:"状态: 0禁用 1启用"`
	Running           int         `json:"running"           orm:"running"            description:"是否存在运行中的实例: 0否 1是"`
	NextFireAt        *gtime.Time `json:"nextFireAt"        orm:"next_fire_at"       description:"下次触发时间"`
	LastFireAt        *gtime.Time `json:"lastFireAt"        orm:"last_fire_at"       description:"上次触发时间"`
	Description       string      `json:"description"       orm:"description"        description:"任务描述"`
	DependsOn         string      `json:"dependsOn"         orm:"depends_on"         description:"前置依赖task_key列表（逗号分隔）"`
	IsBuiltin         int         `json:"isBuiltin"         orm:"is_builtin"         description:"是否内置任务: 0否 1是"`
	CreatedBy         string      `json:"createdBy"         orm:"created_by"         description:"创建人ID"`
	UpdatedBy         string      `json:"updatedBy"         orm:"updated_by"         description:"更新人ID"`
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"         description:"创建时间"`
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"         description:"更新时间"`
}
