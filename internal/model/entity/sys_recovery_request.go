// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysRecoveryRequest is the golang structure for table sys_recovery_request.
type SysRecoveryRequest struct {
	Id                 string      `json:"id"                 orm:"id"                   description:"主键ID"`
	UserId             string      `json:"userId"             orm:"user_id"              description:"用户ID"`
	AccountHint        string      `json:"accountHint"        orm:"account_hint"         description:"账号线索"`
	ContactPayloadJson *gjson.Json `json:"contactPayloadJson" orm:"contact_payload_json" description:"联系方式载荷"`
	Reason             string      `json:"reason"             orm:"reason"               description:"申请原因"`
	AttachmentsJson    *gjson.Json `json:"attachmentsJson"    orm:"attachments_json"     description:"附件载荷"`
	Status             string      `json:"status"             orm:"status"               description:"状态"`
	ReviewerId         string      `json:"reviewerId"         orm:"reviewer_id"          description:"审核人ID"`
	ReviewNote         string      `json:"reviewNote"         orm:"review_note"          description:"审核意见"`
	ApprovedTicketId   string      `json:"approvedTicketId"   orm:"approved_ticket_id"   description:"审批通过后的票据ID"`
	CreatedAt          *gtime.Time `json:"createdAt"          orm:"created_at"           description:"创建时间"`
	UpdatedAt          *gtime.Time `json:"updatedAt"          orm:"updated_at"           description:"更新时间"`
}
