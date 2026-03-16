// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// NosStorageMigrationItem is the golang structure for table nos_storage_migration_item.
type NosStorageMigrationItem struct {
	Id         string      `json:"id"         orm:"id"          description:"主键ID"`
	TaskId     string      `json:"taskId"     orm:"task_id"     description:"nos_storage_migration_task.id"`
	ObjectId   string      `json:"objectId"   orm:"object_id"   description:"nos_object.id"`
	RevisionId string      `json:"revisionId" orm:"revision_id" description:"nos_object_revision.id"`
	BlobId     string      `json:"blobId"     orm:"blob_id"     description:"nos_blob.id"`
	Status     string      `json:"status"     orm:"status"      description:"pending/running/success/failed/canceled"`
	ErrorMsg   string      `json:"errorMsg"   orm:"error_msg"   description:"失败信息"`
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:"创建时间"`
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  description:"更新时间"`
}
