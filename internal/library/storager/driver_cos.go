package storager

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"iTi-FrameGo/internal/model"

	"github.com/tencentyun/cos-go-sdk-v5"
)

// CosDriver 腾讯云COS驱动
type CosDriver struct {
	config *model.StorageConfig
	client *cos.Client
}

// NewCosDriver 创建腾讯云COS驱动
func NewCosDriver(config *model.StorageConfig) (*CosDriver, error) {
	URL, _ := url.Parse(config.CosBucketURL)
	client := cos.NewClient(&cos.BaseURL{BucketURL: URL}, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  config.CosSecretId,
			SecretKey: config.CosSecretKey,
		},
	})

	return &CosDriver{
		config: config,
		client: client,
	}, nil
}

// PutObject 上传到腾讯云COS
func (d *CosDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (string, error) {
	options := ApplyPutOptions(opts...)

	_, err := d.client.Object.Put(ctx, options.ObjectKey, reader, nil)
	if err != nil {
		return "", err
	}

	return options.ObjectKey, nil
}

// GetObject 获取文件内容（流式）
func (d *CosDriver) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	resp, err := d.client.Object.Get(ctx, objectKey, nil)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// GetObjectURL 获取文件访问URL
func (d *CosDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (string, error) {
	options := ApplyGetURLOptions(opts...)

	if options.AccessType == "private" {
		presignedURL, err := d.client.Object.GetPresignedURL(ctx, http.MethodGet, objectKey,
			d.config.CosSecretId, d.config.CosSecretKey, time.Duration(options.ExpireSeconds)*time.Second, nil)
		if err != nil {
			return "", err
		}
		return presignedURL.String(), nil
	}

	return d.config.CosBucketURL + "/" + objectKey, nil
}

// DeleteObject 删除文件
func (d *CosDriver) DeleteObject(ctx context.Context, objectKey string) error {
	_, err := d.client.Object.Delete(ctx, objectKey)
	return err
}

// ObjectExists 检查文件是否存在
func (d *CosDriver) ObjectExists(ctx context.Context, objectKey string) (bool, error) {
	_, err := d.client.Object.Head(ctx, objectKey, nil)
	if err != nil {
		if cos.IsNotFoundError(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetThumbnailURL 获取缩略图URL
func (d *CosDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
	baseURL := d.config.CosBucketURL + "/" + objectKey

	if width > 0 && height > 0 {
		return fmt.Sprintf("%s?imageMogr2/thumbnail/%dx%d", baseURL, width, height), nil
	} else if width > 0 {
		return fmt.Sprintf("%s?imageMogr2/thumbnail/%dx", baseURL, width), nil
	} else if height > 0 {
		return fmt.Sprintf("%s?imageMogr2/thumbnail/x%d", baseURL, height), nil
	}

	return baseURL, nil
}

// InitiateMultipartUpload 初始化分片上传
func (d *CosDriver) InitiateMultipartUpload(ctx context.Context, objectKey string, opts ...PutOption) (*MultipartUpload, error) {
	result, _, err := d.client.Object.InitiateMultipartUpload(ctx, objectKey, nil)
	if err != nil {
		return nil, err
	}

	return &MultipartUpload{
		UploadId:       d.encodeUploadId(result.UploadID, objectKey),
		ObjectKey:      objectKey,
		ProviderUpload: result.UploadID,
	}, nil
}

func (d *CosDriver) CreateDirectMultipartUpload(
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

func (d *CosDriver) ResumeDirectMultipartUpload(
	ctx context.Context,
	uploadId string,
	partSize int64,
	totalParts int,
	opts ...PutOption,
) (*DirectMultipartUpload, error) {
	return d.buildDirectMultipartUpload(ctx, uploadId, partSize, totalParts)
}

// UploadPart 上传分片
func (d *CosDriver) UploadPart(ctx context.Context, uploadId string, partNumber int, reader io.Reader, size int64) (*UploadPartResult, error) {
	cosUploadId, objectKey := d.decodeUploadId(uploadId)

	resp, err := d.client.Object.UploadPart(ctx, objectKey, cosUploadId, partNumber, reader, nil)
	if err != nil {
		return nil, err
	}

	return &UploadPartResult{
		PartNumber: partNumber,
		ETag:       resp.Header.Get("ETag"),
		Size:       size,
	}, nil
}

// ListParts 列出已上传的分片
func (d *CosDriver) ListParts(ctx context.Context, uploadId string) ([]UploadPartResult, error) {
	cosUploadId, objectKey := d.decodeUploadId(uploadId)
	parts := make([]UploadPartResult, 0)
	partNumberMarker := ""
	for {
		result, _, err := d.client.Object.ListParts(ctx, objectKey, cosUploadId, &cos.ObjectListPartsOptions{
			MaxParts:         "1000",
			PartNumberMarker: partNumberMarker,
		})
		if err != nil {
			return nil, err
		}
		for _, p := range result.Parts {
			parts = append(parts, UploadPartResult{
				PartNumber: p.PartNumber,
				ETag:       p.ETag,
				Size:       int64(p.Size),
			})
		}
		if !result.IsTruncated || result.NextPartNumberMarker == "" || result.NextPartNumberMarker == partNumberMarker {
			break
		}
		partNumberMarker = result.NextPartNumberMarker
	}
	return sortPartsByNumber(parts), nil
}

// CompleteMultipartUpload 完成分片上传
func (d *CosDriver) CompleteMultipartUpload(ctx context.Context, uploadId string, parts []CompletePart) (string, error) {
	cosUploadId, objectKey := d.decodeUploadId(uploadId)

	opt := &cos.CompleteMultipartUploadOptions{}
	for _, p := range parts {
		opt.Parts = append(opt.Parts, cos.Object{
			PartNumber: p.PartNumber,
			ETag:       p.ETag,
		})
	}

	_, _, err := d.client.Object.CompleteMultipartUpload(ctx, objectKey, cosUploadId, opt)
	if err != nil {
		return "", err
	}

	return objectKey, nil
}

// AbortMultipartUpload 取消分片上传
func (d *CosDriver) AbortMultipartUpload(ctx context.Context, uploadId string) error {
	cosUploadId, objectKey := d.decodeUploadId(uploadId)

	_, err := d.client.Object.AbortMultipartUpload(ctx, objectKey, cosUploadId)
	return err
}

// encodeUploadId 编码 uploadId
func (d *CosDriver) encodeUploadId(cosUploadId, objectKey string) string {
	return cosUploadId + "|" + objectKey
}

// decodeUploadId 解码 uploadId
func (d *CosDriver) decodeUploadId(uploadId string) (cosUploadId, objectKey string) {
	for i := 0; i < len(uploadId); i++ {
		if uploadId[i] == '|' {
			return uploadId[:i], uploadId[i+1:]
		}
	}
	return uploadId, ""
}

func (d *CosDriver) buildDirectMultipartUpload(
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
		query := url.Values{}
		query.Set("partNumber", strconv.Itoa(partNumber))
		query.Set("uploadId", uploadID)
		presignedURL, signErr := d.client.Object.GetPresignedURL(
			ctx,
			http.MethodPut,
			objectKey,
			d.config.CosSecretId,
			d.config.CosSecretKey,
			time.Hour,
			&cos.PresignedURLOptions{Query: &query},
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
		Provider:       DriverCos,
		ProviderUpload: uploadID,
		ChunkSize:      partSize,
		TotalParts:     totalParts,
		UploadURLs:     uploadURLs,
		Headers:        map[string]string{},
		Credential:     map[string]any{},
		UploadedParts:  uploadedParts,
	}, nil
}
