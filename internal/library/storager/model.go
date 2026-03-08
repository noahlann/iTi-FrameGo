package storager

import (
	"iTi-FrameGo/internal/model/entity"
	"io"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
)

// FileMeta 文件元数据
type FileMeta struct {
	Filename string `json:"filename"` // 文件名称
	Size     int64  `json:"size"`     // 文件大小
	Kind     string `json:"kind"`     // 文件上传类型
	MimeType string `json:"mimeType"` // 文件扩展类型
	Ext      string `json:"ext"`      // 文件扩展名
	Md5      string `json:"md5"`      // 文件hash
}

// PutObjectInput 上传文件输入参数
type PutObjectInput struct {
	// 文件内容（独立）
	Reader io.Reader `json:"-"` // 文件读取器

	// 基本信息
	Filename string `json:"filename"` // 文件名
	Size     int64  `json:"size"`     // 文件大小

	// 可选配置
	BasePath  string             `json:"basePath"` // 自定义存储路径（如：orders/2024/02/）
	FileType  string             `json:"fileType"` // 文件类型（img/video/doc等，用于验证）
	Driver    string             `json:"driver"`   // 指定存储驱动（为空则使用默认）
	Generator ObjectKeyGenerator `json:"-"`        // ObjectKey生成器（为空则使用默认）
}

// PutObjectOption 上传文件选项函数
type PutObjectOption func(*PutObjectInput)

// WithBasePath 设置自定义路径
func WithBasePath(path string) PutObjectOption {
	return func(in *PutObjectInput) {
		in.BasePath = path
	}
}

// WithFileType 设置文件类型验证
func WithFileType(fileType string) PutObjectOption {
	return func(in *PutObjectInput) {
		in.FileType = fileType
	}
}

// WithDriver 设置存储驱动
func WithDriver(driver string) PutObjectOption {
	return func(in *PutObjectInput) {
		in.Driver = driver
	}
}

// WithGenerator 设置ObjectKey生成器
func WithGenerator(generator ObjectKeyGenerator) PutObjectOption {
	return func(in *PutObjectInput) {
		in.Generator = generator
	}
}

// PutObjectOutput 上传文件输出结果
type PutObjectOutput struct {
	File      *entity.SysFile `json:"file"`      // 文件记录
	ObjectKey string          `json:"objectKey"` // 对象存储键（file_path）
	FileKey   string          `json:"fileKey"`   // 文件标识（file_key）
	URL       string          `json:"url"`       // 访问URL
	Reused    bool            `json:"reused"`    // 是否复用已存在的文件
}

// MultipartProgress 分片上传进度
type MultipartProgress struct {
	UploadId      string             `json:"uploadId"`      // 本地上传事件ID
	ThirdUploadId string             `json:"thirdUploadId"` // 第三方上传事件ID（OSS返回的UploadId）
	ObjectKey     string             `json:"objectKey"`     // 目标文件对象键
	Meta          *FileMeta          `json:"meta"`          // 文件元数据
	ShardCount    int                `json:"shardCount"`    // 分片总数
	UploadedParts []UploadedPartInfo `json:"uploadedParts"` // 已上传的分片信息
	CreatedAt     *gtime.Time        `json:"createdAt"`     // 创建时间
}

// UploadedPartInfo 已上传分片信息
type UploadedPartInfo struct {
	PartNumber int    `json:"partNumber"` // 分片序号
	ETag       string `json:"etag"`       // 分片ETag（用于OSS等）
	Size       int64  `json:"size"`       // 分片大小
}

// InitiateMultipartUploadInput 初始化分片上传输入
type InitiateMultipartUploadInput struct {
	UploadType string    `json:"uploadType"  dc:"文件类型"`
	Filename   string    `json:"filename"    dc:"文件名称"`
	Size       int64     `json:"size"        dc:"文件大小"`
	Md5        string    `json:"md5"         dc:"文件md5值"`
	ShardCount int       `json:"shardCount"  dc:"分片数量"`
	ObjectKey  string    `json:"objectKey"   dc:"对象键（内部使用）"` // 对象键（内部使用）
	Meta       *FileMeta `json:"-"`                          // 文件元数据（内部使用）
}

// CheckMultipartModel 检查分片上传结果
type CheckMultipartModel struct {
	UploadId        string          `json:"uploadId"        dc:"上传事件ID"`
	Attachment      *entity.SysFile `json:"attachment"      dc:"附件（如果已存在）"`
	WaitUploadIndex []int           `json:"waitUploadIndex" dc:"等待上传的分片索引"`
	Progress        float64         `json:"progress"        dc:"上传进度"`
	SizeFormat      string          `json:"sizeFormat"      dc:"文件大小格式化"`
}

// UploadPartInput 分片上传输入
type UploadPartInput struct {
	UploadId   string             `json:"uploadId"    dc:"上传事件ID"`
	UploadType string             `json:"uploadType"  dc:"文件类型"`
	FileName   string             `json:"fileName"    dc:"文件名称"`
	Size       int64              `json:"size"        dc:"文件大小"`
	Md5        string             `json:"md5"         dc:"文件md5值"`
	Index      int                `json:"index"       dc:"分片索引（从1开始）"`
	File       *ghttp.UploadFile  `json:"file" type:"file" dc:"分片文件"`
	Driver     string             `json:"-"` // 存储驱动（内部使用）
	Progress   *MultipartProgress `json:"-"` // 分片进度（内部使用）
}

// UploadPartOutput 分片上传输出
type UploadPartOutput struct {
	Attachment *entity.SysFile `json:"attachment" dc:"附件（上传完成时返回）"`
	Progress   float64         `json:"progress"   dc:"上传进度"`
	Finish     bool            `json:"finish"     dc:"是否完成"`
}

// TempFileInfo 临时文件信息
type TempFileInfo struct {
	FilePath  string      `json:"filePath"`  // 临时文件路径
	CreatedAt *gtime.Time `json:"createdAt"` // 创建时间
	ExpireAt  *gtime.Time `json:"expireAt"`  // 过期时间
}
