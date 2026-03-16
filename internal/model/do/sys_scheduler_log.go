// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysSchedulerLog is the golang structure of table sys_scheduler_log for DAO operations like Where/Data.
type SysSchedulerLog struct {
	g.Meta          `orm:"table:sys_scheduler_log, do:true"`
	Id              any         // 主键ID
	TaskId          any         // 任务ID
	TaskKey         any         // 任务标识
	TaskName        any         // 任务名称
	FireAt          *gtime.Time // 计划触发时间
	StartAt         *gtime.Time // 实际开始时间
	EndAt           *gtime.Time // 结束时间
	DurationMs      any         // 执行耗时毫秒
	Status          any         // 状态: 0运行中 1成功 2失败 3超时 4跳过
	TriggerType     any         // 触发方式: auto/manual
	Params          any         // 执行参数快照
	Result          any         // 执行结果
	ErrorMsg        any         // 错误信息
	RetryAttempt    any         // 当前重试次数
	Progress        any         // 执行进度: 0~100
	ProgressMessage any         // 进度描述
	CreatedAt       *gtime.Time // 创建时间
}
