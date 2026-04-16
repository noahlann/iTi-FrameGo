// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysRoleResourceDao is the data access object for the table sys_role_resource.
type SysRoleResourceDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  SysRoleResourceColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// SysRoleResourceColumns defines and stores column names for the table sys_role_resource.
type SysRoleResourceColumns struct {
	Id            string // 主键ID
	RoleId        string // 角色ID
	RoleCode      string // 角色编码（冗余字段，便于查询）
	ResourceCode  string // 权限码
	Effect        string // 授权效果：allow/deny
	ConditionExpr string // CEL条件表达式
	ScopeMode     string // 数据范围模式
	ScopeValue    string // 数据范围扩展配置
	CreatedAt     string // 创建时间
	UpdatedAt     string // 更新时间
}

// sysRoleResourceColumns holds the columns for the table sys_role_resource.
var sysRoleResourceColumns = SysRoleResourceColumns{
	Id:            "id",
	RoleId:        "role_id",
	RoleCode:      "role_code",
	ResourceCode:  "resource_code",
	Effect:        "effect",
	ConditionExpr: "condition_expr",
	ScopeMode:     "scope_mode",
	ScopeValue:    "scope_value",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewSysRoleResourceDao creates and returns a new DAO object for table data access.
func NewSysRoleResourceDao(handlers ...gdb.ModelHandler) *SysRoleResourceDao {
	return &SysRoleResourceDao{
		group:    "default",
		table:    "sys_role_resource",
		columns:  sysRoleResourceColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysRoleResourceDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysRoleResourceDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysRoleResourceDao) Columns() SysRoleResourceColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysRoleResourceDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysRoleResourceDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysRoleResourceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
