// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserRecoveryCode is the golang structure for table sys_user_recovery_code.
type SysUserRecoveryCode struct {
	Id        string      `json:"id"        orm:"id"         description:"主键ID"`
	UserId    string      `json:"userId"    orm:"user_id"    description:"用户ID"`
	BatchNo   string      `json:"batchNo"   orm:"batch_no"   description:"批次号"`
	CodeHash  string      `json:"codeHash"  orm:"code_hash"  description:"恢复码哈希"`
	CodeMask  string      `json:"codeMask"  orm:"code_mask"  description:"恢复码脱敏值"`
	UsedAt    *gtime.Time `json:"usedAt"    orm:"used_at"    description:"使用时间"`
	Status    int         `json:"status"    orm:"status"     description:"状态 0作废 1可用 2已使用"`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`
}
