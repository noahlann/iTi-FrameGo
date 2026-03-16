// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// NosShare is the golang structure for table nos_share.
type NosShare struct {
	Id            string      `json:"id"            orm:"id"             description:"主键ID"`
	ShareCode     string      `json:"shareCode"     orm:"share_code"     description:"分享码"`
	ShareType     string      `json:"shareType"     orm:"share_type"     description:"分享类型 external/internal/public"`
	PasswordHash  string      `json:"passwordHash"  orm:"password_hash"  description:"提取码哈希(空=无密码)"`
	ExpiresAt     *gtime.Time `json:"expiresAt"     orm:"expires_at"     description:"过期时间"`
	Permanent     int         `json:"permanent"     orm:"permanent"      description:"是否永久 0否 1是"`
	MaxAccess     int         `json:"maxAccess"     orm:"max_access"     description:"最大访问次数(0不限)"`
	CurrentAccess int         `json:"currentAccess" orm:"current_access" description:"当前访问次数"`
	AllowDownload int         `json:"allowDownload" orm:"allow_download" description:"是否允许下载 0否 1是"`
	Status        int         `json:"status"        orm:"status"         description:"状态 0禁用 1启用"`
	CreatedBy     string      `json:"createdBy"     orm:"created_by"     description:"创建人ID"`
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     description:"创建时间"`
	UpdatedBy     string      `json:"updatedBy"     orm:"updated_by"     description:"更新人ID"`
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     description:"更新时间"`
}
