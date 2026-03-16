// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// NosStorageMigrationTask is the golang structure of table nos_storage_migration_task for DAO operations like Where/Data.
type NosStorageMigrationTask struct {
	g.Meta       `orm:"table:nos_storage_migration_task, do:true"`
	Id           any         // 主键ID
	SourceDriver any         // 源驱动
	TargetDriver any         // 目标驱动
	Status       any         // pending/running/success/failed/canceled
	TotalCount   any         // 总文件数
	SuccessCount any         // 成功数
	FailCount    any         // 失败数
	CreatedBy    any         // 创建人ID
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 更新时间
}
