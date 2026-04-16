package storager

import (
	"context"
	"io"
)

// StorageDriver 存储驱动接口
// 负责基础存储操作，不包含任何业务逻辑
// 所有驱动必须实现此接口

type StorageDriver interface {
	// PutObject 上传文件对象
	// 支持流式上传，便于大文件和分片上传
	PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error)

	// GetObject 获取文件对象内容（流式读取，调用方需 Close）
	GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error)

	// GetObjectURL 获取文件对象访问URL
	// 支持公共/私有访问和过期时间配置
	GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (url string, err error)

	// DeleteObject 删除文件对象
	DeleteObject(ctx context.Context, objectKey string) error

	// ObjectExists 检查文件对象是否存在
	ObjectExists(ctx context.Context, objectKey string) (exists bool, err error)

	// ---- 缩略图 ----

	// GetThumbnailURL 获取缩略图URL
	// 支持不同驱动的缩略图生成策略：
	// - 云驱动返回原生图片处理URL
	// - Local/MinIO 基于配置生成业务缩略图路径
	// - 未配置缩略图返回"转空字符串"
	GetThumbnailURL(ctx context.Context, objectKey string, width, height int,
		opts ...GetURLOption) (url string, err error)

	// ---- 分片上传（驱动级原始操作）----

	// InitiateMultipartUpload 初始化分片上传
	// 返回驱动级上传ID和对象键
	InitiateMultipartUpload(ctx context.Context, objectKey string,
		opts ...PutOption) (*MultipartUpload, error)

	// UploadPart 上传分片
	// 驱动必须支持流式上传，接收 io.Reader + size
	UploadPart(ctx context.Context, uploadId string, partNumber int,
		reader io.Reader, size int64) (*UploadPartResult, error)

	// ListParts 列出已上传的分片
	// 用于检查分片上传状态
	ListParts(ctx context.Context, uploadId string) ([]UploadPartResult, error)

	// CompleteMultipartUpload 完成分片上传（合并分片）
	// 接收分片列表完成合并
	CompleteMultipartUpload(ctx context.Context, uploadId string,
		parts []CompletePart) (objectKey string, err error)

	// AbortMultipartUpload 取消分片上传
	// 清理分片文件和资源
	AbortMultipartUpload(ctx context.Context, uploadId string) error
}

// DirectMultipartDriver 支持“服务端建会话、前端直传 provider multipart”。
type DirectMultipartDriver interface {
	CreateDirectMultipartUpload(
		ctx context.Context,
		objectKey string,
		partSize int64,
		totalParts int,
		opts ...PutOption,
	) (*DirectMultipartUpload, error)
	ResumeDirectMultipartUpload(
		ctx context.Context,
		uploadId string,
		partSize int64,
		totalParts int,
		opts ...PutOption,
	) (*DirectMultipartUpload, error)
}
