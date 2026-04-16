// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysUserRecoveryCodeDao is the data access object for the table sys_user_recovery_code.
type SysUserRecoveryCodeDao struct {
	table    string                     // table is the underlying table name of the DAO.
	group    string                     // group is the database configuration group name of the current DAO.
	columns  SysUserRecoveryCodeColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler         // handlers for customized model modification.
}

// SysUserRecoveryCodeColumns defines and stores column names for the table sys_user_recovery_code.
type SysUserRecoveryCodeColumns struct {
	Id        string // 主键ID
	UserId    string // 用户ID
	BatchNo   string // 批次号
	CodeHash  string // 恢复码哈希
	CodeMask  string // 恢复码脱敏值
	UsedAt    string // 使用时间
	Status    string // 状态 0作废 1可用 2已使用
	CreatedAt string // 创建时间
	UpdatedAt string // 更新时间
}

// sysUserRecoveryCodeColumns holds the columns for the table sys_user_recovery_code.
var sysUserRecoveryCodeColumns = SysUserRecoveryCodeColumns{
	Id:        "id",
	UserId:    "user_id",
	BatchNo:   "batch_no",
	CodeHash:  "code_hash",
	CodeMask:  "code_mask",
	UsedAt:    "used_at",
	Status:    "status",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewSysUserRecoveryCodeDao creates and returns a new DAO object for table data access.
func NewSysUserRecoveryCodeDao(handlers ...gdb.ModelHandler) *SysUserRecoveryCodeDao {
	return &SysUserRecoveryCodeDao{
		group:    "default",
		table:    "sys_user_recovery_code",
		columns:  sysUserRecoveryCodeColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysUserRecoveryCodeDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysUserRecoveryCodeDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysUserRecoveryCodeDao) Columns() SysUserRecoveryCodeColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysUserRecoveryCodeDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysUserRecoveryCodeDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysUserRecoveryCodeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
