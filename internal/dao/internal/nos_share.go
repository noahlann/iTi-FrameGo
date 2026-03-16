// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// NosShareDao is the data access object for the table nos_share.
type NosShareDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  NosShareColumns    // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// NosShareColumns defines and stores column names for the table nos_share.
type NosShareColumns struct {
	Id            string // 主键ID
	ShareCode     string // 分享码
	ShareType     string // 分享类型 external/internal/public
	PasswordHash  string // 提取码哈希(空=无密码)
	ExpiresAt     string // 过期时间
	Permanent     string // 是否永久 0否 1是
	MaxAccess     string // 最大访问次数(0不限)
	CurrentAccess string // 当前访问次数
	AllowDownload string // 是否允许下载 0否 1是
	Status        string // 状态 0禁用 1启用
	CreatedBy     string // 创建人ID
	CreatedAt     string // 创建时间
	UpdatedBy     string // 更新人ID
	UpdatedAt     string // 更新时间
}

// nosShareColumns holds the columns for the table nos_share.
var nosShareColumns = NosShareColumns{
	Id:            "id",
	ShareCode:     "share_code",
	ShareType:     "share_type",
	PasswordHash:  "password_hash",
	ExpiresAt:     "expires_at",
	Permanent:     "permanent",
	MaxAccess:     "max_access",
	CurrentAccess: "current_access",
	AllowDownload: "allow_download",
	Status:        "status",
	CreatedBy:     "created_by",
	CreatedAt:     "created_at",
	UpdatedBy:     "updated_by",
	UpdatedAt:     "updated_at",
}

// NewNosShareDao creates and returns a new DAO object for table data access.
func NewNosShareDao(handlers ...gdb.ModelHandler) *NosShareDao {
	return &NosShareDao{
		group:    "default",
		table:    "nos_share",
		columns:  nosShareColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *NosShareDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *NosShareDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *NosShareDao) Columns() NosShareColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *NosShareDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *NosShareDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *NosShareDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
