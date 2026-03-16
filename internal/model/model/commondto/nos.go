package commondto

import "mime/multipart"

type NosObjectUploadInp struct {
	Driver      string `json:"driver" dc:"存储驱动，不传则用默认驱动"`
	VirtualPath string `json:"virtualPath" dc:"虚拟路径"`
	Tags        string `json:"tags" dc:"标签JSON字符串"`
	Visibility  string `json:"visibility" d:"private" dc:"可见性: private/internal/public"`
}

type NosObjectUploadItem struct {
	ObjectId       string `json:"objectId"`
	VersionNo      int    `json:"versionNo"`
	BlobId         string `json:"blobId"`
	Filename       string `json:"filename"`
	Driver         string `json:"driver"`
	StorageKey     string `json:"storageKey"`
	FileSize       int64  `json:"fileSize"`
	MimeType       string `json:"mimeType"`
	Uploaded       bool   `json:"uploaded"`
	DuplicatedBlob bool   `json:"duplicatedBlob"`
	Noop           bool   `json:"noop"`
}

type NosObjectUploadModel struct {
	Items []*NosObjectUploadItem `json:"items"`
}

type NosMultipartInitiateInp struct {
	Filename       string `json:"filename" v:"required#nos.validation.content_name.required"`
	Size           int64  `json:"size" v:"required|min:1#nos.validation.content_size.required|nos.validation.content_size.min"`
	Driver         string `json:"driver" dc:"存储驱动，不传则使用默认驱动"`
	TotalParts     int    `json:"totalParts" v:"required|between:1,10000#nos.validation.total_parts.required|nos.validation.total_parts.between"`
	TargetObjectId string `json:"targetObjectId" dc:"目标对象ID，传入则走overwrite"`
	VirtualPath    string `json:"virtualPath" dc:"虚拟路径，create时生效"`
	Tags           string `json:"tags" dc:"标签JSON字符串，create时生效"`
	Visibility     string `json:"visibility" d:"private" dc:"可见性: private/internal/public，create时生效"`
}

type NosMultipartInitiateModel struct {
	UploadId  string `json:"uploadId"`
	ObjectKey string `json:"objectKey"`
	Status    string `json:"status"`
}

type NosMultipartUploadPartInp struct {
	UploadId   string `json:"uploadId" v:"required#nos.validation.upload_id.required"`
	PartNumber int    `json:"partNumber" v:"required|min:1#nos.validation.part_number.required|nos.validation.part_number.min"`
	Size       int64  `json:"size" dc:"分片大小，不传则按上传内容大小"`
}

type NosMultipartUploadPartModel struct {
	UploadId    string  `json:"uploadId"`
	PartNumber  int     `json:"partNumber"`
	ETag        string  `json:"etag"`
	Progress    float64 `json:"progress"`
	AllUploaded bool    `json:"allUploaded"`
}

type NosMultipartCompleteInp struct {
	UploadId string `json:"uploadId" v:"required#nos.validation.upload_id.required"`
}

type NosMultipartCompleteModel struct {
	UploadId  string `json:"uploadId"`
	ObjectId  string `json:"objectId"`
	VersionNo int    `json:"versionNo"`
	BlobId    string `json:"blobId"`
	ObjectKey string `json:"objectKey"`
	Noop      bool   `json:"noop"`
}

type NosObjectURLInp struct {
	ObjectId      string `json:"objectId" v:"required#nos.validation.object_id.required"`
	VersionNo     int    `json:"versionNo" dc:"指定历史版本号，不传则当前版本"`
	AccessType    string `json:"accessType" d:"public" dc:"public/private"`
	ExpireSeconds int64  `json:"expireSeconds" d:"3600" dc:"私有URL过期秒数"`
}

type NosObjectURLModel struct {
	ObjectId  string `json:"objectId"`
	VersionNo int    `json:"versionNo"`
	URL       string `json:"url"`
}

type NosShareAccessModel struct {
	ShareCode string           `json:"shareCode"`
	Objects   []*NosObjectLite `json:"objects"`
}

type NosObjectLite struct {
	ObjectId       string `json:"objectId"`
	Name           string `json:"name"`
	Ext            string `json:"ext"`
	Filename       string `json:"filename"`
	MimeType       string `json:"mimeType"`
	FileSize       int64  `json:"fileSize"`
	CurrentVersion int    `json:"currentVersion"`
	Preview        string `json:"previewUrl"`
	Download       string `json:"downloadUrl"`
	Thumbnail      string `json:"thumbnailUrl"`
}

type NosMultipartPartFile struct {
	Content *multipart.FileHeader
}
