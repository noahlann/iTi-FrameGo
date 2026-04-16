// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserRecoveryCode is the golang structure of table sys_user_recovery_code for DAO operations like Where/Data.
type SysUserRecoveryCode struct {
	g.Meta    `orm:"table:sys_user_recovery_code, do:true"`
	Id        any         // 主键ID
	UserId    any         // 用户ID
	BatchNo   any         // 批次号
	CodeHash  any         // 恢复码哈希
	CodeMask  any         // 恢复码脱敏值
	UsedAt    *gtime.Time // 使用时间
	Status    any         // 状态 0作废 1可用 2已使用
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
}
