// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysSchedulerLogDao is the data access object for the table sys_scheduler_log.
type SysSchedulerLogDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  SysSchedulerLogColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// SysSchedulerLogColumns defines and stores column names for the table sys_scheduler_log.
type SysSchedulerLogColumns struct {
	Id              string // 主键ID
	TaskId          string // 任务ID
	TaskKey         string // 任务标识
	TaskName        string // 任务名称
	FireAt          string // 计划触发时间
	StartAt         string // 实际开始时间
	EndAt           string // 结束时间
	DurationMs      string // 执行耗时毫秒
	Status          string // 状态: 0运行中 1成功 2失败 3超时 4跳过
	TriggerType     string // 触发方式: auto/manual
	Params          string // 执行参数快照
	Result          string // 执行结果
	ErrorMsg        string // 错误信息
	RetryAttempt    string // 当前重试次数
	Progress        string // 执行进度: 0~100
	ProgressMessage string // 进度描述
	CreatedAt       string // 创建时间
}

// sysSchedulerLogColumns holds the columns for the table sys_scheduler_log.
var sysSchedulerLogColumns = SysSchedulerLogColumns{
	Id:              "id",
	TaskId:          "task_id",
	TaskKey:         "task_key",
	TaskName:        "task_name",
	FireAt:          "fire_at",
	StartAt:         "start_at",
	EndAt:           "end_at",
	DurationMs:      "duration_ms",
	Status:          "status",
	TriggerType:     "trigger_type",
	Params:          "params",
	Result:          "result",
	ErrorMsg:        "error_msg",
	RetryAttempt:    "retry_attempt",
	Progress:        "progress",
	ProgressMessage: "progress_message",
	CreatedAt:       "created_at",
}

// NewSysSchedulerLogDao creates and returns a new DAO object for table data access.
func NewSysSchedulerLogDao(handlers ...gdb.ModelHandler) *SysSchedulerLogDao {
	return &SysSchedulerLogDao{
		group:    "default",
		table:    "sys_scheduler_log",
		columns:  sysSchedulerLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysSchedulerLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysSchedulerLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysSchedulerLogDao) Columns() SysSchedulerLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysSchedulerLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysSchedulerLogDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *SysSchedulerLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
