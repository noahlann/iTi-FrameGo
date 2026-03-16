// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// NosStorageMigrationTask is the golang structure for table nos_storage_migration_task.
type NosStorageMigrationTask struct {
	Id           string      `json:"id"           orm:"id"            description:"主键ID"`
	SourceDriver string      `json:"sourceDriver" orm:"source_driver" description:"源驱动"`
	TargetDriver string      `json:"targetDriver" orm:"target_driver" description:"目标驱动"`
	Status       string      `json:"status"       orm:"status"        description:"pending/running/success/failed/canceled"`
	TotalCount   int         `json:"totalCount"   orm:"total_count"   description:"总文件数"`
	SuccessCount int         `json:"successCount" orm:"success_count" description:"成功数"`
	FailCount    int         `json:"failCount"    orm:"fail_count"    description:"失败数"`
	CreatedBy    string      `json:"createdBy"    orm:"created_by"    description:"创建人ID"`
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"更新时间"`
}
