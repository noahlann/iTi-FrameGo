// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysUserSecurityDao is the data access object for the table sys_user_security.
type SysUserSecurityDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  SysUserSecurityColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// SysUserSecurityColumns defines and stores column names for the table sys_user_security.
type SysUserSecurityColumns struct {
	Id                        string // 主键ID
	UserId                    string // 用户ID
	TotpSecretEncrypted       string // 加密后的TOTP密钥
	TotpIssuer                string // TOTP发行方
	TotpLabel                 string // TOTP标签
	TotpVerifiedAt            string // TOTP启用确认时间
	PreferredStepupMethod     string // 偏好的高敏验证方式
	LastStepupAt              string // 最近高敏验证时间
	UsernameChangeCount       string // 用户名修改次数
	UsernameChangedAt         string // 最近修改用户名时间
	UsernameCooldownUntil     string // 用户名下次可修改时间
	PasswordLoginDisabled     string // 是否禁用密码登录 0否 1是
	PasswordLoginDisabledAt   string // 禁用密码登录时间
	AccountClosureStatus      string // 账号注销状态
	AccountClosureRequestedAt string // 申请注销时间
	AccountClosureEffectiveAt string // 注销生效时间
	AccountClosureCancelledAt string // 取消注销时间
	AccountClosureReason      string // 注销原因
	SecurityFlagsJson         string // 安全标记
	CreatedAt                 string // 创建时间
	UpdatedAt                 string // 更新时间
}

// sysUserSecurityColumns holds the columns for the table sys_user_security.
var sysUserSecurityColumns = SysUserSecurityColumns{
	Id:                        "id",
	UserId:                    "user_id",
	TotpSecretEncrypted:       "totp_secret_encrypted",
	TotpIssuer:                "totp_issuer",
	TotpLabel:                 "totp_label",
	TotpVerifiedAt:            "totp_verified_at",
	PreferredStepupMethod:     "preferred_stepup_method",
	LastStepupAt:              "last_stepup_at",
	UsernameChangeCount:       "username_change_count",
	UsernameChangedAt:         "username_changed_at",
	UsernameCooldownUntil:     "username_cooldown_until",
	PasswordLoginDisabled:     "password_login_disabled",
	PasswordLoginDisabledAt:   "password_login_disabled_at",
	AccountClosureStatus:      "account_closure_status",
	AccountClosureRequestedAt: "account_closure_requested_at",
	AccountClosureEffectiveAt: "account_closure_effective_at",
	AccountClosureCancelledAt: "account_closure_cancelled_at",
	AccountClosureReason:      "account_closure_reason",
	SecurityFlagsJson:         "security_flags_json",
	CreatedAt:                 "created_at",
	UpdatedAt:                 "updated_at",
}

// NewSysUserSecurityDao creates and returns a new DAO object for table data access.
func NewSysUserSecurityDao(handlers ...gdb.ModelHandler) *SysUserSecurityDao {
	return &SysUserSecurityDao{
		group:    "default",
		table:    "sys_user_security",
		columns:  sysUserSecurityColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysUserSecurityDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysUserSecurityDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysUserSecurityDao) Columns() SysUserSecurityColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysUserSecurityDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysUserSecurityDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysUserSecurityDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
