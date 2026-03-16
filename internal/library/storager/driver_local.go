package storager

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/utility/errs"
	"iTi-FrameGo/utility/hash"

	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
)

// LocalDriver 本地存储驱动
// 作为基础驱动，实现所有 StorageDriver 接口方法
type LocalDriver struct {
	mu       sync.RWMutex
	config   *model.StorageConfig
	rootDir  string
	tempDir  string   // 分片上传临时目录
	fileLock sync.Map // 文件锁，防止并发操作
}

// NewLocalDriver 创建本地存储驱动
func NewLocalDriver(cfg *model.StorageConfig, serverRoot string) *LocalDriver {
	// 创建临时目录
	tempDir := filepath.Join(serverRoot, "multipart")
	if !gfile.Exists(tempDir) {
		_ = gfile.Mkdir(tempDir)
	}

	return &LocalDriver{
		config:  cfg,
		rootDir: serverRoot,
		tempDir: tempDir,
	}
}

// PutObject 上传文件对象（流式写入）
func (d *LocalDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error) {
	options := ApplyPutOptions(opts...)

	// 生成对象键
	if options.ObjectKey == "" {
		objectKey, err = d.generateObjectKey(ctx, options)
		if err != nil {
			return "", err
		}
	} else {
		objectKey = options.ObjectKey
	}

	// 获取文件锁
	lock := d.getFileLock(objectKey)
	lock.Lock()
	defer lock.Unlock()

	// 创建目录
	fullPath := filepath.Join(d.rootDir, objectKey)
	if err := gfile.Mkdir(filepath.Dir(fullPath)); err != nil {
		return "", errs.Wrap(ErrUploadFailed, err)
	}

	// 流式写入文件
	file, err := os.Create(fullPath)
	if err != nil {
		return "", errs.Wrap(ErrUploadFailed, err)
	}
	defer file.Close()

	_, err = io.Copy(file, reader)
	if err != nil {
		_ = os.Remove(fullPath) // 删除失败的文件
		return "", errs.Wrap(ErrUploadFailed, err)
	}

	return objectKey, nil
}

// GetObject 获取文件对象内容（流式读取）
func (d *LocalDriver) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	if objectKey == "" {
		return nil, ErrInvalidObjectKey
	}

	// 获取文件锁
	lock := d.getFileLock(objectKey)
	lock.RLock()
	defer lock.RUnlock()

	fullPath := filepath.Join(d.rootDir, objectKey)
	if !gfile.Exists(fullPath) {
		return nil, ErrObjectNotFound
	}

	file, err := os.Open(fullPath)
	if err != nil {
		return nil, errs.Wrap(ErrDownloadFailed, err)
	}

	return file, nil
}

// GetObjectURL 获取文件对象访问URL
func (d *LocalDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (url string, err error) {
	if objectKey == "" {
		return "", ErrInvalidObjectKey
	}

	if !strings.HasPrefix(objectKey, "/") {
		objectKey = "/" + objectKey
	}

	options := ApplyGetURLOptions(opts...)
	if options.AccessType == "private" {
		// 私有文件，返回下载链接
		// 本地文件直接返回文件路径
		return d.config.LocalFileBaseURL + objectKey, nil
	}

	// 公共文件，返回直接访问URL
	return d.config.LocalFileBaseURL + objectKey, nil
}

// DeleteObject 删除文件对象
func (d *LocalDriver) DeleteObject(ctx context.Context, objectKey string) error {
	if objectKey == "" {
		return ErrInvalidObjectKey
	}

	// 获取文件锁
	lock := d.getFileLock(objectKey)
	lock.Lock()
	defer lock.Unlock()

	fullPath := filepath.Join(d.rootDir, objectKey)
	if !gfile.Exists(fullPath) {
		return ErrObjectNotFound
	}

	if err := os.Remove(fullPath); err != nil {
		return errs.Wrap(ErrDeleteFailed, err)
	}

	// 删除空目录
	dir := filepath.Dir(fullPath)
	if gfile.IsEmpty(dir) {
		_ = os.Remove(dir)
	}

	return nil
}

// ObjectExists 检查文件对象是否存在
func (d *LocalDriver) ObjectExists(ctx context.Context, objectKey string) (exists bool, err error) {
	if objectKey == "" {
		return false, ErrInvalidObjectKey
	}

	fullPath := filepath.Join(d.rootDir, objectKey)
	return gfile.Exists(fullPath), nil
}

// GetThumbnailURL 获取缩略图URL
func (d *LocalDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int,
	opts ...GetURLOption) (url string, err error) {

	if d.config.LocalThumbBaseURL == "" {
		return "", nil // 未配置缩略图
	}

	if objectKey == "" {
		return "", ErrInvalidObjectKey
	}

	// 生成缩略图URL
	thumbURL := fmt.Sprintf("%s/%s?w=%d&h=%d", d.config.LocalThumbBaseURL, objectKey, width, height)
	return thumbURL, nil
}

// InitiateMultipartUpload 初始化分片上传
func (d *LocalDriver) InitiateMultipartUpload(ctx context.Context, objectKey string,
	opts ...PutOption) (*MultipartUpload, error) {
	options := ApplyPutOptions(opts...)

	// 生成对象键
	var err error
	if options.ObjectKey == "" {
		objectKey, err = d.generateObjectKey(ctx, options)
		if err != nil {
			return nil, err
		}
	} else {
		objectKey = options.ObjectKey
	}

	// 创建分片上传目录
	uploadId := fmt.Sprintf("upload-%d-%s", gtime.Timestamp(), hash.CalcStringMd5(objectKey))
	uploadDir := filepath.Join(d.tempDir, uploadId)
	if err = gfile.Mkdir(uploadDir); err != nil {
		return nil, errs.Wrap(ErrUploadFailed, err)
	}

	// 保存 objectKey 到元数据文件
	metaFile := filepath.Join(uploadDir, ".objectkey")
	if err = gfile.PutContents(metaFile, objectKey); err != nil {
		_ = os.RemoveAll(uploadDir)
		return nil, errs.Wrap(ErrStorageError, err)
	}
	GetTempFileManager().TrackTempPath(uploadDir, 24*time.Hour)

	return &MultipartUpload{
		UploadId:  uploadId,
		ObjectKey: objectKey,
	}, nil
}

// UploadPart 上传分片
func (d *LocalDriver) UploadPart(ctx context.Context, uploadId string, partNumber int,
	reader io.Reader, size int64) (*UploadPartResult, error) {
	if uploadId == "" {
		return nil, ErrInvalidObjectKey
	}

	uploadDir := filepath.Join(d.tempDir, uploadId)
	if !gfile.Exists(uploadDir) {
		return nil, ErrMultipartNotFound
	}

	// 创建分片文件
	partFile := filepath.Join(uploadDir, fmt.Sprintf("part-%d", partNumber))
	file, err := os.Create(partFile)
	if err != nil {
		return nil, errs.Wrap(ErrUploadFailed, err)
	}
	defer file.Close()

	// 流式写入分片
	written, err := io.Copy(file, reader)
	if err != nil {
		_ = os.Remove(partFile) // 删除失败的分片
		return nil, errs.Wrap(ErrUploadFailed, err)
	}

	if written != size {
		_ = os.Remove(partFile) // 删除大小不匹配的分片
		return nil, ErrUploadFailed
	}

	// 计算ETag（使用MD5）
	etag := hash.CalcStringMd5(fmt.Sprintf("%d-%d", partNumber, size))

	return &UploadPartResult{
		PartNumber: partNumber,
		ETag:       etag,
		Size:       size,
	}, nil
}

// ListParts 列出已上传的分片
func (d *LocalDriver) ListParts(ctx context.Context, uploadId string) ([]UploadPartResult, error) {
	if uploadId == "" {
		return nil, ErrInvalidObjectKey
	}

	uploadDir := filepath.Join(d.tempDir, uploadId)
	if !gfile.Exists(uploadDir) {
		return nil, ErrMultipartNotFound
	}

	// 读取所有分片文件
	files, err := gfile.ScanDir(uploadDir, "part-*")
	if err != nil {
		return nil, errs.Wrap(ErrStorageError, err)
	}

	var parts []UploadPartResult
	for _, file := range files {
		partNumber, err := parsePartNumber(file)
		if err != nil {
			continue // 跳过格式错误的文件
		}

		// 计算文件大小和ETag
		size := gfile.Size(file)
		etag := hash.CalcStringMd5(fmt.Sprintf("%d-%d", partNumber, size))

		parts = append(parts, UploadPartResult{
			PartNumber: partNumber,
			ETag:       etag,
			Size:       size,
		})
	}

	// 按分片号排序
	parts = sortPartsByNumber(parts)

	return parts, nil
}

// CompleteMultipartUpload 完成分片上传
func (d *LocalDriver) CompleteMultipartUpload(ctx context.Context, uploadId string,
	parts []CompletePart) (objectKey string, err error) {
	if uploadId == "" {
		return "", ErrInvalidObjectKey
	}

	uploadDir := filepath.Join(d.tempDir, uploadId)
	if !gfile.Exists(uploadDir) {
		return "", ErrMultipartNotFound
	}

	// 从元数据文件读取 objectKey
	metaFile := filepath.Join(uploadDir, ".objectkey")
	objectKey = gfile.GetContents(metaFile)
	if objectKey == "" {
		return "", ErrMergeFailed
	}

	// 检查所有分片是否存在
	for _, part := range parts {
		partFile := filepath.Join(uploadDir, fmt.Sprintf("part-%d", part.PartNumber))
		if !gfile.Exists(partFile) {
			return "", ErrMergeFailed
		}
	}

	// 合并分片到目标文件
	fullPath := filepath.Join(d.rootDir, objectKey)
	if err := d.mergePartFiles(uploadDir, parts, fullPath); err != nil {
		return "", err
	}

	// 清理分片目录
	_ = GetTempFileManager().DeleteTempFile(uploadDir)

	return objectKey, nil
}

// AbortMultipartUpload 取消分片上传
func (d *LocalDriver) AbortMultipartUpload(ctx context.Context, uploadId string) error {
	if uploadId == "" {
		return ErrInvalidObjectKey
	}

	uploadDir := filepath.Join(d.tempDir, uploadId)
	if !gfile.Exists(uploadDir) {
		return nil // 已不存在，视为取消成功
	}

	// 删除分片目录
	if err := GetTempFileManager().DeleteTempFile(uploadDir); err != nil {
		return errs.Wrap(ErrDeleteFailed, err)
	}

	return nil
}

// generateObjectKey 生成对象键
func (d *LocalDriver) generateObjectKey(ctx context.Context, options *PutOptions) (string, error) {
	// 使用默认的日期分类生成器
	generator := &DateObjectKeyGenerator{}
	hash := hash.CalcStringMd5(fmt.Sprintf("%d-%d", gtime.Timestamp(), options.Size))
	ext := getFileExt(options.ObjectKey)
	basePath := d.config.LocalPath
	if basePath == "" {
		basePath = "uploads"
	}
	return generator.Generate(basePath, hash, ext), nil
}

// getFileLock 获取文件锁
func (d *LocalDriver) getFileLock(objectKey string) *sync.RWMutex {
	lock, ok := d.fileLock.Load(objectKey)
	if !ok {
		newLock := &sync.RWMutex{}
		lock, _ = d.fileLock.LoadOrStore(objectKey, newLock)
	}
	return lock.(*sync.RWMutex)
}

// parsePartNumber 解析分片号
func parsePartNumber(filename string) (int, error) {
	base := filepath.Base(filename)
	if !strings.HasPrefix(base, "part-") {
		return 0, ErrInvalidObjectKey
	}
	partStr := strings.TrimPrefix(base, "part-")
	return strconv.Atoi(partStr)
}

// sortPartsByNumber 按分片号排序
func sortPartsByNumber(parts []UploadPartResult) []UploadPartResult {
	// 简单的冒泡排序（分片数通常不多）
	for i := 0; i < len(parts); i++ {
		for j := i + 1; j < len(parts); j++ {
			if parts[i].PartNumber > parts[j].PartNumber {
				parts[i], parts[j] = parts[j], parts[i]
			}
		}
	}
	return parts
}

// mergePartFiles 合并分片文件
func (d *LocalDriver) mergePartFiles(uploadDir string, parts []CompletePart, targetFile string) error {
	// 创建目标目录
	if err := gfile.Mkdir(filepath.Dir(targetFile)); err != nil {
		return errs.Wrap(ErrMergeFailed, err)
	}

	// 创建目标文件
	file, err := os.Create(targetFile)
	if err != nil {
		return errs.Wrap(ErrMergeFailed, err)
	}
	defer file.Close()

	// 按顺序合并分片
	for _, part := range parts {
		partFile := filepath.Join(uploadDir, fmt.Sprintf("part-%d", part.PartNumber))
		if !gfile.Exists(partFile) {
			return ErrMergeFailed
		}

		src, err := os.Open(partFile)
		if err != nil {
			return errs.Wrap(ErrMergeFailed, err)
		}

		_, copyErr := io.Copy(file, src)
		src.Close()
		if copyErr != nil {
			return errs.Wrap(ErrMergeFailed, copyErr)
		}
	}

	return nil
}
