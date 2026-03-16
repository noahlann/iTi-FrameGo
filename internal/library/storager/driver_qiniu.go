package storager

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"iTi-FrameGo/internal/model"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/qiniu/go-sdk/v7/auth"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"iTi-FrameGo/utility/errs"
)

// QiNiuDriver 七牛云对象存储驱动
type QiNiuDriver struct {
	config *model.StorageConfig
	mac    *qbox.Mac
}

// NewQiNiuDriver 创建七牛云驱动
func NewQiNiuDriver(config *model.StorageConfig) (*QiNiuDriver, error) {
	mac := qbox.NewMac(config.QiNiuAccessKey, config.QiNiuSecretKey)
	return &QiNiuDriver{
		config: config,
		mac:    mac,
	}, nil
}

// getStorageRegionConfig 获取存储区域配置
func (d *QiNiuDriver) getStorageRegionConfig() (*storage.Config, error) {
	storageConfig := &storage.Config{
		UseHTTPS:      true,
		UseCdnDomains: false,
	}

	region, err := storage.GetRegion(d.config.QiNiuAccessKey, d.config.QiNiuBucket)
	if err != nil {
		return nil, err
	}
	storageConfig.Region = region

	return storageConfig, nil
}

// PutObject 上传到七牛云
func (d *QiNiuDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error) {
	options := ApplyPutOptions(opts...)
	objectKey = options.ObjectKey

	putPolicy := storage.PutPolicy{
		Scope: d.config.QiNiuBucket,
	}
	upToken := putPolicy.UploadToken(d.mac)

	storageConfig, err := d.getStorageRegionConfig()
	if err != nil {
		return "", err
	}

	err = storage.NewFormUploader(storageConfig).Put(ctx, &storage.PutRet{}, upToken, objectKey, reader, options.Size, &storage.PutExtra{})
	return
}

// GetObject 获取文件内容（流式）
func (d *QiNiuDriver) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	deadline := time.Now().Add(time.Hour).Unix()
	credentials := auth.New(d.mac.AccessKey, string(d.mac.SecretKey))
	privateURL := storage.MakePrivateURL(credentials, d.config.QiNiuDomain, objectKey, deadline)

	resp, err := g.Client().Get(ctx, privateURL)
	if err != nil {
		return nil, errs.Wrap(ErrDownloadFailed, err)
	}

	return resp.Body, nil
}

// GetObjectURL 获取文件访问URL
func (d *QiNiuDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (url string, err error) {
	options := ApplyGetURLOptions(opts...)

	baseURL := d.config.QiNiuDomain + "/" + objectKey

	if options.AccessType == "private" {
		expireSeconds := options.ExpireSeconds
		if expireSeconds <= 0 {
			expireSeconds = 3600
		}
		deadline := time.Now().Add(time.Duration(expireSeconds) * time.Second).Unix()
		credentials := auth.New(d.mac.AccessKey, string(d.mac.SecretKey))
		return storage.MakePrivateURL(credentials, d.config.QiNiuDomain, objectKey, deadline), nil
	}

	return baseURL, nil
}

// DeleteObject 删除文件
func (d *QiNiuDriver) DeleteObject(ctx context.Context, objectKey string) (err error) {
	bucketManager := storage.NewBucketManager(d.mac, nil)
	return bucketManager.Delete(d.config.QiNiuBucket, objectKey)
}

// ObjectExists 检查文件是否存在
func (d *QiNiuDriver) ObjectExists(ctx context.Context, objectKey string) (exists bool, err error) {
	bucketManager := storage.NewBucketManager(d.mac, nil)
	_, err = bucketManager.Stat(d.config.QiNiuBucket, objectKey)
	if err != nil {
		if err.Error() == "no such file or directory" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetThumbnailURL 获取缩略图URL
func (d *QiNiuDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (url string, err error) {
	baseURL := d.config.QiNiuDomain + "/" + objectKey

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
func (d *QiNiuDriver) InitiateMultipartUpload(ctx context.Context, objectKey string, opts ...PutOption) (*MultipartUpload, error) {
	putPolicy := storage.PutPolicy{
		Scope: d.config.QiNiuBucket + ":" + objectKey,
	}
	upToken := putPolicy.UploadToken(d.mac)

	// 七牛云使用 token 作为上传凭证，编码到 uploadId 中
	return &MultipartUpload{
		UploadId:  d.encodeUploadId(upToken, objectKey),
		ObjectKey: objectKey,
	}, nil
}

// UploadPart 上传分片
func (d *QiNiuDriver) UploadPart(ctx context.Context, uploadId string, partNumber int, reader io.Reader, size int64) (*UploadPartResult, error) {
	upToken, objectKey := d.decodeUploadId(uploadId)

	storageConfig, err := d.getStorageRegionConfig()
	if err != nil {
		return nil, err
	}

	// 七牛 ResumeUploaderV2.Put 需要 io.ReaderAt，先读取到内存
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, errs.Wrap(ErrUploadFailed, err)
	}
	readerAt := bytes.NewReader(data)

	resumeUploader := storage.NewResumeUploaderV2(storageConfig)
	ret := storage.PutRet{}

	putExtra := storage.RputV2Extra{
		PartSize: int64(len(data)),
	}

	err = resumeUploader.Put(ctx, &ret, upToken, objectKey, readerAt, int64(len(data)), &putExtra)
	if err != nil {
		return nil, err
	}

	return &UploadPartResult{
		PartNumber: partNumber,
		ETag:       ret.Hash,
		Size:       int64(len(data)),
	}, nil
}

// ListParts 列出已上传的分片（七牛云不直接支持，返回空）
func (d *QiNiuDriver) ListParts(ctx context.Context, uploadId string) ([]UploadPartResult, error) {
	return make([]UploadPartResult, 0), nil
}

// CompleteMultipartUpload 完成分片上传（七牛云在 UploadPart 中已自动完成）
func (d *QiNiuDriver) CompleteMultipartUpload(ctx context.Context, uploadId string, parts []CompletePart) (string, error) {
	_, objectKey := d.decodeUploadId(uploadId)
	return objectKey, nil
}

// AbortMultipartUpload 取消分片上传
func (d *QiNiuDriver) AbortMultipartUpload(ctx context.Context, uploadId string) error {
	// 七牛云分片上传取消只需让 token 过期，不需要主动操作
	return nil
}

// encodeUploadId 编码 uploadId
func (d *QiNiuDriver) encodeUploadId(token, objectKey string) string {
	return token + "|" + objectKey
}

// decodeUploadId 解码 uploadId
func (d *QiNiuDriver) decodeUploadId(uploadId string) (token, objectKey string) {
	for i := 0; i < len(uploadId); i++ {
		if uploadId[i] == '|' {
			return uploadId[:i], uploadId[i+1:]
		}
	}
	return uploadId, ""
}
