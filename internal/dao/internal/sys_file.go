// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysFileDao is the data access object for the table sys_file.
type SysFileDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysFileColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysFileColumns defines and stores column names for the table sys_file.
type SysFileColumns struct {
	Id         string // 主键ID
	Filename   string // 原始文件名
	FilePath   string // 文件路径
	Url        string // 文件访问地址
	FileHash   string // Hash值
	FileKey    string // 文件Key（hash+扩展名）
	MimeType   string // 扩展类型
	FileSize   string // 文件大小(bytes)
	Extension  string // 扩展名
	Kind       string // 上传类型
	Driver     string // 存储驱动 local:本地 aliyun:阿里云oss tencent:腾讯云oss等
	DriverInfo string // 驱动数据
	Metadata   string // 元数据
	Status     string // 状态：0-禁用 1-启用
	CreatedBy  string // 创建人ID
	CreatedAt  string // 创建时间
	UpdatedAt  string // 更新时间
	UpdatedBy  string // 更新人ID
	Remark     string // 备注
}

// sysFileColumns holds the columns for the table sys_file.
var sysFileColumns = SysFileColumns{
	Id:         "id",
	Filename:   "filename",
	FilePath:   "file_path",
	Url:        "url",
	FileHash:   "file_hash",
	FileKey:    "file_key",
	MimeType:   "mime_type",
	FileSize:   "file_size",
	Extension:  "extension",
	Kind:       "kind",
	Driver:     "driver",
	DriverInfo: "driver_info",
	Metadata:   "metadata",
	Status:     "status",
	CreatedBy:  "created_by",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
	UpdatedBy:  "updated_by",
	Remark:     "remark",
}

// NewSysFileDao creates and returns a new DAO object for table data access.
func NewSysFileDao(handlers ...gdb.ModelHandler) *SysFileDao {
	return &SysFileDao{
		group:    "default",
		table:    "sys_file",
		columns:  sysFileColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysFileDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysFileDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysFileDao) Columns() SysFileColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysFileDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysFileDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysFileDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
