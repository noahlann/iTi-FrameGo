// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysVerificationSessionDao is the data access object for the table sys_verification_session.
type SysVerificationSessionDao struct {
	table    string                        // table is the underlying table name of the DAO.
	group    string                        // group is the database configuration group name of the current DAO.
	columns  SysVerificationSessionColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler            // handlers for customized model modification.
}

// SysVerificationSessionColumns defines and stores column names for the table sys_verification_session.
type SysVerificationSessionColumns struct {
	Id                string // 主键ID
	Scene             string // 场景
	Category          string // 类别 bot/proof/stepup/operation
	UserId            string // 用户ID
	SubjectKey        string // 主体键
	RiskLevel         string // 风险等级
	MethodsJson       string // 候选验证方法
	StateJson         string // 会话状态
	ProviderKey       string // 验证提供商
	RequestIp         string // 请求IP
	DeviceFingerprint string // 设备指纹
	Ua                string // 客户端UA
	Status            string // 状态
	ExpiresAt         string // 过期时间
	VerifiedAt        string // 通过时间
	ConsumedAt        string // 消费时间
	CreatedAt         string // 创建时间
	UpdatedAt         string // 更新时间
}

// sysVerificationSessionColumns holds the columns for the table sys_verification_session.
var sysVerificationSessionColumns = SysVerificationSessionColumns{
	Id:                "id",
	Scene:             "scene",
	Category:          "category",
	UserId:            "user_id",
	SubjectKey:        "subject_key",
	RiskLevel:         "risk_level",
	MethodsJson:       "methods_json",
	StateJson:         "state_json",
	ProviderKey:       "provider_key",
	RequestIp:         "request_ip",
	DeviceFingerprint: "device_fingerprint",
	Ua:                "ua",
	Status:            "status",
	ExpiresAt:         "expires_at",
	VerifiedAt:        "verified_at",
	ConsumedAt:        "consumed_at",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
}

// NewSysVerificationSessionDao creates and returns a new DAO object for table data access.
func NewSysVerificationSessionDao(handlers ...gdb.ModelHandler) *SysVerificationSessionDao {
	return &SysVerificationSessionDao{
		group:    "default",
		table:    "sys_verification_session",
		columns:  sysVerificationSessionColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysVerificationSessionDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysVerificationSessionDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysVerificationSessionDao) Columns() SysVerificationSessionColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysVerificationSessionDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysVerificationSessionDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysVerificationSessionDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
