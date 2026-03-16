package nos

import (
	"github.com/gogf/gf/v2/frame/g"
	"iTi-FrameGo/internal/model/model/systemdto"
)

type RenameReq struct {
	g.Meta `path:"/nos/objects/{objectId}/rename" tags:"Sys-Nos" method:"post" perm:"system.nos.rename" summary:"重命名对象"`
	systemdto.NosObjectRenameInp
}

type RenameRes struct {
	g.Meta `mime:"application/json"`
}

type DeleteReq struct {
	g.Meta `path:"/nos/objects/{objectId}" tags:"Sys-Nos" method:"delete" perm:"system.nos.delete" summary:"删除对象"`
	systemdto.NosObjectDeleteInp
}

type DeleteRes struct {
	g.Meta `mime:"application/json"`
}

type UpdateVirtualPathReq struct {
	g.Meta `path:"/nos/objects/{objectId}/virtual-path" tags:"Sys-Nos" method:"post" perm:"system.nos.update" summary:"更新虚拟路径"`
	systemdto.NosObjectVirtualPathInp
}

type UpdateVirtualPathRes struct {
	g.Meta `mime:"application/json"`
}

type UpdateTagsReq struct {
	g.Meta `path:"/nos/objects/{objectId}/tags" tags:"Sys-Nos" method:"post" perm:"system.nos.update" summary:"更新标签"`
	systemdto.NosObjectTagsInp
}

type UpdateTagsRes struct {
	g.Meta `mime:"application/json"`
}

type VersionListReq struct {
	g.Meta `path:"/nos/objects/{objectId}/revisions" tags:"Sys-Nos" method:"get" perm:"system.nos.version.list" summary:"版本列表"`
	systemdto.NosRevisionQueryInp
}

type VersionListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.NosRevisionListModel
}

type RestoreVersionReq struct {
	g.Meta `path:"/nos/objects/{objectId}/revisions/{versionNo}/restore" tags:"Sys-Nos" method:"post" perm:"system.nos.version.restore" summary:"恢复版本"`
	systemdto.NosRevisionRestoreInp
}

type RestoreVersionRes struct {
	g.Meta `mime:"application/json"`
}

type CreateShareReq struct {
	g.Meta `path:"/nos/shares" tags:"Sys-Nos" method:"post" perm:"system.nos.share.create" summary:"创建分享"`
	systemdto.NosShareCreateInp
}

type CreateShareRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.NosShareModel
}

type RevokeShareReq struct {
	g.Meta `path:"/nos/shares/{shareId}/revoke" tags:"Sys-Nos" method:"post" perm:"system.nos.share.revoke" summary:"失效分享"`
	systemdto.NosShareRevokeInp
}

type RevokeShareRes struct {
	g.Meta `mime:"application/json"`
}

type CreateMigrationTaskReq struct {
	g.Meta `path:"/nos/migrations" tags:"Sys-Nos" method:"post" perm:"system.nos.migration.create" summary:"创建迁移任务"`
	systemdto.NosMigrationTaskCreateInp
}

type CreateMigrationTaskRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.NosMigrationTaskModel
}

type GetMigrationTaskReq struct {
	g.Meta `path:"/nos/migrations/{taskId}" tags:"Sys-Nos" method:"get" perm:"system.nos.migration.query" summary:"查询迁移任务"`
	systemdto.NosMigrationTaskDetailInp
}

type GetMigrationTaskRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.NosMigrationTaskDetailModel
}

type RetryMigrationTaskReq struct {
	g.Meta `path:"/nos/migrations/{taskId}/retry" tags:"Sys-Nos" method:"post" perm:"system.nos.migration.retry" summary:"重试迁移任务"`
	systemdto.NosMigrationTaskActionInp
}

type RetryMigrationTaskRes struct {
	g.Meta `mime:"application/json"`
}

type CancelMigrationTaskReq struct {
	g.Meta `path:"/nos/migrations/{taskId}/cancel" tags:"Sys-Nos" method:"post" perm:"system.nos.migration.cancel" summary:"取消迁移任务"`
	systemdto.NosMigrationTaskActionInp
}

type CancelMigrationTaskRes struct {
	g.Meta `mime:"application/json"`
}
