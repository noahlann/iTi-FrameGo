// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserSecurity is the golang structure of table sys_user_security for DAO operations like Where/Data.
type SysUserSecurity struct {
	g.Meta                    `orm:"table:sys_user_security, do:true"`
	Id                        any         // 主键ID
	UserId                    any         // 用户ID
	TotpSecretEncrypted       any         // 加密后的TOTP密钥
	TotpIssuer                any         // TOTP发行方
	TotpLabel                 any         // TOTP标签
	TotpVerifiedAt            *gtime.Time // TOTP启用确认时间
	PreferredStepupMethod     any         // 偏好的高敏验证方式
	LastStepupAt              *gtime.Time // 最近高敏验证时间
	UsernameChangeCount       any         // 用户名修改次数
	UsernameChangedAt         *gtime.Time // 最近修改用户名时间
	UsernameCooldownUntil     *gtime.Time // 用户名下次可修改时间
	PasswordLoginDisabled     any         // 是否禁用密码登录 0否 1是
	PasswordLoginDisabledAt   *gtime.Time // 禁用密码登录时间
	AccountClosureStatus      any         // 账号注销状态
	AccountClosureRequestedAt *gtime.Time // 申请注销时间
	AccountClosureEffectiveAt *gtime.Time // 注销生效时间
	AccountClosureCancelledAt *gtime.Time // 取消注销时间
	AccountClosureReason      any         // 注销原因
	SecurityFlagsJson         *gjson.Json // 安全标记
	CreatedAt                 *gtime.Time // 创建时间
	UpdatedAt                 *gtime.Time // 更新时间
}
