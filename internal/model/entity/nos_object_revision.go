// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// NosObjectRevision is the golang structure for table nos_object_revision.
type NosObjectRevision struct {
	Id               string      `json:"id"               orm:"id"                 description:"主键ID"`
	ObjectId         string      `json:"objectId"         orm:"object_id"          description:"nos_object.id"`
	VersionNo        int         `json:"versionNo"        orm:"version_no"         description:"版本号，从1递增"`
	BlobId           string      `json:"blobId"           orm:"blob_id"            description:"nos_blob.id，delete版本可为空"`
	OpType           string      `json:"opType"           orm:"op_type"            description:"操作类型 create/overwrite/restore/delete"`
	SourceRevisionId string      `json:"sourceRevisionId" orm:"source_revision_id" description:"来源版本ID，restore时记录"`
	SnapshotName     string      `json:"snapshotName"     orm:"snapshot_name"      description:"快照名称(不含扩展名)"`
	SnapshotExt      string      `json:"snapshotExt"      orm:"snapshot_ext"       description:"快照扩展名"`
	SnapshotKind     string      `json:"snapshotKind"     orm:"snapshot_kind"      description:"快照文件类型"`
	SnapshotSize     int64       `json:"snapshotSize"     orm:"snapshot_size"      description:"快照大小"`
	SnapshotMimeType string      `json:"snapshotMimeType" orm:"snapshot_mime_type" description:"快照MIME类型"`
	Remark           string      `json:"remark"           orm:"remark"             description:"备注"`
	CreatedBy        string      `json:"createdBy"        orm:"created_by"         description:"创建人ID"`
	CreatedAt        *gtime.Time `json:"createdAt"        orm:"created_at"         description:"创建时间"`
}
