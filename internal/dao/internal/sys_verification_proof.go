// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysVerificationProofDao is the data access object for the table sys_verification_proof.
type SysVerificationProofDao struct {
	table    string                      // table is the underlying table name of the DAO.
	group    string                      // group is the database configuration group name of the current DAO.
	columns  SysVerificationProofColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler          // handlers for customized model modification.
}

// SysVerificationProofColumns defines and stores column names for the table sys_verification_proof.
type SysVerificationProofColumns struct {
	Id          string // 主键ID
	SessionId   string // 验证会话ID
	ProofType   string // sms_code/email_code/email_link/social_state/recovery_ticket/passkey
	Channel     string // 渠道 sms/email/social/passkey
	Target      string // 目标主体
	TargetHash  string // 目标摘要
	SecretHash  string // 密文摘要
	PayloadJson string // 业务载荷
	SendCount   string // 发送次数
	FailCount   string // 失败次数
	Status      string // 状态
	ExpiresAt   string // 过期时间
	UsedAt      string // 使用时间
	CreatedAt   string // 创建时间
	UpdatedAt   string // 更新时间
}

// sysVerificationProofColumns holds the columns for the table sys_verification_proof.
var sysVerificationProofColumns = SysVerificationProofColumns{
	Id:          "id",
	SessionId:   "session_id",
	ProofType:   "proof_type",
	Channel:     "channel",
	Target:      "target",
	TargetHash:  "target_hash",
	SecretHash:  "secret_hash",
	PayloadJson: "payload_json",
	SendCount:   "send_count",
	FailCount:   "fail_count",
	Status:      "status",
	ExpiresAt:   "expires_at",
	UsedAt:      "used_at",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewSysVerificationProofDao creates and returns a new DAO object for table data access.
func NewSysVerificationProofDao(handlers ...gdb.ModelHandler) *SysVerificationProofDao {
	return &SysVerificationProofDao{
		group:    "default",
		table:    "sys_verification_proof",
		columns:  sysVerificationProofColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysVerificationProofDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysVerificationProofDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysVerificationProofDao) Columns() SysVerificationProofColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysVerificationProofDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysVerificationProofDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysVerificationProofDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
