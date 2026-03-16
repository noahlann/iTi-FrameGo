// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// NosUploadSession is the golang structure for table nos_upload_session.
type NosUploadSession struct {
	Id             string      `json:"id"             orm:"id"               description:"主键ID"`
	UploadId       string      `json:"uploadId"       orm:"upload_id"        description:"分片上传会话ID"`
	Mode           string      `json:"mode"           orm:"mode"             description:"create/overwrite"`
	TargetObjectId string      `json:"targetObjectId" orm:"target_object_id" description:"目标对象ID，overwrite时必填"`
	OwnerId        string      `json:"ownerId"        orm:"owner_id"         description:"所属用户ID，游客为guest"`
	VirtualPath    string      `json:"virtualPath"    orm:"virtual_path"     description:"虚拟路径"`
	Name           string      `json:"name"           orm:"name"             description:"逻辑文件名(不含扩展名)"`
	Ext            string      `json:"ext"            orm:"ext"              description:"扩展名"`
	Driver         string      `json:"driver"         orm:"driver"           description:"目标驱动"`
	Sha256         string      `json:"sha256"         orm:"sha256"           description:"完成后计算出的SHA256"`
	ObjectKey      string      `json:"objectKey"      orm:"object_key"       description:"目标对象键"`
	Filename       string      `json:"filename"       orm:"filename"         description:"原始文件名"`
	FileSize       int64       `json:"fileSize"       orm:"file_size"        description:"文件大小"`
	TotalParts     int         `json:"totalParts"     orm:"total_parts"      description:"总分片数"`
	Status         string      `json:"status"         orm:"status"           description:"pending/running/success/failed/canceled"`
	CreatedBy      string      `json:"createdBy"      orm:"created_by"       description:"创建人ID"`
	CreatedAt      *gtime.Time `json:"createdAt"      orm:"created_at"       description:"创建时间"`
	UpdatedAt      *gtime.Time `json:"updatedAt"      orm:"updated_at"       description:"更新时间"`
}
