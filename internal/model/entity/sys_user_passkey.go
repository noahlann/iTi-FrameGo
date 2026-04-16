// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserPasskey is the golang structure for table sys_user_passkey.
type SysUserPasskey struct {
	Id               string      `json:"id"               orm:"id"                description:"主键ID"`
	UserId           string      `json:"userId"           orm:"user_id"           description:"用户ID"`
	CredentialId     string      `json:"credentialId"     orm:"credential_id"     description:"凭证ID(base64url)"`
	PublicKey        string      `json:"publicKey"        orm:"public_key"        description:"公钥"`
	AttestationType  string      `json:"attestationType"  orm:"attestation_type"  description:"认证器声明类型"`
	Aaguid           string      `json:"aaguid"           orm:"aaguid"            description:"认证器AAGUID"`
	SignCount        int64       `json:"signCount"        orm:"sign_count"        description:"签名计数器"`
	TransportsJson   *gjson.Json `json:"transportsJson"   orm:"transports_json"   description:"传输方式"`
	DeviceType       string      `json:"deviceType"       orm:"device_type"       description:"设备类型"`
	BackupEligible   int         `json:"backupEligible"   orm:"backup_eligible"   description:"是否可备份"`
	BackupState      int         `json:"backupState"      orm:"backup_state"      description:"是否已备份"`
	UserVerification string      `json:"userVerification" orm:"user_verification" description:"用户验证级别"`
	DisplayName      string      `json:"displayName"      orm:"display_name"      description:"展示名称"`
	LastUsedAt       *gtime.Time `json:"lastUsedAt"       orm:"last_used_at"      description:"最近使用时间"`
	Status           int         `json:"status"           orm:"status"            description:"状态 0禁用 1启用"`
	CreatedAt        *gtime.Time `json:"createdAt"        orm:"created_at"        description:"创建时间"`
	UpdatedAt        *gtime.Time `json:"updatedAt"        orm:"updated_at"        description:"更新时间"`
}
