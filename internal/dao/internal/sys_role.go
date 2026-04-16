// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysRoleDao is the data access object for the table sys_role.
type SysRoleDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysRoleColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysRoleColumns defines and stores column names for the table sys_role.
type SysRoleColumns struct {
	Id             string // 主键ID
	ParentId       string // 父角色ID
	Level          string // 层级（1-N）
	Path           string // 路径（/id1/id2/id3/）
	Ancestors      string // 祖先ID列表（id1,id2,id3）
	Name           string // 角色名称
	Code           string // 角色编码
	DataScope      string // 数据范围
	DataScopeValue string // 数据范围扩展配置
	Desc           string // 角色描述
	Remark         string // 备注
	Sort           string // 排序
	Status         string // 状态：0-禁用 1-启用
	CreatedAt      string // 创建时间
	CreatedBy      string // 创建人ID
	UpdatedAt      string // 更新时间
	UpdatedBy      string // 更新人ID
}

// sysRoleColumns holds the columns for the table sys_role.
var sysRoleColumns = SysRoleColumns{
	Id:             "id",
	ParentId:       "parent_id",
	Level:          "level",
	Path:           "path",
	Ancestors:      "ancestors",
	Name:           "name",
	Code:           "code",
	DataScope:      "data_scope",
	DataScopeValue: "data_scope_value",
	Desc:           "desc",
	Remark:         "remark",
	Sort:           "sort",
	Status:         "status",
	CreatedAt:      "created_at",
	CreatedBy:      "created_by",
	UpdatedAt:      "updated_at",
	UpdatedBy:      "updated_by",
}

// NewSysRoleDao creates and returns a new DAO object for table data access.
func NewSysRoleDao(handlers ...gdb.ModelHandler) *SysRoleDao {
	return &SysRoleDao{
		group:    "default",
		table:    "sys_role",
		columns:  sysRoleColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysRoleDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysRoleDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysRoleDao) Columns() SysRoleColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysRoleDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysRoleDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysRoleDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
