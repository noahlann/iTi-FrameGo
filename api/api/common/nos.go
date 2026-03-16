package common

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"iTi-FrameGo/internal/model/model/commondto"
)

type ObjectUploadReq struct {
	g.Meta      `path:"/nos/objects" tags:"Nos" method:"post" mime:"multipart/form-data" summary:"上传对象（支持多文件）"`
	Contents    ghttp.UploadFiles `json:"contents" type:"file" dc:"上传内容，支持多文件"`
	Driver      string            `json:"driver" dc:"存储驱动，不传则用默认驱动"`
	VirtualPath string            `json:"virtualPath" dc:"虚拟路径"`
	Tags        string            `json:"tags" dc:"标签JSON字符串"`
	Visibility  string            `json:"visibility" d:"private" dc:"可见性: private/internal/public"`
}

type ObjectUploadRes struct {
	g.Meta `mime:"application/json"`
	*commondto.NosObjectUploadModel
}

type ObjectOverwriteReq struct {
	g.Meta   `path:"/nos/objects/{objectId}/content" tags:"Nos" method:"post" mime:"multipart/form-data" summary:"覆盖对象内容"`
	ObjectId string            `json:"objectId" p:"objectId" in:"path" v:"required#nos.validation.object_id.required"`
	Content  *ghttp.UploadFile `json:"content" type:"file" dc:"内容"`
}

type ObjectOverwriteRes struct {
	g.Meta `mime:"application/json"`
	*commondto.NosObjectUploadItem
}

type MultipartInitiateReq struct {
	g.Meta `path:"/nos/uploads/multipart/initiate" tags:"Nos" method:"post" summary:"初始化分片上传"`
	commondto.NosMultipartInitiateInp
}

type MultipartInitiateRes struct {
	g.Meta `mime:"application/json"`
	*commondto.NosMultipartInitiateModel
}

type MultipartUploadPartReq struct {
	g.Meta     `path:"/nos/uploads/multipart/{uploadId}/parts/{partNumber}" tags:"Nos" method:"put" mime:"multipart/form-data" summary:"上传分片"`
	UploadId   string            `json:"uploadId" p:"uploadId" in:"path" v:"required#nos.validation.upload_id.required"`
	PartNumber int               `json:"partNumber" p:"partNumber" in:"path" v:"required|min:1#nos.validation.part_number.required|nos.validation.part_number.min"`
	Size       int64             `json:"size" dc:"分片大小，不传则按上传内容大小"`
	Content    *ghttp.UploadFile `json:"content" type:"file" dc:"分片内容"`
}

type MultipartUploadPartRes struct {
	g.Meta `mime:"application/json"`
	*commondto.NosMultipartUploadPartModel
}

type MultipartProgressReq struct {
	g.Meta   `path:"/nos/uploads/multipart/{uploadId}/progress" tags:"Nos" method:"get" summary:"分片上传进度"`
	UploadId string `json:"uploadId" p:"uploadId" in:"path" v:"required#nos.validation.upload_id.required"`
}

type MultipartProgressRes struct {
	g.Meta   `mime:"application/json"`
	UploadId string `json:"uploadId"`
	Progress any    `json:"progress"`
}

type MultipartCompleteReq struct {
	g.Meta   `path:"/nos/uploads/multipart/{uploadId}/complete" tags:"Nos" method:"post" summary:"完成分片上传"`
	UploadId string `json:"uploadId" p:"uploadId" in:"path" v:"required#nos.validation.upload_id.required"`
}

type MultipartCompleteRes struct {
	g.Meta `mime:"application/json"`
	*commondto.NosMultipartCompleteModel
}

type MultipartAbortReq struct {
	g.Meta   `path:"/nos/uploads/multipart/{uploadId}" tags:"Nos" method:"delete" summary:"取消分片上传"`
	UploadId string `json:"uploadId" p:"uploadId" in:"path" v:"required#nos.validation.upload_id.required"`
}

type MultipartAbortRes struct {
	g.Meta `mime:"application/json"`
}

type ObjectPreviewReq struct {
	g.Meta    `path:"/nos/objects/{objectId}/preview" tags:"Nos" method:"get" summary:"对象预览"`
	ObjectId  string `json:"objectId" p:"objectId" in:"path" v:"required#nos.validation.object_id.required"`
	VersionNo int    `json:"versionNo" dc:"指定历史版本号，不传则当前版本"`
}

type ObjectPreviewRes struct {
	g.Meta `mime:"*/*" dc:"返回文件流，Content-Type根据文件类型动态设置"`
}

type ObjectDownloadReq struct {
	g.Meta    `path:"/nos/objects/{objectId}/download" tags:"Nos" method:"get" summary:"对象下载"`
	ObjectId  string `json:"objectId" p:"objectId" in:"path" v:"required#nos.validation.object_id.required"`
	VersionNo int    `json:"versionNo" dc:"指定历史版本号，不传则当前版本"`
	Filename  string `json:"filename" dc:"下载文件名（可选，不传则使用对象文件名）"`
}

type ObjectDownloadRes struct {
	g.Meta `mime:"application/octet-stream" dc:"返回文件流，Content-Disposition设置为attachment"`
}

type ObjectThumbnailReq struct {
	g.Meta    `path:"/nos/objects/{objectId}/thumbnail" tags:"Nos" method:"get" summary:"对象缩略图"`
	ObjectId  string `json:"objectId" p:"objectId" in:"path" v:"required#nos.validation.object_id.required"`
	VersionNo int    `json:"versionNo" dc:"指定历史版本号，不传则当前版本"`
	Width     int    `json:"w" d:"200" v:"between:1,2000#nos.validation.thumbnail.width.between" dc:"缩略图宽度"`
	Height    int    `json:"h" d:"200" v:"between:1,2000#nos.validation.thumbnail.height.between" dc:"缩略图高度"`
	Quality   int    `json:"quality" d:"80" v:"between:1,100#nos.validation.thumbnail.quality.between" dc:"图片质量（1-100）"`
}

type ObjectThumbnailRes struct {
	g.Meta `mime:"image/*" dc:"返回缩略图文件流，Content-Type根据图片格式设置"`
}

type ObjectURLReq struct {
	g.Meta        `path:"/nos/objects/{objectId}/url" tags:"Nos" method:"get" summary:"获取对象访问URL"`
	ObjectId      string `json:"objectId" p:"objectId" in:"path" v:"required#nos.validation.object_id.required"`
	VersionNo     int    `json:"versionNo" dc:"指定历史版本号，不传则当前版本"`
	AccessType    string `json:"accessType" d:"public" dc:"public/private"`
	ExpireSeconds int64  `json:"expireSeconds" d:"3600" dc:"过期秒数"`
}

type ObjectURLRes struct {
	g.Meta `mime:"application/json"`
	*commondto.NosObjectURLModel
}

type ShareAccessReq struct {
	g.Meta    `path:"/nos/shares/{shareCode}/access" tags:"Nos" method:"post" summary:"访问分享"`
	ShareCode string `json:"shareCode" p:"shareCode" in:"path" v:"required"`
	Password  string `json:"password" dc:"提取码"`
}

type ShareAccessRes struct {
	g.Meta `mime:"application/json"`
	*commondto.NosShareAccessModel
}
