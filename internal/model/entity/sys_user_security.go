// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserSecurity is the golang structure for table sys_user_security.
type SysUserSecurity struct {
	Id                        string      `json:"id"                        orm:"id"                           description:"主键ID"`
	UserId                    string      `json:"userId"                    orm:"user_id"                      description:"用户ID"`
	TotpSecretEncrypted       string      `json:"totpSecretEncrypted"       orm:"totp_secret_encrypted"        description:"加密后的TOTP密钥"`
	TotpIssuer                string      `json:"totpIssuer"                orm:"totp_issuer"                  description:"TOTP发行方"`
	TotpLabel                 string      `json:"totpLabel"                 orm:"totp_label"                   description:"TOTP标签"`
	TotpVerifiedAt            *gtime.Time `json:"totpVerifiedAt"            orm:"totp_verified_at"             description:"TOTP启用确认时间"`
	PreferredStepupMethod     string      `json:"preferredStepupMethod"     orm:"preferred_stepup_method"      description:"偏好的高敏验证方式"`
	LastStepupAt              *gtime.Time `json:"lastStepupAt"              orm:"last_stepup_at"               description:"最近高敏验证时间"`
	UsernameChangeCount       int         `json:"usernameChangeCount"       orm:"username_change_count"        description:"用户名修改次数"`
	UsernameChangedAt         *gtime.Time `json:"usernameChangedAt"         orm:"username_changed_at"          description:"最近修改用户名时间"`
	UsernameCooldownUntil     *gtime.Time `json:"usernameCooldownUntil"     orm:"username_cooldown_until"      description:"用户名下次可修改时间"`
	PasswordLoginDisabled     int         `json:"passwordLoginDisabled"     orm:"password_login_disabled"      description:"是否禁用密码登录 0否 1是"`
	PasswordLoginDisabledAt   *gtime.Time `json:"passwordLoginDisabledAt"   orm:"password_login_disabled_at"   description:"禁用密码登录时间"`
	AccountClosureStatus      string      `json:"accountClosureStatus"      orm:"account_closure_status"       description:"账号注销状态"`
	AccountClosureRequestedAt *gtime.Time `json:"accountClosureRequestedAt" orm:"account_closure_requested_at" description:"申请注销时间"`
	AccountClosureEffectiveAt *gtime.Time `json:"accountClosureEffectiveAt" orm:"account_closure_effective_at" description:"注销生效时间"`
	AccountClosureCancelledAt *gtime.Time `json:"accountClosureCancelledAt" orm:"account_closure_cancelled_at" description:"取消注销时间"`
	AccountClosureReason      string      `json:"accountClosureReason"      orm:"account_closure_reason"       description:"注销原因"`
	SecurityFlagsJson         *gjson.Json `json:"securityFlagsJson"         orm:"security_flags_json"          description:"安全标记"`
	CreatedAt                 *gtime.Time `json:"createdAt"                 orm:"created_at"                   description:"创建时间"`
	UpdatedAt                 *gtime.Time `json:"updatedAt"                 orm:"updated_at"                   description:"更新时间"`
}
