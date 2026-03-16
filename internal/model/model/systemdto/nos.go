package systemdto

import "github.com/gogf/gf/v2/os/gtime"

type NosObjectRenameInp struct {
	ObjectId string `json:"objectId" p:"objectId" in:"path" v:"required#nos.validation.object_id.required"`
	Name     string `json:"name" v:"required#nos.validation.object_name.required"`
}

type NosObjectDeleteInp struct {
	ObjectId string `json:"objectId" p:"objectId" in:"path" v:"required#nos.validation.object_id.required"`
}

type NosObjectVirtualPathInp struct {
	ObjectId    string `json:"objectId" p:"objectId" in:"path"`
	VirtualPath string `json:"virtualPath" dc:"虚拟路径"`
}

type NosObjectTagsInp struct {
	ObjectId string `json:"objectId" p:"objectId" in:"path" v:"required#nos.validation.object_id.required"`
	Tags     string `json:"tags" dc:"标签JSON字符串"`
}

type NosRevisionQueryInp struct {
	ObjectId string `json:"objectId" p:"objectId" in:"path" v:"required#nos.validation.object_id.required"`
}

type NosRevisionItem struct {
	Id               string      `json:"id"`
	ObjectId         string      `json:"objectId"`
	VersionNo        int         `json:"versionNo"`
	BlobId           string      `json:"blobId"`
	OpType           string      `json:"opType"`
	SourceRevisionId string      `json:"sourceRevisionId"`
	SnapshotName     string      `json:"snapshotName"`
	SnapshotExt      string      `json:"snapshotExt"`
	SnapshotKind     string      `json:"snapshotKind"`
	SnapshotSize     int64       `json:"snapshotSize"`
	SnapshotMimeType string      `json:"snapshotMimeType"`
	CreatedBy        string      `json:"createdBy"`
	CreatedAt        *gtime.Time `json:"createdAt"`
	Remark           string      `json:"remark"`
	IsCurrent        bool        `json:"isCurrent"`
}

type NosRevisionListModel struct {
	CurrentVersionNo int                `json:"currentVersionNo"`
	List             []*NosRevisionItem `json:"list"`
}

type NosRevisionRestoreInp struct {
	ObjectId  string `json:"objectId" p:"objectId" in:"path"`
	VersionNo int    `json:"versionNo" p:"versionNo" in:"path" v:"required|min:1#nos.validation.version_no.required|nos.validation.version_no.min"`
}

type NosShareCreateInp struct {
	ShareType     string   `json:"shareType" v:"required#nos.validation.share_type.required"`
	ObjectIds     []string `json:"objectIds" v:"required#nos.validation.object_ids.required"`
	Password      string   `json:"password" dc:"提取码，可选"`
	ExpiresAt     string   `json:"expiresAt" dc:"过期时间，RFC3339"`
	Permanent     bool     `json:"permanent" dc:"永久链接"`
	MaxAccess     int      `json:"maxAccess" dc:"最大访问次数，0为不限"`
	AllowDownload bool     `json:"allowDownload" d:"true"`
}

type NosShareModel struct {
	Id            string      `json:"id"`
	ShareCode     string      `json:"shareCode"`
	ShareType     string      `json:"shareType"`
	HasPassword   bool        `json:"hasPassword"`
	AllowDownload bool        `json:"allowDownload"`
	ExpiresAt     *gtime.Time `json:"expiresAt"`
	Permanent     bool        `json:"permanent"`
	Status        int         `json:"status"`
}

type NosShareRevokeInp struct {
	ShareId string `json:"shareId" p:"shareId" in:"path" v:"required#nos.validation.share_id.required"`
}

type NosMigrationTaskCreateItem struct {
	ObjectId   string `json:"objectId" v:"required#nos.validation.object_id.required"`
	RevisionId string `json:"revisionId" dc:"指定版本ID，不传则迁当前版本"`
}

type NosMigrationTaskCreateInp struct {
	SourceDriver string                        `json:"sourceDriver" v:"required#nos.validation.source_driver.required"`
	TargetDriver string                        `json:"targetDriver" v:"required#nos.validation.target_driver.required"`
	Items        []*NosMigrationTaskCreateItem `json:"items" v:"required#nos.validation.migration_items.required"`
}

type NosMigrationTaskDetailInp struct {
	TaskId string `json:"taskId" p:"taskId" in:"path" v:"required#nos.validation.task_id.required"`
}

type NosMigrationTaskActionInp struct {
	TaskId string `json:"taskId" p:"taskId" in:"path" v:"required#nos.validation.task_id.required"`
}

type NosMigrationTaskModel struct {
	Id           string      `json:"id"`
	SourceDriver string      `json:"sourceDriver"`
	TargetDriver string      `json:"targetDriver"`
	Status       string      `json:"status"`
	TotalCount   int         `json:"totalCount"`
	SuccessCount int         `json:"successCount"`
	FailCount    int         `json:"failCount"`
	CreatedBy    string      `json:"createdBy"`
	CreatedAt    *gtime.Time `json:"createdAt"`
	UpdatedAt    *gtime.Time `json:"updatedAt"`
}

type NosMigrationTaskItem struct {
	Id         string      `json:"id"`
	TaskId     string      `json:"taskId"`
	ObjectId   string      `json:"objectId"`
	RevisionId string      `json:"revisionId"`
	BlobId     string      `json:"blobId"`
	Status     string      `json:"status"`
	ErrorMsg   string      `json:"errorMsg"`
	UpdatedAt  *gtime.Time `json:"updatedAt"`
}

type NosMigrationTaskDetailModel struct {
	*NosMigrationTaskModel
	Items []*NosMigrationTaskItem `json:"items"`
}
