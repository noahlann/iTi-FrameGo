package storager

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// TempFileInfo 临时文件信息
type TempFileInfo struct {
	FilePath  string      // 文件路径
	CreatedAt *gtime.Time // 创建时间
	ExpireAt  *gtime.Time // 过期时间
}

// FileMeta 文件元数据
type FileMeta struct {
	Filename string `json:"filename"` // 原始文件名
	Size     int64  `json:"size"`     // 文件大小（字节）
	Kind     string `json:"kind"`     // 分类: image/doc/audio/video/zip/other
	MimeType string `json:"mimeType"` // MIME 类型
	Ext      string `json:"ext"`      // 扩展名（不含点，如 "jpg"）
	Md5      string `json:"md5"`      // 内容哈希
}

// NewFileMeta 从文件名、大小、MD5构造，自动填充 Kind 和 MimeType
func NewFileMeta(filename string, size int64, md5 string) *FileMeta {
	return &FileMeta{
		Filename: filename,
		Size:     size,
		Ext:      getFileExt(filename),
		Kind:     getFileKind(getFileExt(filename)),
		MimeType: getFileMimeType(getFileExt(filename)),
		Md5:      md5,
	}
}

// MultipartUpload 由 InitiateMultipartUpload 返回
// 包含驱动级上传ID和对象键
type MultipartUpload struct {
	UploadId       string              `json:"uploadId"`       // 驱动级上传 ID
	ObjectKey      string              `json:"objectKey"`      // 目标对象键
	ExecutionPlan  UploadExecutionPlan `json:"executionPlan"`  // 执行计划
	ProviderUpload string              `json:"providerUpload"` // 云驱动原始上传ID（可选）
}

// DirectMultipartUpload 描述一个可供前端直接上传到 provider 的分片会话。
type DirectMultipartUpload struct {
	UploadId        string            `json:"uploadId"`
	ObjectKey       string            `json:"objectKey"`
	Provider        string            `json:"provider"`
	ProviderUpload  string            `json:"providerUpload"`
	ChunkSize       int64             `json:"chunkSize"`
	TotalParts      int               `json:"totalParts"`
	UploadURLs      []string          `json:"uploadUrls"`
	Headers         map[string]string `json:"headers"`
	Credential      map[string]any    `json:"credential"`
	UploadedParts   []UploadPartResult `json:"uploadedParts"`
}

// UploadPartResult 由 UploadPart 返回
// 包含分片信息和校验信息
type UploadPartResult struct {
	PartNumber int    `json:"partNumber"`
	ETag       string `json:"etag"`
	Size       int64  `json:"size"`
}

// CompletePart 传给 CompleteMultipartUpload
// 包含需要合并的分片信息
type CompletePart struct {
	PartNumber int    `json:"partNumber"`
	ETag       string `json:"etag"`
}

// UploadPartStatus 由包级 UploadPart 返回（包含进度信息）
// 用于给业务层显示上传进度
type UploadPartStatus struct {
	Part        UploadPartResult `json:"part"`        // 本次上传的分片
	Progress    float64          `json:"progress"`    // 总进度 (0-100)
	AllUploaded bool             `json:"allUploaded"` // 是否全部分片已上传
	WaitParts   []int            `json:"waitParts"`   // 剩余待上传分片序号
}

// UploadProgress 由 GetUploadProgress 返回
// 用于查询分片上传进度
type UploadProgress struct {
	UploadId      string             `json:"uploadId"`
	ObjectKey     string             `json:"objectKey"`
	Driver        string             `json:"driver"`
	State         string             `json:"state"`
	Strategy      string             `json:"strategy"`
	TotalParts    int                `json:"totalParts"`
	UploadedParts []UploadPartResult `json:"uploadedParts"`
	Progress      float64            `json:"progress"`
	WaitParts     []int              `json:"waitParts"`
}
