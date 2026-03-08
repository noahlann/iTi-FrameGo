package storager

import (
	"context"
	"fmt"
	"iTi-FrameGo/utility/http"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

// LocalDriver 本地存储驱动
type LocalDriver struct{}

// PutObject 上传到本地
func (d *LocalDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error) {
	// 应用选项
	options := ApplyPutOptions(opts...)
	objectKey = options.ObjectKey

	// 获取静态路径配置
	sp := g.Cfg().MustGet(ctx, "server.serverRoot")
	if sp.IsEmpty() {
		return "", ErrInvalidConfig
	}

	// 完整物理路径
	fullPath := strings.Trim(sp.String(), "/") + "/" + objectKey

	// 确保目录存在
	dir := filepath.Dir(fullPath)
	if !gfile.Exists(dir) {
		if err = gfile.Mkdir(dir); err != nil {
			return "", gerror.Wrap(err, "创建目录失败")
		}
	}

	// 读取并保存文件
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", gerror.Wrap(err, "读取文件失败")
	}

	if err = gfile.PutBytes(fullPath, data); err != nil {
		return "", ErrUploadFailed
	}

	return objectKey, nil
}

// GetObject 获取文件内容
func (d *LocalDriver) GetObject(ctx context.Context, objectKey string) ([]byte, error) {
	sp := g.Cfg().MustGet(ctx, "server.serverRoot")
	if sp.IsEmpty() {
		return nil, ErrInvalidConfig
	}

	realPath := strings.Trim(sp.String(), "/") + "/" + objectKey
	if !gfile.Exists(realPath) {
		return nil, ErrObjectNotFound
	}

	return gfile.GetBytes(realPath), nil
}

// GetObjectURL 获取文件访问URL
func (d *LocalDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (string, error) {
	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return "", err
	}

	// 本地存储不支持私有访问，统一返回公开URL
	if cfg.LocalFileBaseURL != "" {
		baseURL := cfg.LocalFileBaseURL
		if strings.HasPrefix(baseURL, "/") {
			baseURL = http.GetAddr(ctx) + baseURL
		}
		return baseURL + "/" + objectKey, nil
	}

	return http.GetAddr(ctx) + "/" + objectKey, nil
}

// DeleteObject 删除文件
func (d *LocalDriver) DeleteObject(ctx context.Context, objectKey string) error {
	sp := g.Cfg().MustGet(ctx, "server.serverRoot")
	if sp.IsEmpty() {
		return ErrInvalidConfig
	}

	realPath := strings.Trim(sp.String(), "/") + "/" + objectKey
	if !gfile.Exists(realPath) {
		return nil // 文件不存在，视为删除成功
	}

	if err := gfile.Remove(realPath); err != nil {
		return ErrDeleteFailed
	}
	return nil
}

// ObjectExists 检查文件是否存在
func (d *LocalDriver) ObjectExists(ctx context.Context, objectKey string) (bool, error) {
	sp := g.Cfg().MustGet(ctx, "server.serverRoot")
	if sp.IsEmpty() {
		return false, ErrInvalidConfig
	}

	realPath := strings.Trim(sp.String(), "/") + "/" + objectKey
	return gfile.Exists(realPath), nil
}

// GetThumbnailURL 获取缩略图URL
func (d *LocalDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return "", err
	}

	if cfg.LocalThumbBaseURL != "" {
		baseURL := cfg.LocalThumbBaseURL
		if strings.HasPrefix(baseURL, "/") {
			baseURL = http.GetAddr(ctx) + baseURL
		}
		return fmt.Sprintf("%s/%s?w=%d&h=%d", baseURL, objectKey, width, height), nil
	}

	// 返回原图URL
	return d.GetObjectURL(ctx, objectKey)
}

// InitiateMultipartUpload 初始化分片上传
func (d *LocalDriver) InitiateMultipartUpload(ctx context.Context, in *InitiateMultipartUploadInput) (*MultipartProgress, error) {
	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return nil, err
	}

	mp := &MultipartProgress{
		Meta:          in.Meta,
		ShardCount:    in.ShardCount,
		UploadedParts: make([]UploadedPartInfo, 0),
		CreatedAt:     gtime.Now(),
	}

	mp.UploadId, err = GenUploadId(ctx, in.Md5)
	if err != nil {
		return nil, err
	}

	mp.ObjectKey = GenObjectKey(cfg.LocalPath, in.Md5, gfile.Ext(in.Filename))

	if err = CreateMultipartProgress(ctx, mp); err != nil {
		return nil, err
	}

	return mp, nil
}

// UploadPart 上传分片
func (d *LocalDriver) UploadPart(ctx context.Context, in *UploadPartInput) (*UploadPartOutput, error) {
	sp := g.Cfg().MustGet(ctx, "server.serverRoot")
	if sp.IsEmpty() {
		return nil, ErrInvalidConfig
	}

	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return nil, err
	}

	if cfg.LocalPath == "" {
		return nil, ErrInvalidConfig
	}

	spStr := strings.Trim(sp.String(), "/") + "/"
	partFilePath := spStr + cfg.LocalPath + "tmp/" + in.Md5

	// 写入分片文件
	in.File.Filename = gconv.String(in.Index)
	if _, err = in.File.Save(partFilePath, false); err != nil {
		return nil, ErrUploadFailed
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

	res := &UploadPartOutput{}

	// 检查是否全部上传完毕
	if len(in.Progress.UploadedParts) == in.Progress.ShardCount {
		// 删除进度统计
		if err = DelMultipartProgress(ctx, in.Progress); err != nil {
			return nil, err
		}

		// 合并文件
		finalPath := spStr + in.Progress.ObjectKey
		if err = mergePartFile(partFilePath, finalPath); err != nil {
			return nil, ErrMergeFailed
		}

		// 删除临时分片
		if err = os.RemoveAll(partFilePath); err != nil {
			return nil, gerror.Wrap(err, "删除临时分片文件失败")
		}

		// 保存文件记录
		attachment, err := SaveFileRecord(ctx, in.Progress.Meta, in.Progress.ObjectKey, cfg.Drive)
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

	return res, nil
}

// ListParts 列出已上传的分片
func (d *LocalDriver) ListParts(ctx context.Context, uploadId string) ([]UploadedPartInfo, error) {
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
func (d *LocalDriver) CompleteMultipartUpload(ctx context.Context, uploadId string) (string, error) {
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
func (d *LocalDriver) AbortMultipartUpload(ctx context.Context, uploadId string) error {
	progress, err := GetMultipartProgress(ctx, uploadId)
	if err != nil {
		return err
	}
	if progress == nil {
		return nil
	}

	// 删除临时分片文件
	sp := g.Cfg().MustGet(ctx, "server.serverRoot")
	if !sp.IsEmpty() {
		cfg, _ := getStorageConfig(ctx)
		if cfg != nil {
			partFilePath := strings.Trim(sp.String(), "/") + "/" + cfg.LocalPath + "tmp/" + progress.Meta.Md5
			if gfile.Exists(partFilePath) {
				os.RemoveAll(partFilePath)
			}
		}
	}

	return DelMultipartProgress(ctx, progress)
}

// mergePartFile 合并分片文件
func mergePartFile(srcPath, dstPath string) error {
	dir, err := os.ReadDir(srcPath)
	if err != nil {
		return err
	}

	// 按分片序号排序
	sort.Slice(dir, func(i, j int) bool {
		iIndex, _ := strconv.Atoi(dir[i].Name())
		jIndex, _ := strconv.Atoi(dir[j].Name())
		return iIndex < jIndex
	})

	// 合并分片
	for _, file := range dir {
		filePath := filepath.Join(srcPath, file.Name())
		if err = gfile.PutBytesAppend(dstPath, gfile.GetBytes(filePath)); err != nil {
			return err
		}
	}

	return nil
}
