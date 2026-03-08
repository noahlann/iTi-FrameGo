package storager

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/tencentyun/cos-go-sdk-v5"
)

// CosDriver 腾讯云COS驱动
type CosDriver struct{}

// getClient 获取COS客户端
func (d *CosDriver) getClient(ctx context.Context) (*cos.Client, *model.StorageConfig, error) {
	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return nil, nil, err
	}

	URL, _ := url.Parse(cfg.CosBucketURL)
	client := cos.NewClient(&cos.BaseURL{BucketURL: URL}, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  cfg.CosSecretId,
			SecretKey: cfg.CosSecretKey,
		},
	})

	return client, cfg, nil
}

// PutObject 上传到腾讯云COS
func (d *CosDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (string, error) {
	options := ApplyPutOptions(opts...)

	client, _, err := d.getClient(ctx)
	if err != nil {
		return "", err
	}

	_, err = client.Object.Put(ctx, options.ObjectKey, reader, nil)
	if err != nil {
		return "", err
	}

	return options.ObjectKey, nil
}

// GetObject 获取文件内容
func (d *CosDriver) GetObject(ctx context.Context, objectKey string) ([]byte, error) {
	client, _, err := d.getClient(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := client.Object.Get(ctx, objectKey, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

// GetObjectURL 获取文件访问URL
func (d *CosDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (string, error) {
	options := ApplyGetURLOptions(opts...)

	client, cfg, err := d.getClient(ctx)
	if err != nil {
		return "", err
	}

	// 私有访问
	if options.AccessType == "private" || options.AccessType == consts.FileAccessPrivate {
		presignedURL, err := client.Object.GetPresignedURL(ctx, http.MethodGet, objectKey,
			cfg.CosSecretId, cfg.CosSecretKey, time.Duration(options.ExpireSeconds)*time.Second, nil)
		if err != nil {
			return "", err
		}
		return presignedURL.String(), nil
	}

	// 公开访问
	return cfg.CosBucketURL + "/" + objectKey, nil
}

// DeleteObject 删除文件
func (d *CosDriver) DeleteObject(ctx context.Context, objectKey string) error {
	client, _, err := d.getClient(ctx)
	if err != nil {
		return err
	}

	_, err = client.Object.Delete(ctx, objectKey)
	return err
}

// ObjectExists 检查文件是否存在
func (d *CosDriver) ObjectExists(ctx context.Context, objectKey string) (bool, error) {
	client, _, err := d.getClient(ctx)
	if err != nil {
		return false, err
	}

	_, err = client.Object.Head(ctx, objectKey, nil)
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
	_, cfg, err := d.getClient(ctx)
	if err != nil {
		return "", err
	}

	baseURL := cfg.CosBucketURL + "/" + objectKey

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
func (d *CosDriver) InitiateMultipartUpload(ctx context.Context, in *InitiateMultipartUploadInput) (*MultipartProgress, error) {
	client, cfg, err := d.getClient(ctx)
	if err != nil {
		return nil, err
	}

	objectKey := GenObjectKey(cfg.CosPath, in.Md5, gfile.Ext(in.Filename))

	result, _, err := client.Object.InitiateMultipartUpload(ctx, objectKey, nil)
	if err != nil {
		return nil, err
	}

	res := &MultipartProgress{
		ThirdUploadId: result.UploadID,
		ObjectKey:     objectKey,
		Meta:          in.Meta,
		ShardCount:    in.ShardCount,
		UploadedParts: make([]UploadedPartInfo, 0),
		CreatedAt:     gtime.Now(),
	}

	res.UploadId, err = GenUploadId(ctx, in.Md5)
	if err != nil {
		return nil, err
	}

	if err = CreateMultipartProgress(ctx, res); err != nil {
		return nil, err
	}

	return res, nil
}

// UploadPart 上传分片
func (d *CosDriver) UploadPart(ctx context.Context, in *UploadPartInput) (*UploadPartOutput, error) {
	client, cfg, err := d.getClient(ctx)
	if err != nil {
		return nil, err
	}

	reader, err := in.File.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	resp, err := client.Object.UploadPart(ctx, in.Progress.ObjectKey, in.Progress.ThirdUploadId, in.Index, reader, nil)
	if err != nil {
		return nil, err
	}

	in.Progress.UploadedParts = append(in.Progress.UploadedParts, UploadedPartInfo{
		PartNumber: in.Index,
		ETag:       resp.Header.Get("ETag"),
		Size:       in.File.Size,
	})

	if err = UpdateMultipartProgress(ctx, in.Progress); err != nil {
		return nil, err
	}

	res := &UploadPartOutput{}

	if len(in.Progress.UploadedParts) == in.Progress.ShardCount {
		opt := &cos.CompleteMultipartUploadOptions{}
		for _, p := range in.Progress.UploadedParts {
			opt.Parts = append(opt.Parts, cos.Object{
				PartNumber: p.PartNumber,
				ETag:       p.ETag,
			})
		}

		_, _, err = client.Object.CompleteMultipartUpload(ctx, in.Progress.ObjectKey, in.Progress.ThirdUploadId, opt)
		if err != nil {
			return nil, gerror.Wrap(err, "完成分片上传失败")
		}

		if err = DelMultipartProgress(ctx, in.Progress); err != nil {
			return nil, err
		}

		attachment, err := SaveFileRecord(ctx, in.Progress.Meta, in.Progress.ObjectKey, cfg.Drive)
		if err != nil {
			return nil, err
		}

		res.Finish = true
		res.Progress = 100
		res.Attachment = attachment
		return res, nil
	}

	uploadedIndexes := make([]int, 0, len(in.Progress.UploadedParts))
	for _, part := range in.Progress.UploadedParts {
		uploadedIndexes = append(uploadedIndexes, part.PartNumber)
	}
	res.Progress = CalcUploadProgress(uploadedIndexes, in.Progress.ShardCount)

	return res, nil
}

// ListParts 列出已上传的分片
func (d *CosDriver) ListParts(ctx context.Context, uploadId string) ([]UploadedPartInfo, error) {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	if progress == nil {
		return nil, ErrMultipartNotFound
	}

	client, _, err := d.getClient(ctx)
	if err != nil {
		return nil, err
	}

	result, _, err := client.Object.ListParts(ctx, progress.ObjectKey, progress.ThirdUploadId, nil)
	if err != nil {
		return nil, err
	}

	parts := make([]UploadedPartInfo, 0, len(result.Parts))
	for _, p := range result.Parts {
		parts = append(parts, UploadedPartInfo{
			PartNumber: p.PartNumber,
			ETag:       p.ETag,
			Size:       int64(p.Size),
		})
	}

	return parts, nil
}

// CompleteMultipartUpload 完成分片上传
func (d *CosDriver) CompleteMultipartUpload(ctx context.Context, uploadId string) (string, error) {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return "", err
	}
	if progress == nil {
		return "", ErrMultipartNotFound
	}

	client, _, err := d.getClient(ctx)
	if err != nil {
		return "", err
	}

	opt := &cos.CompleteMultipartUploadOptions{}
	for _, p := range progress.UploadedParts {
		opt.Parts = append(opt.Parts, cos.Object{
			PartNumber: p.PartNumber,
			ETag:       p.ETag,
		})
	}

	_, _, err = client.Object.CompleteMultipartUpload(ctx, progress.ObjectKey, progress.ThirdUploadId, opt)
	if err != nil {
		return "", gerror.Wrap(err, "完成分片上传失败")
	}

	if err = DelMultipartProgress(ctx, progress); err != nil {
		return "", err
	}

	return progress.ObjectKey, nil
}

// AbortMultipartUpload 取消分片上传
func (d *CosDriver) AbortMultipartUpload(ctx context.Context, uploadId string) error {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return err
	}
	if progress == nil {
		return nil
	}

	client, _, err := d.getClient(ctx)
	if err != nil {
		return err
	}

	_, err = client.Object.AbortMultipartUpload(ctx, progress.ObjectKey, progress.ThirdUploadId)
	if err != nil {
		return err
	}

	return DelMultipartProgress(ctx, progress)
}
