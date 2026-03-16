// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// NosStorageMigrationTaskDao is the data access object for the table nos_storage_migration_task.
type NosStorageMigrationTaskDao struct {
	table    string                         // table is the underlying table name of the DAO.
	group    string                         // group is the database configuration group name of the current DAO.
	columns  NosStorageMigrationTaskColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler             // handlers for customized model modification.
}

// NosStorageMigrationTaskColumns defines and stores column names for the table nos_storage_migration_task.
type NosStorageMigrationTaskColumns struct {
	Id           string // 主键ID
	SourceDriver string // 源驱动
	TargetDriver string // 目标驱动
	Status       string // pending/running/success/failed/canceled
	TotalCount   string // 总文件数
	SuccessCount string // 成功数
	FailCount    string // 失败数
	CreatedBy    string // 创建人ID
	CreatedAt    string // 创建时间
	UpdatedAt    string // 更新时间
}

// nosStorageMigrationTaskColumns holds the columns for the table nos_storage_migration_task.
var nosStorageMigrationTaskColumns = NosStorageMigrationTaskColumns{
	Id:           "id",
	SourceDriver: "source_driver",
	TargetDriver: "target_driver",
	Status:       "status",
	TotalCount:   "total_count",
	SuccessCount: "success_count",
	FailCount:    "fail_count",
	CreatedBy:    "created_by",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewNosStorageMigrationTaskDao creates and returns a new DAO object for table data access.
func NewNosStorageMigrationTaskDao(handlers ...gdb.ModelHandler) *NosStorageMigrationTaskDao {
	return &NosStorageMigrationTaskDao{
		group:    "default",
		table:    "nos_storage_migration_task",
		columns:  nosStorageMigrationTaskColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *NosStorageMigrationTaskDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *NosStorageMigrationTaskDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *NosStorageMigrationTaskDao) Columns() NosStorageMigrationTaskColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *NosStorageMigrationTaskDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *NosStorageMigrationTaskDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *NosStorageMigrationTaskDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
