// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// NosStorageMigrationItem is the golang structure of table nos_storage_migration_item for DAO operations like Where/Data.
type NosStorageMigrationItem struct {
	g.Meta     `orm:"table:nos_storage_migration_item, do:true"`
	Id         any         // 主键ID
	TaskId     any         // nos_storage_migration_task.id
	ObjectId   any         // nos_object.id
	RevisionId any         // nos_object_revision.id
	BlobId     any         // nos_blob.id
	Status     any         // pending/running/success/failed/canceled
	ErrorMsg   any         // 失败信息
	CreatedAt  *gtime.Time // 创建时间
	UpdatedAt  *gtime.Time // 更新时间
}
