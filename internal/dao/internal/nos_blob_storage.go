// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// NosBlobStorageDao is the data access object for the table nos_blob_storage.
type NosBlobStorageDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  NosBlobStorageColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// NosBlobStorageColumns defines and stores column names for the table nos_blob_storage.
type NosBlobStorageColumns struct {
	Id          string // 主键ID
	BlobId      string // nos_blob.id
	Driver      string // 存储驱动 local/oss/cos/minio/qiniu/ucloud
	Bucket      string // 桶/容器/域标识
	StorageKey  string // 对象键
	RealPath    string // 本地真实路径，云驱动为空
	StorageMeta string // 存储元数据
	IsPrimary   string // 是否主落点 0否 1是
	Status      string // 状态 0禁用 1启用
	VerifiedAt  string // 验证时间
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
}

// nosBlobStorageColumns holds the columns for the table nos_blob_storage.
var nosBlobStorageColumns = NosBlobStorageColumns{
	Id:          "id",
	BlobId:      "blob_id",
	Driver:      "driver",
	Bucket:      "bucket",
	StorageKey:  "storage_key",
	RealPath:    "real_path",
	StorageMeta: "storage_meta",
	IsPrimary:   "is_primary",
	Status:      "status",
	VerifiedAt:  "verified_at",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewNosBlobStorageDao creates and returns a new DAO object for table data access.
func NewNosBlobStorageDao(handlers ...gdb.ModelHandler) *NosBlobStorageDao {
	return &NosBlobStorageDao{
		group:    "default",
		table:    "nos_blob_storage",
		columns:  nosBlobStorageColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *NosBlobStorageDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *NosBlobStorageDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *NosBlobStorageDao) Columns() NosBlobStorageColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *NosBlobStorageDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *NosBlobStorageDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *NosBlobStorageDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
