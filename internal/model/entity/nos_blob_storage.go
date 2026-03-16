// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// NosBlobStorage is the golang structure for table nos_blob_storage.
type NosBlobStorage struct {
	Id          string      `json:"id"          orm:"id"           description:"主键ID"`
	BlobId      string      `json:"blobId"      orm:"blob_id"      description:"nos_blob.id"`
	Driver      string      `json:"driver"      orm:"driver"       description:"存储驱动 local/oss/cos/minio/qiniu/ucloud"`
	Bucket      string      `json:"bucket"      orm:"bucket"       description:"桶/容器/域标识"`
	StorageKey  string      `json:"storageKey"  orm:"storage_key"  description:"对象键"`
	RealPath    string      `json:"realPath"    orm:"real_path"    description:"本地真实路径，云驱动为空"`
	StorageMeta *gjson.Json `json:"storageMeta" orm:"storage_meta" description:"存储元数据"`
	IsPrimary   int         `json:"isPrimary"   orm:"is_primary"   description:"是否主落点 0否 1是"`
	Status      int         `json:"status"      orm:"status"       description:"状态 0禁用 1启用"`
	VerifiedAt  *gtime.Time `json:"verifiedAt"  orm:"verified_at"  description:"验证时间"`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:"创建时间"`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:"更新时间"`
}
