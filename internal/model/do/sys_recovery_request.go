// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRecoveryRequest is the golang structure of table sys_recovery_request for DAO operations like Where/Data.
type SysRecoveryRequest struct {
	g.Meta             `orm:"table:sys_recovery_request, do:true"`
	Id                 any         // 主键ID
	UserId             any         // 用户ID
	AccountHint        any         // 账号线索
	ContactPayloadJson *gjson.Json // 联系方式载荷
	Reason             any         // 申请原因
	AttachmentsJson    *gjson.Json // 附件载荷
	Status             any         // 状态
	ReviewerId         any         // 审核人ID
	ReviewNote         any         // 审核意见
	ApprovedTicketId   any         // 审批通过后的票据ID
	CreatedAt          *gtime.Time // 创建时间
	UpdatedAt          *gtime.Time // 更新时间
}
