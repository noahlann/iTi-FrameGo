package storager

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
	"io"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
)

// OssDriver 阿里云OSS驱动
type OssDriver struct{}

// getBucket 获取OSS Bucket实例
func (d *OssDriver) getBucket(ctx context.Context) (*oss.Bucket, *model.StorageConfig, error) {
	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return nil, nil, err
	}

	client, err := oss.New(cfg.OssEndpoint, cfg.OssSecretId, cfg.OssSecretKey)
	if err != nil {
		return nil, nil, err
	}

	bucket, err := client.Bucket(cfg.OssBucket)
	if err != nil {
		return nil, nil, err
	}

	return bucket, cfg, nil
}

// PutObject 上传到阿里云OSS
func (d *OssDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (string, error) {
	options := ApplyPutOptions(opts...)

	bucket, _, err := d.getBucket(ctx)
	if err != nil {
		return "", err
	}

	// 构建OSS选项
	ossOpts := make([]oss.Option, 0)
	if options.ContentType != "" {
		ossOpts = append(ossOpts, oss.ContentType(options.ContentType))
	}
	if options.CacheControl != "" {
		ossOpts = append(ossOpts, oss.CacheControl(options.CacheControl))
	}
	if options.ACL != "" {
		ossOpts = append(ossOpts, oss.ObjectACL(oss.ACLType(options.ACL)))
	}

	// 上传文件
	err = bucket.PutObject(options.ObjectKey, reader, ossOpts...)
	if err != nil {
		return "", err
	}

	return options.ObjectKey, nil
}

// GetObject 获取文件内容
func (d *OssDriver) GetObject(ctx context.Context, objectKey string) ([]byte, error) {
	bucket, _, err := d.getBucket(ctx)
	if err != nil {
		return nil, err
	}

	body, err := bucket.GetObject(objectKey)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	return io.ReadAll(body)
}

// GetObjectURL 获取文件访问URL
func (d *OssDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (string, error) {
	options := ApplyGetURLOptions(opts...)

	bucket, cfg, err := d.getBucket(ctx)
	if err != nil {
		return "", err
	}

	// 私有访问，生成签名URL
	if options.AccessType == consts.FileAccessPrivate || options.AccessType == "private" {
		signedURL, err := bucket.SignURL(objectKey, oss.HTTPGet, options.ExpireSeconds)
		if err != nil {
			return "", err
		}
		return signedURL, nil
	}

	// 公开访问
	return cfg.OssBucketURL + "/" + objectKey, nil
}

// DeleteObject 删除文件
func (d *OssDriver) DeleteObject(ctx context.Context, objectKey string) error {
	bucket, _, err := d.getBucket(ctx)
	if err != nil {
		return err
	}

	return bucket.DeleteObject(objectKey)
}

// ObjectExists 检查文件是否存在
func (d *OssDriver) ObjectExists(ctx context.Context, objectKey string) (bool, error) {
	bucket, _, err := d.getBucket(ctx)
	if err != nil {
		return false, err
	}

	return bucket.IsObjectExist(objectKey)
}

// GetThumbnailURL 获取缩略图URL
func (d *OssDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
	_, cfg, err := d.getBucket(ctx)
	if err != nil {
		return "", err
	}

	baseURL := cfg.OssBucketURL + "/" + objectKey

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
func (d *OssDriver) InitiateMultipartUpload(ctx context.Context, in *InitiateMultipartUploadInput) (*MultipartProgress, error) {
	bucket, cfg, err := d.getBucket(ctx)
	if err != nil {
		return nil, err
	}

	objectKey := GenObjectKey(cfg.OssPath, in.Md5, gfile.Ext(in.Filename))

	imur, err := bucket.InitiateMultipartUpload(objectKey)
	if err != nil {
		return nil, err
	}

	res := &MultipartProgress{
		ThirdUploadId: imur.UploadID,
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
func (d *OssDriver) UploadPart(ctx context.Context, in *UploadPartInput) (*UploadPartOutput, error) {
	bucket, cfg, err := d.getBucket(ctx)
	if err != nil {
		return nil, err
	}

	reader, err := in.File.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	part, err := bucket.UploadPart(oss.InitiateMultipartUploadResult{
		UploadID: in.Progress.ThirdUploadId,
		Key:      in.Progress.ObjectKey,
	}, reader, in.File.Size, in.Index)
	if err != nil {
		return nil, err
	}

	in.Progress.UploadedParts = append(in.Progress.UploadedParts, UploadedPartInfo{
		PartNumber: in.Index,
		ETag:       part.ETag,
		Size:       in.File.Size,
	})

	if err = UpdateMultipartProgress(ctx, in.Progress); err != nil {
		return nil, err
	}

	res := &UploadPartOutput{}

	if len(in.Progress.UploadedParts) == in.Progress.ShardCount {
		var parts []oss.UploadPart
		for _, p := range in.Progress.UploadedParts {
			parts = append(parts, oss.UploadPart{
				PartNumber: p.PartNumber,
				ETag:       p.ETag,
			})
		}

		_, err = bucket.CompleteMultipartUpload(oss.InitiateMultipartUploadResult{
			UploadID: in.Progress.ThirdUploadId,
			Key:      in.Progress.ObjectKey,
		}, parts)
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
func (d *OssDriver) ListParts(ctx context.Context, uploadId string) ([]UploadedPartInfo, error) {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	if progress == nil {
		return nil, ErrMultipartNotFound
	}

	bucket, _, err := d.getBucket(ctx)
	if err != nil {
		return nil, err
	}

	lsRes, err := bucket.ListUploadedParts(oss.InitiateMultipartUploadResult{
		UploadID: progress.ThirdUploadId,
		Key:      progress.ObjectKey,
	})
	if err != nil {
		return nil, err
	}

	parts := make([]UploadedPartInfo, 0, len(lsRes.UploadedParts))
	for _, p := range lsRes.UploadedParts {
		parts = append(parts, UploadedPartInfo{
			PartNumber: p.PartNumber,
			ETag:       p.ETag,
			Size:       int64(p.Size),
		})
	}

	return parts, nil
}

// CompleteMultipartUpload 完成分片上传
func (d *OssDriver) CompleteMultipartUpload(ctx context.Context, uploadId string) (string, error) {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return "", err
	}
	if progress == nil {
		return "", ErrMultipartNotFound
	}

	bucket, _, err := d.getBucket(ctx)
	if err != nil {
		return "", err
	}

	var parts []oss.UploadPart
	for _, p := range progress.UploadedParts {
		parts = append(parts, oss.UploadPart{
			PartNumber: p.PartNumber,
			ETag:       p.ETag,
		})
	}

	_, err = bucket.CompleteMultipartUpload(oss.InitiateMultipartUploadResult{
		UploadID: progress.ThirdUploadId,
		Key:      progress.ObjectKey,
	}, parts)
	if err != nil {
		return "", gerror.Wrap(err, "完成分片上传失败")
	}

	if err = DelMultipartProgress(ctx, progress); err != nil {
		return "", err
	}

	return progress.ObjectKey, nil
}

// AbortMultipartUpload 取消分片上传
func (d *OssDriver) AbortMultipartUpload(ctx context.Context, uploadId string) error {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return err
	}
	if progress == nil {
		return nil
	}

	bucket, _, err := d.getBucket(ctx)
	if err != nil {
		return err
	}

	err = bucket.AbortMultipartUpload(oss.InitiateMultipartUploadResult{
		UploadID: progress.ThirdUploadId,
		Key:      progress.ObjectKey,
	})
	if err != nil {
		return err
	}

	return DelMultipartProgress(ctx, progress)
}
