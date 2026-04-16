// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysVerificationProof is the golang structure for table sys_verification_proof.
type SysVerificationProof struct {
	Id          string      `json:"id"          orm:"id"           description:"主键ID"`
	SessionId   string      `json:"sessionId"   orm:"session_id"   description:"验证会话ID"`
	ProofType   string      `json:"proofType"   orm:"proof_type"   description:"sms_code/email_code/email_link/social_state/recovery_ticket/passkey"`
	Channel     string      `json:"channel"     orm:"channel"      description:"渠道 sms/email/social/passkey"`
	Target      string      `json:"target"      orm:"target"       description:"目标主体"`
	TargetHash  string      `json:"targetHash"  orm:"target_hash"  description:"目标摘要"`
	SecretHash  string      `json:"secretHash"  orm:"secret_hash"  description:"密文摘要"`
	PayloadJson *gjson.Json `json:"payloadJson" orm:"payload_json" description:"业务载荷"`
	SendCount   int         `json:"sendCount"   orm:"send_count"   description:"发送次数"`
	FailCount   int         `json:"failCount"   orm:"fail_count"   description:"失败次数"`
	Status      string      `json:"status"      orm:"status"       description:"状态"`
	ExpiresAt   *gtime.Time `json:"expiresAt"   orm:"expires_at"   description:"过期时间"`
	UsedAt      *gtime.Time `json:"usedAt"      orm:"used_at"      description:"使用时间"`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`
}
