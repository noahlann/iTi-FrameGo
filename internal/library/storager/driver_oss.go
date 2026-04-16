package storager

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"iTi-FrameGo/internal/model"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// OssDriver 阿里云OSS驱动
type OssDriver struct {
	config *model.StorageConfig
	bucket *oss.Bucket
}

// NewOssDriver 创建阿里云OSS驱动
func NewOssDriver(config *model.StorageConfig) (*OssDriver, error) {
	client, err := oss.New(config.OssEndpoint, config.OssSecretId, config.OssSecretKey)
	if err != nil {
		return nil, err
	}

	bucket, err := client.Bucket(config.OssBucket)
	if err != nil {
		return nil, err
	}

	return &OssDriver{
		config: config,
		bucket: bucket,
	}, nil
}

// PutObject 上传到阿里云OSS
func (d *OssDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (string, error) {
	options := ApplyPutOptions(opts...)

	ossOpts := make([]oss.Option, 0)
	if options.ContentType != "" {
		ossOpts = append(ossOpts, oss.ContentType(options.ContentType))
	}
	if options.CacheControl != "" {
		ossOpts = append(ossOpts, oss.CacheControl(options.CacheControl))
	}
	if options.ContentEncoding != "" {
		ossOpts = append(ossOpts, oss.ContentEncoding(options.ContentEncoding))
	}
	if options.ACL != "" {
		ossOpts = append(ossOpts, oss.ObjectACL(oss.ACLType(options.ACL)))
	}

	err := d.bucket.PutObject(options.ObjectKey, reader, ossOpts...)
	if err != nil {
		return "", err
	}

	return options.ObjectKey, nil
}

// GetObject 获取文件内容（流式）
func (d *OssDriver) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	return d.bucket.GetObject(objectKey)
}

// GetObjectURL 获取文件访问URL
func (d *OssDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (string, error) {
	options := ApplyGetURLOptions(opts...)

	if options.AccessType == "private" {
		signedURL, err := d.bucket.SignURL(objectKey, oss.HTTPGet, options.ExpireSeconds)
		if err != nil {
			return "", err
		}
		return signedURL, nil
	}

	return d.config.OssBucketURL + "/" + objectKey, nil
}

// DeleteObject 删除文件
func (d *OssDriver) DeleteObject(ctx context.Context, objectKey string) error {
	return d.bucket.DeleteObject(objectKey)
}

// ObjectExists 检查文件是否存在
func (d *OssDriver) ObjectExists(ctx context.Context, objectKey string) (bool, error) {
	return d.bucket.IsObjectExist(objectKey)
}

// GetThumbnailURL 获取缩略图URL
func (d *OssDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
	baseURL := d.config.OssBucketURL + "/" + objectKey

	if width > 0 && height > 0 {
		return fmt.Sprintf("%s?x-oss-process=image/resize,m_fill,w_%d,h_%d", baseURL, width, height), nil
	} else if width > 0 {
		return fmt.Sprintf("%s?x-oss-process=image/resize,w_%d", baseURL, width), nil
	} else if height > 0 {
		return fmt.Sprintf("%s?x-oss-process=image/resize,h_%d", baseURL, height), nil
	}

	return baseURL, nil
}

// InitiateMultipartUpload 初始化分片上传
func (d *OssDriver) InitiateMultipartUpload(ctx context.Context, objectKey string, opts ...PutOption) (*MultipartUpload, error) {
	imur, err := d.bucket.InitiateMultipartUpload(objectKey)
	if err != nil {
		return nil, err
	}

	return &MultipartUpload{
		UploadId:       d.encodeUploadId(imur.UploadID, objectKey),
		ObjectKey:      objectKey,
		ProviderUpload: imur.UploadID,
	}, nil
}

func (d *OssDriver) CreateDirectMultipartUpload(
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

func (d *OssDriver) ResumeDirectMultipartUpload(
	ctx context.Context,
	uploadId string,
	partSize int64,
	totalParts int,
	opts ...PutOption,
) (*DirectMultipartUpload, error) {
	return d.buildDirectMultipartUpload(ctx, uploadId, partSize, totalParts)
}

// UploadPart 上传分片
func (d *OssDriver) UploadPart(ctx context.Context, uploadId string, partNumber int, reader io.Reader, size int64) (*UploadPartResult, error) {
	// OSS UploadPart 需要 InitiateMultipartUploadResult，这里用 uploadId 和 objectKey 构造
	// objectKey 需要从外部传入，但驱动级接口不包含
	// 通过 ListUploadedParts 的方式也可获取，但这里简化处理
	// 实际上 OSS 的 UploadPart 只需要 uploadId + objectKey
	// 我们在 InitiateMultipartUpload 返回的 UploadId 中编码了所需信息
	// 这里通过 progress store 中的 state 获取 objectKey
	// 但驱动级不访问 progress store，所以需要通过其他方式

	// 解决方案：将 objectKey 编码到 uploadId 中
	// 格式: ossUploadId|objectKey (在 InitiateMultipartUpload 中编码)
	ossUploadId, objectKey := d.decodeUploadId(uploadId)

	part, err := d.bucket.UploadPart(oss.InitiateMultipartUploadResult{
		UploadID: ossUploadId,
		Key:      objectKey,
	}, reader, size, partNumber)
	if err != nil {
		return nil, err
	}

	return &UploadPartResult{
		PartNumber: partNumber,
		ETag:       part.ETag,
		Size:       size,
	}, nil
}

// ListParts 列出已上传的分片
func (d *OssDriver) ListParts(ctx context.Context, uploadId string) ([]UploadPartResult, error) {
	ossUploadId, objectKey := d.decodeUploadId(uploadId)
	parts := make([]UploadPartResult, 0)
	partNumberMarker := 0
	for {
		options := make([]oss.Option, 0, 1)
		if partNumberMarker > 0 {
			options = append(options, oss.PartNumberMarker(partNumberMarker))
		}
		lsRes, err := d.bucket.ListUploadedParts(oss.InitiateMultipartUploadResult{
			UploadID: ossUploadId,
			Key:      objectKey,
		}, options...)
		if err != nil {
			return nil, err
		}
		for _, p := range lsRes.UploadedParts {
			parts = append(parts, UploadPartResult{
				PartNumber: p.PartNumber,
				ETag:       strings.Trim(p.ETag, `"`),
				Size:       int64(p.Size),
			})
		}
		if !lsRes.IsTruncated || lsRes.NextPartNumberMarker == "" {
			break
		}
		nextMarker, convErr := strconv.Atoi(lsRes.NextPartNumberMarker)
		if convErr != nil || nextMarker <= partNumberMarker {
			break
		}
		partNumberMarker = nextMarker
	}
	return sortPartsByNumber(parts), nil
}

// CompleteMultipartUpload 完成分片上传
func (d *OssDriver) CompleteMultipartUpload(ctx context.Context, uploadId string, parts []CompletePart) (string, error) {
	ossUploadId, objectKey := d.decodeUploadId(uploadId)

	var ossParts []oss.UploadPart
	for _, p := range parts {
		ossParts = append(ossParts, oss.UploadPart{
			PartNumber: p.PartNumber,
			ETag:       p.ETag,
		})
	}

	_, err := d.bucket.CompleteMultipartUpload(oss.InitiateMultipartUploadResult{
		UploadID: ossUploadId,
		Key:      objectKey,
	}, ossParts)
	if err != nil {
		return "", err
	}

	return objectKey, nil
}

// AbortMultipartUpload 取消分片上传
func (d *OssDriver) AbortMultipartUpload(ctx context.Context, uploadId string) error {
	ossUploadId, objectKey := d.decodeUploadId(uploadId)

	return d.bucket.AbortMultipartUpload(oss.InitiateMultipartUploadResult{
		UploadID: ossUploadId,
		Key:      objectKey,
	})
}

// encodeUploadId 编码 uploadId（包含 ossUploadId 和 objectKey）
func (d *OssDriver) encodeUploadId(ossUploadId, objectKey string) string {
	return ossUploadId + "|" + objectKey
}

// decodeUploadId 解码 uploadId
func (d *OssDriver) decodeUploadId(uploadId string) (ossUploadId, objectKey string) {
	for i := 0; i < len(uploadId); i++ {
		if uploadId[i] == '|' {
			return uploadId[:i], uploadId[i+1:]
		}
	}
	return uploadId, ""
}

func (d *OssDriver) buildDirectMultipartUpload(
	ctx context.Context,
	uploadId string,
	partSize int64,
	totalParts int,
) (*DirectMultipartUpload, error) {
	if totalParts <= 0 {
		totalParts = 1
	}
	uploadID, objectKey := d.decodeUploadId(uploadId)
	uploadURLs := make([]string, 0, totalParts)
	for partNumber := 1; partNumber <= totalParts; partNumber++ {
		signedURL, signErr := d.bucket.SignURL(
			objectKey,
			oss.HTTPPut,
			3600,
			oss.AddParam("partNumber", strconv.Itoa(partNumber)),
			oss.AddParam("uploadId", uploadID),
		)
		if signErr != nil {
			return nil, signErr
		}
		uploadURLs = append(uploadURLs, signedURL)
	}
	uploadedParts, err := d.ListParts(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	return &DirectMultipartUpload{
		UploadId:       uploadId,
		ObjectKey:      objectKey,
		Provider:       DriverOss,
		ProviderUpload: uploadID,
		ChunkSize:      partSize,
		TotalParts:     totalParts,
		UploadURLs:     uploadURLs,
		Headers:        map[string]string{},
		Credential:     map[string]any{},
		UploadedParts:  uploadedParts,
	}, nil
}
