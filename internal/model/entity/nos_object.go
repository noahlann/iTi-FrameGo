// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// NosObject is the golang structure for table nos_object.
type NosObject struct {
	Id                string      `json:"id"                orm:"id"                  description:"主键ID"`
	OwnerId           string      `json:"ownerId"           orm:"owner_id"            description:"所属用户ID，游客为guest"`
	Name              string      `json:"name"              orm:"name"                description:"逻辑文件名(不含扩展名)"`
	Ext               string      `json:"ext"               orm:"ext"                 description:"扩展名"`
	Kind              string      `json:"kind"              orm:"kind"                description:"文件类型 image/doc/audio/video/zip/other"`
	VirtualPath       string      `json:"virtualPath"       orm:"virtual_path"        description:"虚拟路径"`
	SlotKey           string      `json:"slotKey"           orm:"slot_key"            description:"逻辑槽位键(owner/path/name/ext sha256)"`
	Tags              *gjson.Json `json:"tags"              orm:"tags"                description:"标签(JSON数组)"`
	Visibility        string      `json:"visibility"        orm:"visibility"          description:"可见性 private/internal/public"`
	CurrentRevisionId string      `json:"currentRevisionId" orm:"current_revision_id" description:"当前版本ID"`
	CurrentVersionNo  int         `json:"currentVersionNo"  orm:"current_version_no"  description:"当前版本号"`
	CurrentBlobId     string      `json:"currentBlobId"     orm:"current_blob_id"     description:"当前Blob ID"`
	CurrentSize       int64       `json:"currentSize"       orm:"current_size"        description:"当前文件大小"`
	CurrentMimeType   string      `json:"currentMimeType"   orm:"current_mime_type"   description:"当前MIME类型"`
	DeleteToken       string      `json:"deleteToken"       orm:"delete_token"        description:"删除令牌，活动对象固定为0"`
	DeletedAt         *gtime.Time `json:"deletedAt"         orm:"deleted_at"          description:"软删除时间"`
	CreatedBy         string      `json:"createdBy"         orm:"created_by"          description:"创建人ID"`
	CreatedAt         *gtime.Time `json:"createdAt"         orm:"created_at"          description:"创建时间"`
	UpdatedBy         string      `json:"updatedBy"         orm:"updated_by"          description:"更新人ID"`
	UpdatedAt         *gtime.Time `json:"updatedAt"         orm:"updated_at"          description:"更新时间"`
}
