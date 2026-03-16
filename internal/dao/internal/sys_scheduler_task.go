// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysSchedulerTaskDao is the data access object for the table sys_scheduler_task.
type SysSchedulerTaskDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  SysSchedulerTaskColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// SysSchedulerTaskColumns defines and stores column names for the table sys_scheduler_task.
type SysSchedulerTaskColumns struct {
	Id                string // 主键ID
	Name              string // 任务名称
	TaskKey           string // 任务处理器标识（handler注册键）
	TaskCode          string // 任务实例唯一编码
	GroupName         string // 任务分组
	ScheduleType      string // 调度类型: cron/interval/once
	CronExpr          string // Cron表达式（5字段标准格式）
	IntervalSeconds   string // 间隔秒数（interval类型）
	Timezone          string // 时区
	Params            string // 任务参数JSON
	TimeoutSeconds    string // 执行超时秒数
	RetryCount        string // 失败重试次数
	RetryInterval     string // 重试间隔秒数
	CurrentRetry      string // 当前重试次数
	ConcurrencyPolicy string // 并发策略: forbid/allow
	Status            string // 状态: 0禁用 1启用
	Running           string // 是否存在运行中的实例: 0否 1是
	NextFireAt        string // 下次触发时间
	LastFireAt        string // 上次触发时间
	Description       string // 任务描述
	DependsOn         string // 前置依赖task_key列表（逗号分隔）
	IsBuiltin         string // 是否内置任务: 0否 1是
	CreatedBy         string // 创建人ID
	UpdatedBy         string // 更新人ID
	CreatedAt         string // 创建时间
	UpdatedAt         string // 更新时间
}

// sysSchedulerTaskColumns holds the columns for the table sys_scheduler_task.
var sysSchedulerTaskColumns = SysSchedulerTaskColumns{
	Id:                "id",
	Name:              "name",
	TaskKey:           "task_key",
	TaskCode:          "task_code",
	GroupName:         "group_name",
	ScheduleType:      "schedule_type",
	CronExpr:          "cron_expr",
	IntervalSeconds:   "interval_seconds",
	Timezone:          "timezone",
	Params:            "params",
	TimeoutSeconds:    "timeout_seconds",
	RetryCount:        "retry_count",
	RetryInterval:     "retry_interval",
	CurrentRetry:      "current_retry",
	ConcurrencyPolicy: "concurrency_policy",
	Status:            "status",
	Running:           "running",
	NextFireAt:        "next_fire_at",
	LastFireAt:        "last_fire_at",
	Description:       "description",
	DependsOn:         "depends_on",
	IsBuiltin:         "is_builtin",
	CreatedBy:         "created_by",
	UpdatedBy:         "updated_by",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
}

// NewSysSchedulerTaskDao creates and returns a new DAO object for table data access.
func NewSysSchedulerTaskDao(handlers ...gdb.ModelHandler) *SysSchedulerTaskDao {
	return &SysSchedulerTaskDao{
		group:    "default",
		table:    "sys_scheduler_task",
		columns:  sysSchedulerTaskColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysSchedulerTaskDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysSchedulerTaskDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysSchedulerTaskDao) Columns() SysSchedulerTaskColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysSchedulerTaskDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysSchedulerTaskDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysSchedulerTaskDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
