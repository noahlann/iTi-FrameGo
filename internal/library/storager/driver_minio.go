package storager

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"time"

	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/utility/errs"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/minio/minio-go/v7/pkg/s3utils"
)

// MinioDriver MinIO对象存储驱动
type MinioDriver struct {
	config      *model.StorageConfig
	client      *minio.Client
	localDriver *LocalDriver // 用于缩略图降级
}

// NewMinioDriver 创建MinIO驱动
func NewMinioDriver(config *model.StorageConfig, localDriver *LocalDriver) (*MinioDriver, error) {
	client, err := minio.New(config.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(config.MinioAccessKey, config.MinioSecretKey, ""),
		Secure: config.MinioUseSSL == 1,
	})
	if err != nil {
		return nil, err
	}

	if err = s3utils.CheckValidBucketName(config.MinioBucket); err != nil {
		return nil, err
	}

	return &MinioDriver{
		config:      config,
		client:      client,
		localDriver: localDriver,
	}, nil
}

// PutObject 上传到MinIO
func (d *MinioDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error) {
	options := ApplyPutOptions(opts...)
	objectKey = options.ObjectKey

	if err = s3utils.CheckValidObjectName(objectKey); err != nil {
		return "", err
	}

	putOpts := minio.PutObjectOptions{
		ContentType: options.ContentType,
	}
	if putOpts.ContentType == "" {
		putOpts.ContentType = "application/octet-stream"
	}

	_, err = d.client.PutObject(ctx, d.config.MinioBucket, objectKey, reader, options.Size, putOpts)
	return
}

// GetObject 获取文件内容（流式）
func (d *MinioDriver) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	return d.client.GetObject(ctx, d.config.MinioBucket, objectKey, minio.GetObjectOptions{})
}

// GetObjectURL 获取文件访问URL
func (d *MinioDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (string, error) {
	options := ApplyGetURLOptions(opts...)

	if options.AccessType == "private" {
		expireSeconds := options.ExpireSeconds
		if expireSeconds <= 0 {
			expireSeconds = 3600
		}

		reqParams := make(url.Values)
		presignedURL, err := d.client.PresignedGetObject(ctx, d.config.MinioBucket, objectKey,
			time.Duration(expireSeconds)*time.Second, reqParams)
		if err != nil {
			return "", err
		}
		return presignedURL.String(), nil
	}

	return fmt.Sprintf("%s/%s/%s", d.config.MinioDomain, d.config.MinioBucket, objectKey), nil
}

// DeleteObject 删除文件
func (d *MinioDriver) DeleteObject(ctx context.Context, objectKey string) error {
	return d.client.RemoveObject(ctx, d.config.MinioBucket, objectKey, minio.RemoveObjectOptions{})
}

// ObjectExists 检查文件是否存在
func (d *MinioDriver) ObjectExists(ctx context.Context, objectKey string) (bool, error) {
	_, err := d.client.StatObject(ctx, d.config.MinioBucket, objectKey, minio.StatObjectOptions{})
	if err != nil {
		errResponse := minio.ToErrorResponse(err)
		if errResponse.Code == "NoSuchKey" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetThumbnailURL 获取缩略图URL
// MinIO 不支持内置图片处理，委托给 LocalDriver 生成业务缩略图路径
func (d *MinioDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
	if d.localDriver == nil {
		return "", nil
	}
	return d.localDriver.GetThumbnailURL(ctx, objectKey, width, height, opts...)
}

// InitiateMultipartUpload 初始化分片上传
// MinIO 使用临时对象存储分片，最后通过 ComposeObject 合并
func (d *MinioDriver) InitiateMultipartUpload(ctx context.Context, objectKey string, opts ...PutOption) (*MultipartUpload, error) {
	// MinIO 不使用原生分片 API，通过 PutObject + ComposeObject 实现
	// 使用 objectKey 编码到 uploadId 中
	uploadId := fmt.Sprintf("minio_%s", objectKey)

	return &MultipartUpload{
		UploadId:  uploadId,
		ObjectKey: objectKey,
	}, nil
}

// UploadPart 上传分片
func (d *MinioDriver) UploadPart(ctx context.Context, uploadId string, partNumber int, reader io.Reader, size int64) (*UploadPartResult, error) {
	objectKey := d.extractObjectKey(uploadId)

	// 将分片作为临时对象存储
	tempPath := fmt.Sprintf("%s.part%d", objectKey, partNumber)
	_, err := d.client.PutObject(ctx, d.config.MinioBucket, tempPath, reader, size, minio.PutObjectOptions{})
	if err != nil {
		return nil, err
	}

	return &UploadPartResult{
		PartNumber: partNumber,
		ETag:       tempPath, // 使用临时路径作为 ETag
		Size:       size,
	}, nil
}

// ListParts 列出已上传的分片
func (d *MinioDriver) ListParts(ctx context.Context, uploadId string) ([]UploadPartResult, error) {
	// MinIO 通过临时对象实现分片，无法直接列出
	return make([]UploadPartResult, 0), nil
}

// CompleteMultipartUpload 完成分片上传（合并临时对象）
func (d *MinioDriver) CompleteMultipartUpload(ctx context.Context, uploadId string, parts []CompletePart) (string, error) {
	objectKey := d.extractObjectKey(uploadId)

	// 使用 ComposeObject 合并分片
	var srcOpts []minio.CopySrcOptions
	for _, p := range parts {
		srcOpts = append(srcOpts, minio.CopySrcOptions{
			Bucket: d.config.MinioBucket,
			Object: p.ETag, // 临时文件路径
		})
	}

	_, err := d.client.ComposeObject(ctx, minio.CopyDestOptions{
		Bucket: d.config.MinioBucket,
		Object: objectKey,
	}, srcOpts...)
	if err != nil {
		return "", errs.Wrap(ErrMergeFailed, err)
	}

	// 删除临时分片文件
	for _, p := range parts {
		d.client.RemoveObject(ctx, d.config.MinioBucket, p.ETag, minio.RemoveObjectOptions{})
	}

	return objectKey, nil
}

// AbortMultipartUpload 取消分片上传（删除临时对象）
func (d *MinioDriver) AbortMultipartUpload(ctx context.Context, uploadId string) error {
	// 临时分片由包级 progress store 管理，此处无需额外清理
	// 如需清理可通过 ListParts 获取后逐个删除
	return nil
}

// extractObjectKey 从 uploadId 中提取 objectKey
func (d *MinioDriver) extractObjectKey(uploadId string) string {
	const prefix = "minio_"
	if len(uploadId) > len(prefix) {
		return uploadId[len(prefix):]
	}
	return uploadId
}
