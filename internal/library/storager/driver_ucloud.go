package storager

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"iTi-FrameGo/internal/model"

	"github.com/gogf/gf/v2/frame/g"
	upload "github.com/ufilesdk-dev/ufile-gosdk"
	"iTi-FrameGo/utility/errs"
)

// UCloudDriver UCloud对象存储驱动
type UCloudDriver struct {
	config    *model.StorageConfig
	sdkConfig *upload.Config
}

// NewUCloudDriver 创建UCloud驱动
func NewUCloudDriver(config *model.StorageConfig) (*UCloudDriver, error) {
	sdkConfig := &upload.Config{
		PublicKey:       config.UCloudPublicKey,
		PrivateKey:      config.UCloudPrivateKey,
		BucketHost:      config.UCloudBucketHost,
		BucketName:      config.UCloudBucketName,
		FileHost:        config.UCloudFileHost,
		Endpoint:        config.UCloudEndpoint,
		VerifyUploadMD5: false,
	}

	return &UCloudDriver{
		config:    config,
		sdkConfig: sdkConfig,
	}, nil
}

// newClient 创建新的 UCloud 客户端（每次调用创建，因为 SDK 不保证线程安全）
func (d *UCloudDriver) newClient() (*upload.UFileRequest, error) {
	return upload.NewFileRequest(d.sdkConfig, nil)
}

// PutObject 上传到UCloud
func (d *UCloudDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error) {
	client, err := d.newClient()
	if err != nil {
		return "", err
	}

	options := ApplyPutOptions(opts...)
	objectKey = options.ObjectKey

	err = client.IOPut(reader, objectKey, "")
	return
}

// GetObject 获取文件内容（流式）
func (d *UCloudDriver) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	client, err := d.newClient()
	if err != nil {
		return nil, err
	}

	privateURL := client.GetPrivateURL(objectKey, time.Hour)

	resp, err := g.Client().Get(ctx, privateURL)
	if err != nil {
		return nil, errs.Wrap(ErrDownloadFailed, err)
	}

	return resp.Body, nil
}

// GetObjectURL 获取文件访问URL
func (d *UCloudDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (string, error) {
	options := ApplyGetURLOptions(opts...)

	if options.AccessType == "private" {
		client, err := d.newClient()
		if err != nil {
			return "", err
		}
		expireSeconds := options.ExpireSeconds
		if expireSeconds <= 0 {
			expireSeconds = 3600
		}
		return client.GetPrivateURL(objectKey, time.Duration(expireSeconds)*time.Second), nil
	}

	return d.config.UCloudEndpoint + "/" + objectKey, nil
}

// DeleteObject 删除文件
func (d *UCloudDriver) DeleteObject(ctx context.Context, objectKey string) error {
	client, err := d.newClient()
	if err != nil {
		return err
	}
	return client.DeleteFile(objectKey)
}

// ObjectExists 检查文件是否存在
func (d *UCloudDriver) ObjectExists(ctx context.Context, objectKey string) (bool, error) {
	client, err := d.newClient()
	if err != nil {
		return false, err
	}

	err = client.HeadFile(objectKey)
	if err != nil {
		return false, nil
	}
	return true, nil
}

// GetThumbnailURL 获取缩略图URL
func (d *UCloudDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
	baseURL := d.config.UCloudEndpoint + "/" + objectKey

	if width > 0 && height > 0 {
		return fmt.Sprintf("%s?iopcmd=thumbnail&type=6&width=%d&height=%d", baseURL, width, height), nil
	} else if width > 0 {
		return fmt.Sprintf("%s?iopcmd=thumbnail&type=6&width=%d", baseURL, width), nil
	} else if height > 0 {
		return fmt.Sprintf("%s?iopcmd=thumbnail&type=6&height=%d", baseURL, height), nil
	}

	return baseURL, nil
}

// InitiateMultipartUpload 初始化分片上传
func (d *UCloudDriver) InitiateMultipartUpload(ctx context.Context, objectKey string, opts ...PutOption) (*MultipartUpload, error) {
	client, err := d.newClient()
	if err != nil {
		return nil, err
	}

	state, err := client.InitiateMultipartUpload(objectKey, "")
	if err != nil {
		return nil, err
	}

	return &MultipartUpload{
		UploadId:  d.encodeUploadId(state.UploadID, objectKey),
		ObjectKey: objectKey,
	}, nil
}

// UploadPart 上传分片
func (d *UCloudDriver) UploadPart(ctx context.Context, uploadId string, partNumber int, reader io.Reader, size int64) (*UploadPartResult, error) {
	client, err := d.newClient()
	if err != nil {
		return nil, err
	}

	ucloudUploadId, objectKey := d.decodeUploadId(uploadId)

	// 重新初始化 state（UCloud SDK 要求）
	state, err := client.InitiateMultipartUpload(objectKey, "")
	if err != nil {
		return nil, err
	}
	state.UploadID = ucloudUploadId

	if seeker, ok := reader.(io.Seeker); ok {
		if _, err = seeker.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
	}

	// UCloud SDK 的 UploadPart 仅接受 *bytes.Buffer，无法直接流式传入文件句柄。
	buffer := bytes.NewBuffer(make([]byte, 0, maxInt64(size, 0)))
	if _, err = io.Copy(buffer, reader); err != nil {
		return nil, err
	}

	err = client.UploadPart(buffer, state, partNumber)
	if err != nil {
		return nil, err
	}

	if size <= 0 {
		size = int64(buffer.Len())
	}

	return &UploadPartResult{
		PartNumber: partNumber,
		ETag:       "",
		Size:       size,
	}, nil
}

func maxInt64(value, fallback int64) int {
	if value <= 0 {
		return int(fallback)
	}
	return int(value)
}

// ListParts 列出已上传的分片
func (d *UCloudDriver) ListParts(ctx context.Context, uploadId string) ([]UploadPartResult, error) {
	return make([]UploadPartResult, 0), nil
}

// CompleteMultipartUpload 完成分片上传
func (d *UCloudDriver) CompleteMultipartUpload(ctx context.Context, uploadId string, parts []CompletePart) (string, error) {
	client, err := d.newClient()
	if err != nil {
		return "", err
	}

	ucloudUploadId, objectKey := d.decodeUploadId(uploadId)

	state, err := client.InitiateMultipartUpload(objectKey, "")
	if err != nil {
		return "", err
	}
	state.UploadID = ucloudUploadId

	err = client.FinishMultipartUpload(state)
	if err != nil {
		return "", errs.Wrap(ErrMergeFailed, err)
	}

	return objectKey, nil
}

// AbortMultipartUpload 取消分片上传
func (d *UCloudDriver) AbortMultipartUpload(ctx context.Context, uploadId string) error {
	client, err := d.newClient()
	if err != nil {
		return err
	}

	ucloudUploadId, objectKey := d.decodeUploadId(uploadId)

	state, err := client.InitiateMultipartUpload(objectKey, "")
	if err != nil {
		return err
	}
	state.UploadID = ucloudUploadId

	return client.AbortMultipartUpload(state)
}

// encodeUploadId 编码 uploadId
func (d *UCloudDriver) encodeUploadId(ucloudUploadId, objectKey string) string {
	return ucloudUploadId + "|" + objectKey
}

// decodeUploadId 解码 uploadId
func (d *UCloudDriver) decodeUploadId(uploadId string) (ucloudUploadId, objectKey string) {
	for i := 0; i < len(uploadId); i++ {
		if uploadId[i] == '|' {
			return uploadId[:i], uploadId[i+1:]
		}
	}
	return uploadId, ""
}
