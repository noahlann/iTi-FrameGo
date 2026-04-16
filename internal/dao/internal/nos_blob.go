// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// NosBlobDao is the data access object for the table nos_blob.
type NosBlobDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  NosBlobColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// NosBlobColumns defines and stores column names for the table nos_blob.
type NosBlobColumns struct {
	Id           string // 主键ID
	Sha256       string // 内容SHA256
	HashVerified string // 哈希是否已服务端校验 0未校验 1已校验
	Size         string // 内容大小(bytes)
	Ext          string // 扩展名
	Kind         string // 文件类型 image/doc/audio/video/zip/other
	MimeType     string // MIME类型
	Status       string // 状态 0禁用 1启用
	CreatedBy    string // 创建人ID
	CreatedAt    string // 创建时间
	UpdatedAt    string // 更新时间
}

// nosBlobColumns holds the columns for the table nos_blob.
var nosBlobColumns = NosBlobColumns{
	Id:           "id",
	Sha256:       "sha256",
	HashVerified: "hash_verified",
	Size:         "size",
	Ext:          "ext",
	Kind:         "kind",
	MimeType:     "mime_type",
	Status:       "status",
	CreatedBy:    "created_by",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewNosBlobDao creates and returns a new DAO object for table data access.
func NewNosBlobDao(handlers ...gdb.ModelHandler) *NosBlobDao {
	return &NosBlobDao{
		group:    "default",
		table:    "nos_blob",
		columns:  nosBlobColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *NosBlobDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *NosBlobDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *NosBlobDao) Columns() NosBlobColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *NosBlobDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *NosBlobDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *NosBlobDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
