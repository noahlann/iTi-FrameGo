// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysAuditLogDao is the data access object for the table sys_audit_log.
type SysAuditLogDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  SysAuditLogColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// SysAuditLogColumns defines and stores column names for the table sys_audit_log.
type SysAuditLogColumns struct {
	Id               string // 主键ID
	TraceId          string // 追踪ID（关联请求链路）
	Module           string // 模块（USER/ROLE/PERMISSION/DATA/SYSTEM/AUTH）
	Action           string // 操作（CREATE/UPDATE/DELETE/GRANT/REVOKE/EXPORT/VIEW）
	Level            string // 审计级别：1-信息 2-警告 3-严重 4-安全
	RiskLevel        string // 风险等级（LOW/MEDIUM/HIGH/CRITICAL）
	OperatorId       string // 操作人ID
	OperatorName     string // 操作人名称
	OperatorType     string // 操作人类型（USER/SYSTEM/API）
	OperatorIp       string // 操作IP
	OperatorLocation string // 操作地点（省市区）
	TargetType       string // 目标类型（user/role/permission/config/data）
	TargetId         string // 目标ID
	TargetName       string // 目标名称
	TargetLabel      string // 目标标签（便于搜索）
	OperationDesc    string // 操作描述
	OldValue         string // 变更前数据（脱敏后）
	NewValue         string // 变更后数据（脱敏后）
	Diff             string // 差异数据
	Reason           string // 操作原因/备注
	BusinessId       string // 关联业务ID（工单、审批单等）
	ExtraData        string // 扩展数据
	Tags             string // 标签（逗号分隔）
	UserAgent        string // 用户代理
	Status           string // 状态：1-成功 2-失败
	ErrorMsg         string // 错误信息
	Duration         string // 操作耗时（毫秒）
	CreatedAt        string // 创建时间
	UpdatedAt        string // 更新时间
}

// sysAuditLogColumns holds the columns for the table sys_audit_log.
var sysAuditLogColumns = SysAuditLogColumns{
	Id:               "id",
	TraceId:          "trace_id",
	Module:           "module",
	Action:           "action",
	Level:            "level",
	RiskLevel:        "risk_level",
	OperatorId:       "operator_id",
	OperatorName:     "operator_name",
	OperatorType:     "operator_type",
	OperatorIp:       "operator_ip",
	OperatorLocation: "operator_location",
	TargetType:       "target_type",
	TargetId:         "target_id",
	TargetName:       "target_name",
	TargetLabel:      "target_label",
	OperationDesc:    "operation_desc",
	OldValue:         "old_value",
	NewValue:         "new_value",
	Diff:             "diff",
	Reason:           "reason",
	BusinessId:       "business_id",
	ExtraData:        "extra_data",
	Tags:             "tags",
	UserAgent:        "user_agent",
	Status:           "status",
	ErrorMsg:         "error_msg",
	Duration:         "duration",
	CreatedAt:        "created_at",
	UpdatedAt:        "updated_at",
}

// NewSysAuditLogDao creates and returns a new DAO object for table data access.
func NewSysAuditLogDao(handlers ...gdb.ModelHandler) *SysAuditLogDao {
	return &SysAuditLogDao{
		group:    "default",
		table:    "sys_audit_log",
		columns:  sysAuditLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysAuditLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysAuditLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysAuditLogDao) Columns() SysAuditLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysAuditLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysAuditLogDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysAuditLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
