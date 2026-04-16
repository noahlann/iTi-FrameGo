// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysRecoveryRequestDao is the data access object for the table sys_recovery_request.
type SysRecoveryRequestDao struct {
	table    string                    // table is the underlying table name of the DAO.
	group    string                    // group is the database configuration group name of the current DAO.
	columns  SysRecoveryRequestColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler        // handlers for customized model modification.
}

// SysRecoveryRequestColumns defines and stores column names for the table sys_recovery_request.
type SysRecoveryRequestColumns struct {
	Id                 string // 主键ID
	UserId             string // 用户ID
	AccountHint        string // 账号线索
	ContactPayloadJson string // 联系方式载荷
	Reason             string // 申请原因
	AttachmentsJson    string // 附件载荷
	Status             string // 状态
	ReviewerId         string // 审核人ID
	ReviewNote         string // 审核意见
	ApprovedTicketId   string // 审批通过后的票据ID
	CreatedAt          string // 创建时间
	UpdatedAt          string // 更新时间
}

// sysRecoveryRequestColumns holds the columns for the table sys_recovery_request.
var sysRecoveryRequestColumns = SysRecoveryRequestColumns{
	Id:                 "id",
	UserId:             "user_id",
	AccountHint:        "account_hint",
	ContactPayloadJson: "contact_payload_json",
	Reason:             "reason",
	AttachmentsJson:    "attachments_json",
	Status:             "status",
	ReviewerId:         "reviewer_id",
	ReviewNote:         "review_note",
	ApprovedTicketId:   "approved_ticket_id",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
}

// NewSysRecoveryRequestDao creates and returns a new DAO object for table data access.
func NewSysRecoveryRequestDao(handlers ...gdb.ModelHandler) *SysRecoveryRequestDao {
	return &SysRecoveryRequestDao{
		group:    "default",
		table:    "sys_recovery_request",
		columns:  sysRecoveryRequestColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysRecoveryRequestDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysRecoveryRequestDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysRecoveryRequestDao) Columns() SysRecoveryRequestColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysRecoveryRequestDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysRecoveryRequestDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysRecoveryRequestDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
