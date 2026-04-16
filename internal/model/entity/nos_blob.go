// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// NosBlob is the golang structure for table nos_blob.
type NosBlob struct {
	Id           string      `json:"id"           orm:"id"            description:"主键ID"`
	Sha256       string      `json:"sha256"       orm:"sha256"        description:"内容SHA256"`
	HashVerified int         `json:"hashVerified" orm:"hash_verified" description:"哈希是否已服务端校验 0未校验 1已校验"`
	Size         int64       `json:"size"         orm:"size"          description:"内容大小(bytes)"`
	Ext          string      `json:"ext"          orm:"ext"           description:"扩展名"`
	Kind         string      `json:"kind"         orm:"kind"          description:"文件类型 image/doc/audio/video/zip/other"`
	MimeType     string      `json:"mimeType"     orm:"mime_type"     description:"MIME类型"`
	Status       int         `json:"status"       orm:"status"        description:"状态 0禁用 1启用"`
	CreatedBy    string      `json:"createdBy"    orm:"created_by"    description:"创建人ID"`
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`
}
