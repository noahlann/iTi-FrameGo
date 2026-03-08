package storager

import (
	"bytes"
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
	"io"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	upload "github.com/ufilesdk-dev/ufile-gosdk"
)

// UCloudDriver UCloud对象存储驱动
type UCloudDriver struct {
}

// getClient 获取UCloud客户端
func (d *UCloudDriver) getClient(ctx context.Context) (*upload.UFileRequest, *model.StorageConfig, error) {
	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return nil, nil, err
	}

	if cfg.UCloudPath == "" {
		return nil, nil, ErrInvalidConfig
	}

	client, err := upload.NewFileRequest(&upload.Config{
		PublicKey:       cfg.UCloudPublicKey,
		PrivateKey:      cfg.UCloudPrivateKey,
		BucketHost:      cfg.UCloudBucketHost,
		BucketName:      cfg.UCloudBucketName,
		FileHost:        cfg.UCloudFileHost,
		Endpoint:        cfg.UCloudEndpoint,
		VerifyUploadMD5: false,
	}, nil)
	if err != nil {
		return nil, nil, err
	}

	return client, cfg, nil
}

// PutObject 上传到UCloud对象存储
func (d *UCloudDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error) {
	client, _, err := d.getClient(ctx)
	if err != nil {
		return "", err
	}

	// 应用选项
	options := ApplyPutOptions(opts...)
	objectKey = options.ObjectKey

	err = client.IOPut(reader, objectKey, "")
	return
}

// GetObject 获取文件内容
func (d *UCloudDriver) GetObject(ctx context.Context, objectKey string) (content []byte, err error) {
	// UCloud通过HTTP下载文件
	client, _, err := d.getClient(ctx)
	if err != nil {
		return nil, err
	}

	// 生成私有下载URL
	privateURL := client.GetPrivateURL(objectKey, time.Hour)

	// 通过HTTP下载文件
	resp, err := g.Client().Get(ctx, privateURL)
	if err != nil {
		return nil, gerror.Wrap(err, "下载文件失败")
	}
	defer resp.Close()

	return resp.ReadAll(), nil
}

// GetObjectURL 获取文件访问URL
func (d *UCloudDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (url string, err error) {
	client, cfg, err := d.getClient(ctx)
	if err != nil {
		return "", err
	}

	// 应用选项
	options := ApplyGetURLOptions(opts...)

	// 私有访问，生成签名URL
	if options.AccessType == consts.FileAccessPrivate {
		expireSeconds := options.ExpireSeconds
		if expireSeconds <= 0 {
			expireSeconds = 3600 // 默认1小时
		}
		// UCloud的GetPrivateURL参数是time.Duration类型
		return client.GetPrivateURL(objectKey, time.Duration(expireSeconds)*time.Second), nil
	}

	// 公开访问
	return cfg.UCloudEndpoint + "/" + objectKey, nil
}

// DeleteObject 删除文件
func (d *UCloudDriver) DeleteObject(ctx context.Context, objectKey string) (err error) {
	client, _, err := d.getClient(ctx)
	if err != nil {
		return err
	}

	return client.DeleteFile(objectKey)
}

// ObjectExists 检查文件是否存在
func (d *UCloudDriver) ObjectExists(ctx context.Context, objectKey string) (exists bool, err error) {
	client, _, err := d.getClient(ctx)
	if err != nil {
		return false, err
	}

	// 通过HeadFile检查文件是否存在
	err = client.HeadFile(objectKey)
	if err != nil {
		// 如果是404错误，说明文件不存在
		return false, nil
	}

	return true, nil
}

// GetThumbnailURL 获取缩略图URL
// UCloud支持图片处理
func (d *UCloudDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (url string, err error) {
	_, cfg, err := d.getClient(ctx)
	if err != nil {
		return "", err
	}

	// 使用UCloud图片处理参数
	// 格式：原图URL?iopcmd=thumbnail&type=6&width=宽度&height=高度
	baseURL := cfg.UCloudEndpoint + "/" + objectKey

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
func (d *UCloudDriver) InitiateMultipartUpload(ctx context.Context, in *InitiateMultipartUploadInput) (res *MultipartProgress, err error) {
	client, _, err := d.getClient(ctx)
	if err != nil {
		return nil, err
	}

	// UCloud初始化分片上传
	state, err := client.InitiateMultipartUpload(in.ObjectKey, "")
	if err != nil {
		return nil, err
	}

	res = new(MultipartProgress)
	res.UploadId, err = GenUploadId(ctx, in.Md5)
	if err != nil {
		return nil, err
	}
	res.ThirdUploadId = state.UploadID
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
func (d *UCloudDriver) UploadPart(ctx context.Context, in *UploadPartInput) (res *UploadPartOutput, err error) {
	client, _, err := d.getClient(ctx)
	if err != nil {
		return nil, err
	}

	// 打开分片文件
	reader, err := in.File.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	// 读取分片内容到buffer
	content, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	// UCloud上传分片 - 重新初始化state
	state, err := client.InitiateMultipartUpload(in.Progress.ObjectKey, "")
	if err != nil {
		return nil, err
	}
	state.UploadID = in.Progress.ThirdUploadId

	// 上传分片
	err = client.UploadPart(bytes.NewBuffer(content), state, in.Index)
	if err != nil {
		return nil, err
	}

	// 更新上传进度
	in.Progress.UploadedParts = append(in.Progress.UploadedParts, UploadedPartInfo{
		PartNumber: in.Index,
		ETag:       "",
		Size:       in.File.Size,
	})
	if err = UpdateMultipartProgress(ctx, in.Progress); err != nil {
		return nil, err
	}

	res = new(UploadPartOutput)

	// 检查是否全部上传完毕
	if len(in.Progress.UploadedParts) == in.Progress.ShardCount {
		// 完成分片上传
		finishState, err := client.InitiateMultipartUpload(in.Progress.ObjectKey, "")
		if err != nil {
			return nil, err
		}
		finishState.UploadID = in.Progress.ThirdUploadId

		err = client.FinishMultipartUpload(finishState)
		if err != nil {
			return nil, gerror.Wrap(err, "完成分片上传失败")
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
func (d *UCloudDriver) ListParts(ctx context.Context, uploadId string) (parts []UploadedPartInfo, err error) {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	if progress == nil {
		return nil, ErrMultipartNotFound
	}
	return progress.UploadedParts, nil
}

// CompleteMultipartUpload 完成分片上传
func (d *UCloudDriver) CompleteMultipartUpload(ctx context.Context, uploadId string) (objectKey string, err error) {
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

	// 完成分片上传
	finishState, err := client.InitiateMultipartUpload(progress.ObjectKey, "")
	if err != nil {
		return "", err
	}
	finishState.UploadID = progress.ThirdUploadId

	err = client.FinishMultipartUpload(finishState)
	if err != nil {
		return "", gerror.Wrap(err, "完成分片上传失败")
	}

	// 删除进度记录
	if err = DelMultipartProgress(ctx, progress); err != nil {
		return "", err
	}

	return progress.ObjectKey, nil
}

// AbortMultipartUpload 取消分片上传
func (d *UCloudDriver) AbortMultipartUpload(ctx context.Context, uploadId string) (err error) {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return err
	}
	if progress == nil {
		return nil // 已经不存在，视为取消成功
	}

	client, _, err := d.getClient(context.Background())
	if err != nil {
		return err
	}

	// UCloud取消分片上传
	state, err := client.InitiateMultipartUpload(progress.ObjectKey, "")
	if err != nil {
		return err
	}
	state.UploadID = progress.ThirdUploadId

	err = client.AbortMultipartUpload(state)
	if err != nil {
		return err
	}

	// 删除进度记录
	return DelMultipartProgress(context.Background(), progress)
}
