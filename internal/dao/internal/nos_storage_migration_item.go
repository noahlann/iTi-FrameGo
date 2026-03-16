// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// NosStorageMigrationItemDao is the data access object for the table nos_storage_migration_item.
type NosStorageMigrationItemDao struct {
	table    string                         // table is the underlying table name of the DAO.
	group    string                         // group is the database configuration group name of the current DAO.
	columns  NosStorageMigrationItemColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler             // handlers for customized model modification.
}

// NosStorageMigrationItemColumns defines and stores column names for the table nos_storage_migration_item.
type NosStorageMigrationItemColumns struct {
	Id         string // 主键ID
	TaskId     string // nos_storage_migration_task.id
	ObjectId   string // nos_object.id
	RevisionId string // nos_object_revision.id
	BlobId     string // nos_blob.id
	Status     string // pending/running/success/failed/canceled
	ErrorMsg   string // 失败信息
	CreatedAt  string // 创建时间
	UpdatedAt  string // 更新时间
}

// nosStorageMigrationItemColumns holds the columns for the table nos_storage_migration_item.
var nosStorageMigrationItemColumns = NosStorageMigrationItemColumns{
	Id:         "id",
	TaskId:     "task_id",
	ObjectId:   "object_id",
	RevisionId: "revision_id",
	BlobId:     "blob_id",
	Status:     "status",
	ErrorMsg:   "error_msg",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
}

// NewNosStorageMigrationItemDao creates and returns a new DAO object for table data access.
func NewNosStorageMigrationItemDao(handlers ...gdb.ModelHandler) *NosStorageMigrationItemDao {
	return &NosStorageMigrationItemDao{
		group:    "default",
		table:    "nos_storage_migration_item",
		columns:  nosStorageMigrationItemColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *NosStorageMigrationItemDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *NosStorageMigrationItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *NosStorageMigrationItemDao) Columns() NosStorageMigrationItemColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *NosStorageMigrationItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *NosStorageMigrationItemDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *NosStorageMigrationItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
