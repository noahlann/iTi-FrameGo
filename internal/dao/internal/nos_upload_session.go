// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// NosUploadSessionDao is the data access object for the table nos_upload_session.
type NosUploadSessionDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  NosUploadSessionColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// NosUploadSessionColumns defines and stores column names for the table nos_upload_session.
type NosUploadSessionColumns struct {
	Id             string // 主键ID
	UploadId       string // 分片上传会话ID
	Mode           string // create/overwrite
	TargetObjectId string // 目标对象ID，overwrite时必填
	OwnerId        string // 所属用户ID，游客为guest
	VirtualPath    string // 虚拟路径
	Name           string // 逻辑文件名(不含扩展名)
	Ext            string // 扩展名
	Driver         string // 目标驱动
	Sha256         string // 完成后计算出的SHA256
	ObjectKey      string // 目标对象键
	Filename       string // 原始文件名
	FileSize       string // 文件大小
	TotalParts     string // 总分片数
	Status         string // pending/running/success/failed/canceled
	CreatedBy      string // 创建人ID
	CreatedAt      string // 创建时间
	UpdatedAt      string // 更新时间
}

// nosUploadSessionColumns holds the columns for the table nos_upload_session.
var nosUploadSessionColumns = NosUploadSessionColumns{
	Id:             "id",
	UploadId:       "upload_id",
	Mode:           "mode",
	TargetObjectId: "target_object_id",
	OwnerId:        "owner_id",
	VirtualPath:    "virtual_path",
	Name:           "name",
	Ext:            "ext",
	Driver:         "driver",
	Sha256:         "sha256",
	ObjectKey:      "object_key",
	Filename:       "filename",
	FileSize:       "file_size",
	TotalParts:     "total_parts",
	Status:         "status",
	CreatedBy:      "created_by",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewNosUploadSessionDao creates and returns a new DAO object for table data access.
func NewNosUploadSessionDao(handlers ...gdb.ModelHandler) *NosUploadSessionDao {
	return &NosUploadSessionDao{
		group:    "default",
		table:    "nos_upload_session",
		columns:  nosUploadSessionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *NosUploadSessionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *NosUploadSessionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *NosUploadSessionDao) Columns() NosUploadSessionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *NosUploadSessionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *NosUploadSessionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *NosUploadSessionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
