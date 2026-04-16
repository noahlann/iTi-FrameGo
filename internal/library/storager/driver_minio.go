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
	core        *minio.Core
	localDriver *LocalDriver // 用于缩略图降级
}

// NewMinioDriver 创建MinIO驱动
func NewMinioDriver(config *model.StorageConfig, localDriver *LocalDriver) (*MinioDriver, error) {
	options := &minio.Options{
		Creds:  credentials.NewStaticV4(config.MinioAccessKey, config.MinioSecretKey, ""),
		Secure: config.MinioUseSSL == 1,
	}
	client, err := minio.New(config.MinioEndpoint, options)
	if err != nil {
		return nil, err
	}
	core, err := minio.NewCore(config.MinioEndpoint, options)
	if err != nil {
		return nil, err
	}

	if err = s3utils.CheckValidBucketName(config.MinioBucket); err != nil {
		return nil, err
	}

	return &MinioDriver{
		config:      config,
		client:      client,
		core:        core,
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
func (d *MinioDriver) InitiateMultipartUpload(ctx context.Context, objectKey string, opts ...PutOption) (*MultipartUpload, error) {
	options := ApplyPutOptions(opts...)
	uploadID, err := d.core.NewMultipartUpload(ctx, d.config.MinioBucket, objectKey, minio.PutObjectOptions{
		ContentType: options.ContentType,
	})
	if err != nil {
		return nil, err
	}

	return &MultipartUpload{
		UploadId:       d.encodeUploadId(uploadID, objectKey),
		ObjectKey:      objectKey,
		ProviderUpload: uploadID,
	}, nil
}

func (d *MinioDriver) CreateDirectMultipartUpload(
	ctx context.Context,
	objectKey string,
	partSize int64,
	totalParts int,
	opts ...PutOption,
) (*DirectMultipartUpload, error) {
	managed, err := d.InitiateMultipartUpload(ctx, objectKey, opts...)
	if err != nil {
		return nil, err
	}
	directUpload, buildErr := d.buildDirectMultipartUpload(ctx, managed.UploadId, partSize, totalParts)
	if buildErr != nil {
		_ = d.AbortMultipartUpload(ctx, managed.UploadId)
		return nil, buildErr
	}
	return directUpload, nil
}

func (d *MinioDriver) ResumeDirectMultipartUpload(
	ctx context.Context,
	uploadId string,
	partSize int64,
	totalParts int,
	opts ...PutOption,
) (*DirectMultipartUpload, error) {
	return d.buildDirectMultipartUpload(ctx, uploadId, partSize, totalParts)
}

// UploadPart 上传分片
func (d *MinioDriver) UploadPart(ctx context.Context, uploadId string, partNumber int, reader io.Reader, size int64) (*UploadPartResult, error) {
	multipartUploadID, objectKey := d.decodeUploadId(uploadId)
	part, err := d.core.PutObjectPart(ctx, d.config.MinioBucket, objectKey, multipartUploadID, partNumber, reader, size, minio.PutObjectPartOptions{})
	if err != nil {
		return nil, err
	}

	return &UploadPartResult{
		PartNumber: partNumber,
		ETag:       part.ETag,
		Size:       part.Size,
	}, nil
}

// ListParts 列出已上传的分片
func (d *MinioDriver) ListParts(ctx context.Context, uploadId string) ([]UploadPartResult, error) {
	multipartUploadID, objectKey := d.decodeUploadId(uploadId)
	partNumberMarker := 0
	parts := make([]UploadPartResult, 0)

	for {
		result, err := d.core.ListObjectParts(ctx, d.config.MinioBucket, objectKey, multipartUploadID, partNumberMarker, 1000)
		if err != nil {
			return nil, err
		}
		for _, part := range result.ObjectParts {
			parts = append(parts, UploadPartResult{
				PartNumber: part.PartNumber,
				ETag:       part.ETag,
				Size:       part.Size,
			})
		}
		if !result.IsTruncated {
			break
		}
		partNumberMarker = result.NextPartNumberMarker
	}

	return sortPartsByNumber(parts), nil
}

// CompleteMultipartUpload 完成分片上传
func (d *MinioDriver) CompleteMultipartUpload(ctx context.Context, uploadId string, parts []CompletePart) (string, error) {
	multipartUploadID, objectKey := d.decodeUploadId(uploadId)
	completedParts := make([]minio.CompletePart, 0, len(parts))
	for _, p := range parts {
		completedParts = append(completedParts, minio.CompletePart{
			PartNumber: p.PartNumber,
			ETag:       p.ETag,
		})
	}

	_, err := d.core.CompleteMultipartUpload(ctx, d.config.MinioBucket, objectKey, multipartUploadID, completedParts, minio.PutObjectOptions{})
	if err != nil {
		return "", errs.Wrap(ErrMergeFailed, err)
	}

	return objectKey, nil
}

// AbortMultipartUpload 取消分片上传
func (d *MinioDriver) AbortMultipartUpload(ctx context.Context, uploadId string) error {
	multipartUploadID, objectKey := d.decodeUploadId(uploadId)
	return d.core.AbortMultipartUpload(ctx, d.config.MinioBucket, objectKey, multipartUploadID)
}

func (d *MinioDriver) encodeUploadId(multipartUploadID, objectKey string) string {
	return fmt.Sprintf("%s|%s", multipartUploadID, objectKey)
}

func (d *MinioDriver) decodeUploadId(uploadId string) (multipartUploadID, objectKey string) {
	for i := 0; i < len(uploadId); i++ {
		if uploadId[i] == '|' {
			return uploadId[:i], uploadId[i+1:]
		}
	}
	return uploadId, ""
}

func (d *MinioDriver) buildDirectMultipartUpload(
	ctx context.Context,
	uploadId string,
	partSize int64,
	totalParts int,
) (*DirectMultipartUpload, error) {
	if totalParts <= 0 {
		totalParts = 1
	}
	multipartUploadID, objectKey := d.decodeUploadId(uploadId)
	uploadURLs := make([]string, 0, totalParts)
	for partNumber := 1; partNumber <= totalParts; partNumber++ {
		reqParams := make(url.Values)
		reqParams.Set("partNumber", fmt.Sprintf("%d", partNumber))
		reqParams.Set("uploadId", multipartUploadID)
		presignedURL, signErr := d.client.Presign(
			ctx,
			"PUT",
			d.config.MinioBucket,
			objectKey,
			time.Hour,
			reqParams,
		)
		if signErr != nil {
			return nil, signErr
		}
		uploadURLs = append(uploadURLs, presignedURL.String())
	}
	uploadedParts, err := d.ListParts(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	return &DirectMultipartUpload{
		UploadId:       uploadId,
		ObjectKey:      objectKey,
		Provider:       DriverMinio,
		ProviderUpload: multipartUploadID,
		ChunkSize:      partSize,
		TotalParts:     totalParts,
		UploadURLs:     uploadURLs,
		Headers:        map[string]string{},
		Credential:     map[string]any{},
		UploadedParts:  uploadedParts,
	}, nil
}
