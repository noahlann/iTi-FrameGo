// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysEventLogDao is the data access object for the table sys_event_log.
type SysEventLogDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysEventLogColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysEventLogColumns defines and stores column names for the table sys_event_log.
type SysEventLogColumns struct {
	Id        string // 主键ID
	EventName string // 事件名称
	EventData string // 事件数据（JSON格式）
	Source    string // 事件来源
	Tags      string // 事件标签（逗号分隔）
	Metadata  string // 元数据（JSON格式）
	TraceId   string // 追踪ID
	Status    string // 状态：0-成功 1-部分失败 2-全部失败
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
}

// sysEventLogColumns holds the columns for the table sys_event_log.
var sysEventLogColumns = SysEventLogColumns{
	Id:        "id",
	EventName: "event_name",
	EventData: "event_data",
	Source:    "source",
	Tags:      "tags",
	Metadata:  "metadata",
	TraceId:   "trace_id",
	Status:    "status",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewSysEventLogDao creates and returns a new DAO object for table data access.
func NewSysEventLogDao(handlers ...gdb.ModelHandler) *SysEventLogDao {
	return &SysEventLogDao{
		group:    "default",
		table:    "sys_event_log",
		columns:  sysEventLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysEventLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysEventLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysEventLogDao) Columns() SysEventLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysEventLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysEventLogDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysEventLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
