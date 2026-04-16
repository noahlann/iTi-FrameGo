// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysUserAttributeDao is the data access object for the table sys_user_attribute.
type SysUserAttributeDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  SysUserAttributeColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// SysUserAttributeColumns defines and stores column names for the table sys_user_attribute.
type SysUserAttributeColumns struct {
	Id                  string // 标识
	UserId              string // 用户ID
	AttrGroup           string // 属性分组(如: teacher,custom)
	AttrKey             string // 属性键
	AttrValue           string // 属性值
	AttrType            string // 值类型(string/int/float/bool/json/encrypted)
	Description         string // 属性描述
	SelfServiceEditable string // 是否允许用户自助编辑
	Sort                string // 排序
	CreatedAt           string // 创建时间
	UpdatedAt           string // 更新时间
	Remark              string // 备注
	CreatedBy           string // 创建人
	UpdatedBy           string // 更新人
}

// sysUserAttributeColumns holds the columns for the table sys_user_attribute.
var sysUserAttributeColumns = SysUserAttributeColumns{
	Id:                  "id",
	UserId:              "user_id",
	AttrGroup:           "attr_group",
	AttrKey:             "attr_key",
	AttrValue:           "attr_value",
	AttrType:            "attr_type",
	Description:         "description",
	SelfServiceEditable: "self_service_editable",
	Sort:                "sort",
	CreatedAt:           "created_at",
	UpdatedAt:           "updated_at",
	Remark:              "remark",
	CreatedBy:           "created_by",
	UpdatedBy:           "updated_by",
}

// NewSysUserAttributeDao creates and returns a new DAO object for table data access.
func NewSysUserAttributeDao(handlers ...gdb.ModelHandler) *SysUserAttributeDao {
	return &SysUserAttributeDao{
		group:    "default",
		table:    "sys_user_attribute",
		columns:  sysUserAttributeColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysUserAttributeDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysUserAttributeDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysUserAttributeDao) Columns() SysUserAttributeColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysUserAttributeDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysUserAttributeDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysUserAttributeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
