// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserPasskey is the golang structure of table sys_user_passkey for DAO operations like Where/Data.
type SysUserPasskey struct {
	g.Meta           `orm:"table:sys_user_passkey, do:true"`
	Id               any         // 主键ID
	UserId           any         // 用户ID
	CredentialId     any         // 凭证ID(base64url)
	PublicKey        any         // 公钥
	AttestationType  any         // 认证器声明类型
	Aaguid           any         // 认证器AAGUID
	SignCount        any         // 签名计数器
	TransportsJson   *gjson.Json // 传输方式
	DeviceType       any         // 设备类型
	BackupEligible   any         // 是否可备份
	BackupState      any         // 是否已备份
	UserVerification any         // 用户验证级别
	DisplayName      any         // 展示名称
	LastUsedAt       *gtime.Time // 最近使用时间
	Status           any         // 状态 0禁用 1启用
	CreatedAt        *gtime.Time // 创建时间
	UpdatedAt        *gtime.Time // 更新时间
}
