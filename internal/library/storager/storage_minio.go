package storager

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
	"io"
	"net/url"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/minio/minio-go/v7/pkg/s3utils"
)

// MinioDriver MinIO对象存储驱动
type MinioDriver struct {
}

// getClient 获取MinIO客户端
func (d *MinioDriver) getClient(ctx context.Context) (*minio.Client, *model.StorageConfig, error) {
	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return nil, nil, err
	}

	if cfg.MinioPath == "" {
		return nil, nil, ErrInvalidConfig
	}

	client, err := minio.New(cfg.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
		Secure: cfg.MinioUseSSL == 1,
	})
	if err != nil {
		return nil, nil, err
	}

	if err = s3utils.CheckValidBucketName(cfg.MinioBucket); err != nil {
		return nil, nil, err
	}

	return client, cfg, nil
}

// PutObject 上传到MinIO对象存储
func (d *MinioDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error) {
	client, cfg, err := d.getClient(ctx)
	if err != nil {
		return "", err
	}

	// 应用选项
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

	_, err = client.PutObject(ctx, cfg.MinioBucket, objectKey, reader, options.Size, putOpts)
	return
}

// GetObject 获取文件内容
func (d *MinioDriver) GetObject(ctx context.Context, objectKey string) (content []byte, err error) {
	client, cfg, err := d.getClient(ctx)
	if err != nil {
		return nil, err
	}

	object, err := client.GetObject(ctx, cfg.MinioBucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer object.Close()

	return io.ReadAll(object)
}

// GetObjectURL 获取文件访问URL
func (d *MinioDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (urlStr string, err error) {
	client, cfg, err := d.getClient(ctx)
	if err != nil {
		return "", err
	}

	// 应用选项
	options := ApplyGetURLOptions(opts...)

	// 私有访问，生成预签名URL
	if options.AccessType == consts.FileAccessPrivate {
		expireSeconds := options.ExpireSeconds
		if expireSeconds <= 0 {
			expireSeconds = 3600 // 默认1小时
		}

		reqParams := make(url.Values)
		presignedURL, err := client.PresignedGetObject(ctx, cfg.MinioBucket, objectKey,
			time.Duration(expireSeconds)*time.Second, reqParams)
		if err != nil {
			return "", err
		}
		return presignedURL.String(), nil
	}

	// 公开访问
	return fmt.Sprintf("%s/%s/%s", cfg.MinioDomain, cfg.MinioBucket, objectKey), nil
}

// DeleteObject 删除文件
func (d *MinioDriver) DeleteObject(ctx context.Context, objectKey string) (err error) {
	client, cfg, err := d.getClient(ctx)
	if err != nil {
		return err
	}

	return client.RemoveObject(ctx, cfg.MinioBucket, objectKey, minio.RemoveObjectOptions{})
}

// ObjectExists 检查文件是否存在
func (d *MinioDriver) ObjectExists(ctx context.Context, objectKey string) (exists bool, err error) {
	client, cfg, err := d.getClient(ctx)
	if err != nil {
		return false, err
	}

	_, err = client.StatObject(ctx, cfg.MinioBucket, objectKey, minio.StatObjectOptions{})
	if err != nil {
		// 检查是否是对象不存在的错误
		errResponse := minio.ToErrorResponse(err)
		if errResponse.Code == "NoSuchKey" {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

// GetThumbnailURL 获取缩略图URL
// MinIO本身不支持图片处理，返回原图URL
func (d *MinioDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (url string, err error) {
	// MinIO不支持内置图片处理，返回原图URL
	// 后续可通过项目提供的缩略图接口访问
	return d.GetObjectURL(ctx, objectKey, WithAccessType(consts.FileAccessPublic))
}

// InitiateMultipartUpload 初始化分片上传
func (d *MinioDriver) InitiateMultipartUpload(ctx context.Context, in *InitiateMultipartUploadInput) (res *MultipartProgress, err error) {
	_, _, err = d.getClient(ctx)
	if err != nil {
		return nil, err
	}

	// MinIO的分片上传通过PutObject自动处理，这里只记录进度
	res = new(MultipartProgress)
	res.UploadId, err = GenUploadId(ctx, in.Md5)
	if err != nil {
		return nil, err
	}
	res.ThirdUploadId = "" // MinIO自动处理分片
	res.ObjectKey = in.ObjectKey
	res.Meta = in.Meta
	res.ShardCount = in.ShardCount
	res.UploadedParts = make([]UploadedPartInfo, 0)
	res.CreatedAt = gtime.Now()

	if err = CreateMultipartProgress(ctx, res); err != nil {
		return nil, err
	}

	return res, nil
}

// UploadPart 上传分片
func (d *MinioDriver) UploadPart(ctx context.Context, in *UploadPartInput) (res *UploadPartOutput, err error) {
	client, cfg, err := d.getClient(ctx)
	if err != nil {
		return nil, err
	}

	// 打开分片文件
	reader, err := in.File.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	// MinIO分片上传：将分片临时存储，最后合并
	tempPath := fmt.Sprintf("%s.part%d", in.Progress.ObjectKey, in.Index)
	_, err = client.PutObject(ctx, cfg.MinioBucket, tempPath, reader, in.File.Size, minio.PutObjectOptions{
		ContentType: GetFileMimeType(gfile.Ext(in.Progress.Meta.Filename)),
	})
	if err != nil {
		return nil, err
	}

	// 更新上传进度
	in.Progress.UploadedParts = append(in.Progress.UploadedParts, UploadedPartInfo{
		PartNumber: in.Index,
		ETag:       tempPath,
		Size:       in.File.Size,
	})
	if err = UpdateMultipartProgress(ctx, in.Progress); err != nil {
		return nil, err
	}

	res = new(UploadPartOutput)

	// 检查是否全部上传完毕
	if len(in.Progress.UploadedParts) == in.Progress.ShardCount {
		// 使用ComposeObject合并分片
		var srcOpts []minio.CopySrcOptions
		for _, p := range in.Progress.UploadedParts {
			srcOpts = append(srcOpts, minio.CopySrcOptions{
				Bucket: cfg.MinioBucket,
				Object: p.ETag, // 临时文件路径
			})
		}

		_, err = client.ComposeObject(ctx, minio.CopyDestOptions{
			Bucket: cfg.MinioBucket,
			Object: in.Progress.ObjectKey,
		}, srcOpts...)
		if err != nil {
			return nil, gerror.Wrap(err, "合并分片失败")
		}

		// 删除临时分片文件
		for _, p := range in.Progress.UploadedParts {
			client.RemoveObject(ctx, cfg.MinioBucket, p.ETag, minio.RemoveObjectOptions{})
		}

		// 删除进度记录
		if err = DelMultipartProgress(ctx, in.Progress); err != nil {
			return nil, err
		}

		// 保存文件记录
		attachment, err := SaveFileRecord(ctx, in.Progress.Meta, in.Progress.ObjectKey, in.Driver)
		if err != nil {
			return nil, err
		}

		res.Finish = true
		res.Progress = 100
		res.Attachment = attachment
		return res, nil
	}

	// 计算上传进度
	uploadedIndexes := make([]int, 0, len(in.Progress.UploadedParts))
	for _, part := range in.Progress.UploadedParts {
		uploadedIndexes = append(uploadedIndexes, part.PartNumber)
	}
	res.Progress = CalcUploadProgress(uploadedIndexes, in.Progress.ShardCount)
	return
}

// ListParts 列出已上传的分片
func (d *MinioDriver) ListParts(ctx context.Context, uploadId string) (parts []UploadedPartInfo, err error) {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	if progress == nil {
		return nil, ErrMultipartNotFound
	}
	return progress.UploadedParts, nil
}

// CompleteMultipartUpload 完成分片上传（MinIO在UploadPart中已自动完成）
func (d *MinioDriver) CompleteMultipartUpload(ctx context.Context, uploadId string) (objectKey string, err error) {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return "", err
	}
	if progress == nil {
		return "", ErrMultipartNotFound
	}
	return progress.ObjectKey, nil
}

// AbortMultipartUpload 取消分片上传
func (d *MinioDriver) AbortMultipartUpload(ctx context.Context, uploadId string) (err error) {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return err
	}
	if progress == nil {
		return nil // 已经不存在，视为取消成功
	}

	client, cfg, err := d.getClient(context.Background())
	if err != nil {
		return err
	}

	// 删除临时分片文件
	for _, p := range progress.UploadedParts {
		client.RemoveObject(context.Background(), cfg.MinioBucket, p.ETag, minio.RemoveObjectOptions{})
	}

	// 删除进度记录
	return DelMultipartProgress(context.Background(), progress)
}
