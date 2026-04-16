// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysUserPasskeyDao is the data access object for the table sys_user_passkey.
type SysUserPasskeyDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  SysUserPasskeyColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// SysUserPasskeyColumns defines and stores column names for the table sys_user_passkey.
type SysUserPasskeyColumns struct {
	Id               string // 主键ID
	UserId           string // 用户ID
	CredentialId     string // 凭证ID(base64url)
	PublicKey        string // 公钥
	AttestationType  string // 认证器声明类型
	Aaguid           string // 认证器AAGUID
	SignCount        string // 签名计数器
	TransportsJson   string // 传输方式
	DeviceType       string // 设备类型
	BackupEligible   string // 是否可备份
	BackupState      string // 是否已备份
	UserVerification string // 用户验证级别
	DisplayName      string // 展示名称
	LastUsedAt       string // 最近使用时间
	Status           string // 状态 0禁用 1启用
	CreatedAt        string // 创建时间
	UpdatedAt        string // 更新时间
}

// sysUserPasskeyColumns holds the columns for the table sys_user_passkey.
var sysUserPasskeyColumns = SysUserPasskeyColumns{
	Id:               "id",
	UserId:           "user_id",
	CredentialId:     "credential_id",
	PublicKey:        "public_key",
	AttestationType:  "attestation_type",
	Aaguid:           "aaguid",
	SignCount:        "sign_count",
	TransportsJson:   "transports_json",
	DeviceType:       "device_type",
	BackupEligible:   "backup_eligible",
	BackupState:      "backup_state",
	UserVerification: "user_verification",
	DisplayName:      "display_name",
	LastUsedAt:       "last_used_at",
	Status:           "status",
	CreatedAt:        "created_at",
	UpdatedAt:        "updated_at",
}

// NewSysUserPasskeyDao creates and returns a new DAO object for table data access.
func NewSysUserPasskeyDao(handlers ...gdb.ModelHandler) *SysUserPasskeyDao {
	return &SysUserPasskeyDao{
		group:    "default",
		table:    "sys_user_passkey",
		columns:  sysUserPasskeyColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysUserPasskeyDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysUserPasskeyDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysUserPasskeyDao) Columns() SysUserPasskeyColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysUserPasskeyDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysUserPasskeyDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysUserPasskeyDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
