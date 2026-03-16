// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// NosObjectRevisionDao is the data access object for the table nos_object_revision.
type NosObjectRevisionDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  NosObjectRevisionColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// NosObjectRevisionColumns defines and stores column names for the table nos_object_revision.
type NosObjectRevisionColumns struct {
	Id               string // 主键ID
	ObjectId         string // nos_object.id
	VersionNo        string // 版本号，从1递增
	BlobId           string // nos_blob.id，delete版本可为空
	OpType           string // 操作类型 create/overwrite/restore/delete
	SourceRevisionId string // 来源版本ID，restore时记录
	SnapshotName     string // 快照名称(不含扩展名)
	SnapshotExt      string // 快照扩展名
	SnapshotKind     string // 快照文件类型
	SnapshotSize     string // 快照大小
	SnapshotMimeType string // 快照MIME类型
	Remark           string // 备注
	CreatedBy        string // 创建人ID
	CreatedAt        string // 创建时间
}

// nosObjectRevisionColumns holds the columns for the table nos_object_revision.
var nosObjectRevisionColumns = NosObjectRevisionColumns{
	Id:               "id",
	ObjectId:         "object_id",
	VersionNo:        "version_no",
	BlobId:           "blob_id",
	OpType:           "op_type",
	SourceRevisionId: "source_revision_id",
	SnapshotName:     "snapshot_name",
	SnapshotExt:      "snapshot_ext",
	SnapshotKind:     "snapshot_kind",
	SnapshotSize:     "snapshot_size",
	SnapshotMimeType: "snapshot_mime_type",
	Remark:           "remark",
	CreatedBy:        "created_by",
	CreatedAt:        "created_at",
}

// NewNosObjectRevisionDao creates and returns a new DAO object for table data access.
func NewNosObjectRevisionDao(handlers ...gdb.ModelHandler) *NosObjectRevisionDao {
	return &NosObjectRevisionDao{
		group:    "default",
		table:    "nos_object_revision",
		columns:  nosObjectRevisionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *NosObjectRevisionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *NosObjectRevisionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *NosObjectRevisionDao) Columns() NosObjectRevisionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *NosObjectRevisionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *NosObjectRevisionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *NosObjectRevisionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
