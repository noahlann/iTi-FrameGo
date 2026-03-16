// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysSchedulerLog is the golang structure for table sys_scheduler_log.
type SysSchedulerLog struct {
	Id              string      `json:"id"              orm:"id"               description:"主键ID"`
	TaskId          string      `json:"taskId"          orm:"task_id"          description:"任务ID"`
	TaskKey         string      `json:"taskKey"         orm:"task_key"         description:"任务标识"`
	TaskName        string      `json:"taskName"        orm:"task_name"        description:"任务名称"`
	FireAt          *gtime.Time `json:"fireAt"          orm:"fire_at"          description:"计划触发时间"`
	StartAt         *gtime.Time `json:"startAt"         orm:"start_at"         description:"实际开始时间"`
	EndAt           *gtime.Time `json:"endAt"           orm:"end_at"           description:"结束时间"`
	DurationMs      int64       `json:"durationMs"      orm:"duration_ms"      description:"执行耗时毫秒"`
	Status          int         `json:"status"          orm:"status"           description:"状态: 0运行中 1成功 2失败 3超时 4跳过"`
	TriggerType     string      `json:"triggerType"     orm:"trigger_type"     description:"触发方式: auto/manual"`
	Params          string      `json:"params"          orm:"params"           description:"执行参数快照"`
	Result          string      `json:"result"          orm:"result"           description:"执行结果"`
	ErrorMsg        string      `json:"errorMsg"        orm:"error_msg"        description:"错误信息"`
	RetryAttempt    int         `json:"retryAttempt"    orm:"retry_attempt"    description:"当前重试次数"`
	Progress        int         `json:"progress"        orm:"progress"         description:"执行进度: 0~100"`
	ProgressMessage string      `json:"progressMessage" orm:"progress_message" description:"进度描述"`
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"       description:"创建时间"`
}
