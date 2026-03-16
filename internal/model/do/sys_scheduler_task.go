// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysSchedulerTask is the golang structure of table sys_scheduler_task for DAO operations like Where/Data.
type SysSchedulerTask struct {
	g.Meta            `orm:"table:sys_scheduler_task, do:true"`
	Id                any         // 主键ID
	Name              any         // 任务名称
	TaskKey           any         // 任务处理器标识（handler注册键）
	TaskCode          any         // 任务实例唯一编码
	GroupName         any         // 任务分组
	ScheduleType      any         // 调度类型: cron/interval/once
	CronExpr          any         // Cron表达式（5字段标准格式）
	IntervalSeconds   any         // 间隔秒数（interval类型）
	Timezone          any         // 时区
	Params            any         // 任务参数JSON
	TimeoutSeconds    any         // 执行超时秒数
	RetryCount        any         // 失败重试次数
	RetryInterval     any         // 重试间隔秒数
	CurrentRetry      any         // 当前重试次数
	ConcurrencyPolicy any         // 并发策略: forbid/allow
	Status            any         // 状态: 0禁用 1启用
	Running           any         // 是否存在运行中的实例: 0否 1是
	NextFireAt        *gtime.Time // 下次触发时间
	LastFireAt        *gtime.Time // 上次触发时间
	Description       any         // 任务描述
	DependsOn         any         // 前置依赖task_key列表（逗号分隔）
	IsBuiltin         any         // 是否内置任务: 0否 1是
	CreatedBy         any         // 创建人ID
	UpdatedBy         any         // 更新人ID
	CreatedAt         *gtime.Time // 创建时间
	UpdatedAt         *gtime.Time // 更新时间
}
