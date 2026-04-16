// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysVerificationProof is the golang structure of table sys_verification_proof for DAO operations like Where/Data.
type SysVerificationProof struct {
	g.Meta      `orm:"table:sys_verification_proof, do:true"`
	Id          any         // 主键ID
	SessionId   any         // 验证会话ID
	ProofType   any         // sms_code/email_code/email_link/social_state/recovery_ticket/passkey
	Channel     any         // 渠道 sms/email/social/passkey
	Target      any         // 目标主体
	TargetHash  any         // 目标摘要
	SecretHash  any         // 密文摘要
	PayloadJson *gjson.Json // 业务载荷
	SendCount   any         // 发送次数
	FailCount   any         // 失败次数
	Status      any         // 状态
	ExpiresAt   *gtime.Time // 过期时间
	UsedAt      *gtime.Time // 使用时间
	CreatedAt   *gtime.Time // 创建时间
	UpdatedAt   *gtime.Time // 更新时间
}
