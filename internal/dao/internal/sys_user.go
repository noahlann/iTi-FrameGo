// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysUserDao is the data access object for the table sys_user.
type SysUserDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysUserColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysUserColumns defines and stores column names for the table sys_user.
type SysUserColumns struct {
	Id                 string // 主键ID
	Type               string // 用户类型
	Username           string // 用户名
	Phone              string // 手机号码
	PhoneVerifiedAt    string // 手机验证时间
	Email              string // 邮箱
	EmailVerifiedAt    string // 邮箱验证时间
	Password           string // 密码
	PasswordUpdatedAt  string // 密码最近更新时间
	Realname           string // 真实姓名
	Avatar             string // 头像
	Bio                string // 个人简介
	Gender             string // 性别
	Status             string // 状态：0-禁用 1-启用
	ActivatedAt        string // 账号激活时间
	ActivationRequired string // 是否需要激活 0否 1是
	MfaEnabled         string // 是否启用二次验证 0否 1是
	LastLoginAt        string // 最近登录时间
	LastLoginMethod    string // 最近登录方式
	RegisterSource     string // 注册来源
	CreatedAt          string // 创建时间
	UpdatedAt          string // 更新时间
	Desc               string // 描述
	Remark             string // 备注
}

// sysUserColumns holds the columns for the table sys_user.
var sysUserColumns = SysUserColumns{
	Id:                 "id",
	Type:               "type",
	Username:           "username",
	Phone:              "phone",
	PhoneVerifiedAt:    "phone_verified_at",
	Email:              "email",
	EmailVerifiedAt:    "email_verified_at",
	Password:           "password",
	PasswordUpdatedAt:  "password_updated_at",
	Realname:           "realname",
	Avatar:             "avatar",
	Bio:                "bio",
	Gender:             "gender",
	Status:             "status",
	ActivatedAt:        "activated_at",
	ActivationRequired: "activation_required",
	MfaEnabled:         "mfa_enabled",
	LastLoginAt:        "last_login_at",
	LastLoginMethod:    "last_login_method",
	RegisterSource:     "register_source",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
	Desc:               "desc",
	Remark:             "remark",
}

// NewSysUserDao creates and returns a new DAO object for table data access.
func NewSysUserDao(handlers ...gdb.ModelHandler) *SysUserDao {
	return &SysUserDao{
		group:    "default",
		table:    "sys_user",
		columns:  sysUserColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysUserDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysUserDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysUserDao) Columns() SysUserColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysUserDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysUserDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysUserDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
