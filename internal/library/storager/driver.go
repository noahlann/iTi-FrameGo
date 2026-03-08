package storager

import (
	"context"
	"io"
)

// StorageDriver 存储驱动接口
type StorageDriver interface {
	// PutObject 上传文件对象
	PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error)

	// GetObject 获取文件对象内容
	GetObject(ctx context.Context, objectKey string) (content []byte, err error)

	// GetObjectURL 获取文件对象访问URL
	GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (url string, err error)

	// DeleteObject 删除文件对象
	DeleteObject(ctx context.Context, objectKey string) error

	// ObjectExists 检查文件对象是否存在
	ObjectExists(ctx context.Context, objectKey string) (exists bool, err error)

	// GetThumbnailURL 获取缩略图URL（部分OSS厂商支持）
	GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (url string, err error)

	// InitiateMultipartUpload 初始化分片上传
	InitiateMultipartUpload(ctx context.Context, in *InitiateMultipartUploadInput) (res *MultipartProgress, err error)

	// UploadPart 上传分片
	UploadPart(ctx context.Context, in *UploadPartInput) (res *UploadPartOutput, err error)

	// ListParts 列出已上传的分片
	ListParts(ctx context.Context, uploadId string) (parts []UploadedPartInfo, err error)

	// CompleteMultipartUpload 完成分片上传（合并分片）
	CompleteMultipartUpload(ctx context.Context, uploadId string) (objectKey string, err error)

	// AbortMultipartUpload 取消分片上传
	AbortMultipartUpload(ctx context.Context, uploadId string) error
}

// PutOption 上传选项
type PutOption func(*PutOptions)

// PutOptions 上传选项集合
type PutOptions struct {
	ObjectKey       string            // 对象键（完整路径）
	Size            int64             // 文件大小
	ContentType     string            // MIME类型
	CacheControl    string            // 缓存控制
	ContentEncoding string            // 内容编码
	Metadata        map[string]string // 自定义元数据
	ACL             string            // 访问控制
}

// WithObjectKey 设置对象键
func WithObjectKey(objectKey string) PutOption {
	return func(o *PutOptions) {
		o.ObjectKey = objectKey
	}
}

// WithSize 设置文件大小
func WithSize(size int64) PutOption {
	return func(o *PutOptions) {
		o.Size = size
	}
}

// WithContentType 设置内容类型
func WithContentType(contentType string) PutOption {
	return func(o *PutOptions) {
		o.ContentType = contentType
	}
}

// WithCacheControl 设置缓存控制
func WithCacheControl(cacheControl string) PutOption {
	return func(o *PutOptions) {
		o.CacheControl = cacheControl
	}
}

// WithMetadata 设置元数据
func WithMetadata(metadata map[string]string) PutOption {
	return func(o *PutOptions) {
		o.Metadata = metadata
	}
}

// WithACL 设置访问控制
func WithACL(acl string) PutOption {
	return func(o *PutOptions) {
		o.ACL = acl
	}
}

// GetURLOption 获取URL选项
type GetURLOption func(*GetURLOptions)

// GetURLOptions 获取URL选项集合
type GetURLOptions struct {
	AccessType    string // public/private
	ExpireSeconds int64  // 过期时间（秒）
}

// WithAccessType 设置访问类型
func WithAccessType(accessType string) GetURLOption {
	return func(o *GetURLOptions) {
		o.AccessType = accessType
	}
}

// WithExpireSeconds 设置过期时间
func WithExpireSeconds(seconds int64) GetURLOption {
	return func(o *GetURLOptions) {
		o.ExpireSeconds = seconds
	}
}

// ApplyPutOptions 应用上传选项
func ApplyPutOptions(opts ...PutOption) *PutOptions {
	options := &PutOptions{
		Metadata: make(map[string]string),
	}
	for _, opt := range opts {
		opt(options)
	}
	return options
}

// ApplyGetURLOptions 应用获取URL选项
func ApplyGetURLOptions(opts ...GetURLOption) *GetURLOptions {
	options := &GetURLOptions{
		AccessType:    "public",
		ExpireSeconds: 3600,
	}
	for _, opt := range opts {
		opt(options)
	}
	return options
}
