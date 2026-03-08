package storager

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
	"io"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/qiniu/go-sdk/v7/auth"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
)

// QiNiuDriver 七牛云对象存储驱动
type QiNiuDriver struct {
}

// getMac 获取七牛云认证
func (d *QiNiuDriver) getMac(ctx context.Context) (*qbox.Mac, *model.StorageConfig, error) {
	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return nil, nil, err
	}

	if cfg.QiNiuPath == "" {
		return nil, nil, ErrInvalidConfig
	}

	mac := qbox.NewMac(cfg.QiNiuAccessKey, cfg.QiNiuSecretKey)
	return mac, cfg, nil
}

// getStorageConfig 获取存储配置
func (d *QiNiuDriver) getStorageConfig(ctx context.Context, cfg *model.StorageConfig) (*storage.Config, error) {
	storageConfig := &storage.Config{
		UseHTTPS:      true,  // 是否使用https域名
		UseCdnDomains: false, // 上传是否使用CDN上传加速
	}

	// 空间对应的机房
	region, err := storage.GetRegion(cfg.QiNiuAccessKey, cfg.QiNiuBucket)
	if err != nil {
		return nil, err
	}
	storageConfig.Region = region

	return storageConfig, nil
}

// PutObject 上传到七牛云对象存储
func (d *QiNiuDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error) {
	mac, cfg, err := d.getMac(ctx)
	if err != nil {
		return "", err
	}

	// 应用选项
	options := ApplyPutOptions(opts...)
	objectKey = options.ObjectKey

	putPolicy := storage.PutPolicy{
		Scope: cfg.QiNiuBucket,
	}
	token := putPolicy.UploadToken(mac)

	storageConfig, err := d.getStorageConfig(ctx, cfg)
	if err != nil {
		return "", err
	}

	err = storage.NewFormUploader(storageConfig).Put(ctx, &storage.PutRet{}, token, objectKey, reader, options.Size, &storage.PutExtra{})
	return
}

// GetObject 获取文件内容
func (d *QiNiuDriver) GetObject(ctx context.Context, objectKey string) (content []byte, err error) {
	// 七牛云需要通过HTTP下载文件
	mac, cfg, err := d.getMac(ctx)
	if err != nil {
		return nil, err
	}

	// 生成私有下载链接
	deadline := time.Now().Add(time.Hour).Unix()
	credentials := auth.New(mac.AccessKey, string(mac.SecretKey))
	privateURL := storage.MakePrivateURL(credentials, cfg.QiNiuDomain, objectKey, deadline)

	// 通过HTTP下载文件
	resp, err := g.Client().Get(ctx, privateURL)
	if err != nil {
		return nil, gerror.Wrap(err, "下载文件失败")
	}
	defer resp.Close()

	return resp.ReadAll(), nil
}

// GetObjectURL 获取文件访问URL
func (d *QiNiuDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (url string, err error) {
	mac, cfg, err := d.getMac(ctx)
	if err != nil {
		return "", err
	}

	// 应用选项
	options := ApplyGetURLOptions(opts...)

	baseURL := cfg.QiNiuDomain + "/" + objectKey

	// 私有访问，生成签名URL
	if options.AccessType == consts.FileAccessPrivate {
		expireSeconds := options.ExpireSeconds
		if expireSeconds <= 0 {
			expireSeconds = 3600 // 默认1小时
		}
		deadline := time.Now().Add(time.Duration(expireSeconds) * time.Second).Unix()
		// 使用七牛云的私有URL签名方法，需要auth.Credentials
		credentials := auth.New(mac.AccessKey, string(mac.SecretKey))
		privateAccessURL := storage.MakePrivateURL(credentials, cfg.QiNiuDomain, objectKey, deadline)
		return privateAccessURL, nil
	}

	// 公开访问
	return baseURL, nil
}

// DeleteObject 删除文件
func (d *QiNiuDriver) DeleteObject(ctx context.Context, objectKey string) (err error) {
	mac, cfg, err := d.getMac(ctx)
	if err != nil {
		return err
	}

	bucketManager := storage.NewBucketManager(mac, nil)
	return bucketManager.Delete(cfg.QiNiuBucket, objectKey)
}

// ObjectExists 检查文件是否存在
func (d *QiNiuDriver) ObjectExists(ctx context.Context, objectKey string) (exists bool, err error) {
	mac, cfg, err := d.getMac(ctx)
	if err != nil {
		return false, err
	}

	bucketManager := storage.NewBucketManager(mac, nil)
	_, err = bucketManager.Stat(cfg.QiNiuBucket, objectKey)
	if err != nil {
		// 如果是文件不存在的错误
		if err.Error() == "no such file or directory" {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

// GetThumbnailURL 获取缩略图URL
// 七牛云支持图片处理
func (d *QiNiuDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (url string, err error) {
	_, cfg, err := d.getMac(ctx)
	if err != nil {
		return "", err
	}

	// 使用七牛云图片处理参数
	// 格式：原图URL?imageView2/1/w/宽度/h/高度
	baseURL := cfg.QiNiuDomain + "/" + objectKey

	if width > 0 && height > 0 {
		return fmt.Sprintf("%s?imageView2/1/w/%d/h/%d", baseURL, width, height), nil
	} else if width > 0 {
		return fmt.Sprintf("%s?imageView2/1/w/%d", baseURL, width), nil
	} else if height > 0 {
		return fmt.Sprintf("%s?imageView2/1/h/%d", baseURL, height), nil
	}

	return baseURL, nil
}

// InitiateMultipartUpload 初始化分片上传
func (d *QiNiuDriver) InitiateMultipartUpload(ctx context.Context, in *InitiateMultipartUploadInput) (res *MultipartProgress, err error) {
	mac, cfg, err := d.getMac(ctx)
	if err != nil {
		return nil, err
	}

	// 七牛云使用分片上传v2
	putPolicy := storage.PutPolicy{
		Scope: cfg.QiNiuBucket + ":" + in.ObjectKey,
	}
	upToken := putPolicy.UploadToken(mac)

	res = new(MultipartProgress)
	res.UploadId, err = GenUploadId(ctx, in.Md5)
	if err != nil {
		return nil, err
	}
	res.ThirdUploadId = upToken // 七牛云使用token作为上传凭证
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
func (d *QiNiuDriver) UploadPart(ctx context.Context, in *UploadPartInput) (res *UploadPartOutput, err error) {
	_, cfg, err := d.getMac(ctx)
	if err != nil {
		return nil, err
	}

	storageConfig, err := d.getStorageConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	// 打开分片文件
	reader, err := in.File.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	// 七牛云分片上传使用ResumeUploaderV2
	resumeUploader := storage.NewResumeUploaderV2(storageConfig)
	ret := storage.PutRet{}

	// 使用分片上传
	putExtra := storage.RputV2Extra{
		PartSize: in.File.Size,
	}

	err = resumeUploader.Put(ctx, &ret, in.Progress.ThirdUploadId, in.Progress.ObjectKey, reader, in.File.Size, &putExtra)
	if err != nil {
		return nil, err
	}

	// 更新上传进度
	in.Progress.UploadedParts = append(in.Progress.UploadedParts, UploadedPartInfo{
		PartNumber: in.Index,
		ETag:       ret.Hash,
		Size:       in.File.Size,
	})
	if err = UpdateMultipartProgress(ctx, in.Progress); err != nil {
		return nil, err
	}

	res = new(UploadPartOutput)

	// 检查是否全部上传完毕
	if len(in.Progress.UploadedParts) == in.Progress.ShardCount {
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
func (d *QiNiuDriver) ListParts(ctx context.Context, uploadId string) (parts []UploadedPartInfo, err error) {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	if progress == nil {
		return nil, ErrMultipartNotFound
	}
	return progress.UploadedParts, nil
}

// CompleteMultipartUpload 完成分片上传（七牛云在UploadPart中已自动完成）
func (d *QiNiuDriver) CompleteMultipartUpload(ctx context.Context, uploadId string) (objectKey string, err error) {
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
func (d *QiNiuDriver) AbortMultipartUpload(ctx context.Context, uploadId string) (err error) {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return err
	}
	if progress == nil {
		return nil // 已经不存在，视为取消成功
	}

	// 七牛云分片上传取消只需删除进度记录
	// 未完成的分片会自动过期清理
	return DelMultipartProgress(context.Background(), progress)
}
