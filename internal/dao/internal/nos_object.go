// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// NosObjectDao is the data access object for the table nos_object.
type NosObjectDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  NosObjectColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// NosObjectColumns defines and stores column names for the table nos_object.
type NosObjectColumns struct {
	Id                string // 主键ID
	OwnerId           string // 所属用户ID，游客为guest
	Name              string // 逻辑文件名(不含扩展名)
	Ext               string // 扩展名
	Kind              string // 文件类型 image/doc/audio/video/zip/other
	VirtualPath       string // 虚拟路径
	SlotKey           string // 逻辑槽位键(owner/path/name/ext sha256)
	Tags              string // 标签(JSON数组)
	Visibility        string // 可见性 private/internal/public
	CurrentRevisionId string // 当前版本ID
	CurrentVersionNo  string // 当前版本号
	CurrentBlobId     string // 当前Blob ID
	CurrentSize       string // 当前文件大小
	CurrentMimeType   string // 当前MIME类型
	DeleteToken       string // 删除令牌，活动对象固定为0
	DeletedAt         string // 软删除时间
	CreatedBy         string // 创建人ID
	CreatedAt         string // 创建时间
	UpdatedBy         string // 更新人ID
	UpdatedAt         string // 更新时间
}

// nosObjectColumns holds the columns for the table nos_object.
var nosObjectColumns = NosObjectColumns{
	Id:                "id",
	OwnerId:           "owner_id",
	Name:              "name",
	Ext:               "ext",
	Kind:              "kind",
	VirtualPath:       "virtual_path",
	SlotKey:           "slot_key",
	Tags:              "tags",
	Visibility:        "visibility",
	CurrentRevisionId: "current_revision_id",
	CurrentVersionNo:  "current_version_no",
	CurrentBlobId:     "current_blob_id",
	CurrentSize:       "current_size",
	CurrentMimeType:   "current_mime_type",
	DeleteToken:       "delete_token",
	DeletedAt:         "deleted_at",
	CreatedBy:         "created_by",
	CreatedAt:         "created_at",
	UpdatedBy:         "updated_by",
	UpdatedAt:         "updated_at",
}

// NewNosObjectDao creates and returns a new DAO object for table data access.
func NewNosObjectDao(handlers ...gdb.ModelHandler) *NosObjectDao {
	return &NosObjectDao{
		group:    "default",
		table:    "nos_object",
		columns:  nosObjectColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *NosObjectDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *NosObjectDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *NosObjectDao) Columns() NosObjectColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *NosObjectDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *NosObjectDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *NosObjectDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
