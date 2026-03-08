package storager

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/utility/format"
	"iTi-FrameGo/utility/hash"
	"iTi-FrameGo/utility/util"
	"iTi-FrameGo/utility/validate"
	"io"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

// getStorageConfig 获取存储配置（从文件配置读取，避免循环依赖）
func getStorageConfig(ctx context.Context) (*model.StorageConfig, error) {
	var cfg model.StorageConfig
	err := g.Cfg().MustGet(ctx, "storage").Scan(&cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

// New 初始化存储驱动（已废弃，请使用 Get()）
// Deprecated: 使用 Get() 代替，以利用驱动实例缓存
func New(name ...string) StorageDriver {
	return Get(name...)
}

// IsSupportedDriver 检查是否支持指定的驱动
func IsSupportedDriver(driverName string) bool {
	switch driverName {
	case consts.StorageDriverLocal,
		consts.StorageDriverUCloud,
		consts.StorageDriverCos,
		consts.StorageDriverOss,
		consts.StorageDriverQiNiu,
		consts.StorageDriverMinio:
		return true
	default:
		return false
	}
}

// PutObject 上传文件对象
// driver 为空则使用默认驱动
func PutObject(ctx context.Context, reader io.Reader, driver string, opts ...PutOption) (objectKey string, err error) {
	// 调用驱动上传
	return Get(driver).PutObject(ctx, reader, opts...)
}

// GetObject 获取文件对象内容
// driver 为空则使用默认驱动
func GetObject(ctx context.Context, objectKey string, driver string) ([]byte, error) {
	return Get(driver).GetObject(ctx, objectKey)
}

// GetObjectURL 获取文件对象访问URL
// driver 为空则使用默认驱动
func GetObjectURL(ctx context.Context, objectKey string, driver string, opts ...GetURLOption) (string, error) {
	if objectKey == "" {
		return "", nil
	}

	if validate.IsURL(objectKey) {
		return objectKey, nil
	}

	return Get(driver).GetObjectURL(ctx, objectKey, opts...)
}

// DeleteObject 删除文件对象
// driver 为空则使用默认驱动
func DeleteObject(ctx context.Context, objectKey string, driver string) error {
	if objectKey == "" {
		return ErrInvalidObjectKey
	}

	return Get(driver).DeleteObject(ctx, objectKey)
}

// ObjectExists 检查文件对象是否存在
// driver 为空则使用默认驱动
func ObjectExists(ctx context.Context, objectKey string, driver string) (bool, error) {
	if objectKey == "" {
		return false, nil
	}

	return Get(driver).ObjectExists(ctx, objectKey)
}

// GetThumbnailURL 获取缩略图URL
// driver 为空则使用默认驱动
func GetThumbnailURL(ctx context.Context, objectKey string, driver string, width, height int) (string, error) {
	if objectKey == "" {
		return "", nil
	}

	return Get(driver).GetThumbnailURL(ctx, objectKey, width, height)
}

// CalcFileMd5 计算文件MD5
func CalcFileMd5(file *ghttp.UploadFile) (string, error) {
	reader, err := file.Open()
	if err != nil {
		return "", err
	}
	defer reader.Close()

	return hash.CalcMd5(reader)
}

// GetFileMeta 获取文件元数据
func GetFileMeta(file *ghttp.UploadFile) (*FileMeta, error) {
	meta := &FileMeta{
		Filename: file.Filename,
		Size:     file.Size,
		Ext:      gfile.Ext(file.Filename),
	}
	meta.Kind = GetFileKind(meta.Ext)
	meta.MimeType = GetFileMimeType(meta.Ext)

	md5, err := CalcFileMd5(file)
	if err != nil {
		return nil, err
	}
	meta.Md5 = md5

	return meta, nil
}

// ValidateFileMeta 验证文件元数据
func ValidateFileMeta(ctx context.Context, typ string, meta *FileMeta) error {
	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return err
	}

	switch typ {
	case KindImg:
		if !IsImgType(meta.Ext) {
			return ErrInvalidFileType
		}
		if cfg.ImageSize > 0 && meta.Size > cfg.ImageSize*1024*1024 {
			return gerror.Newf("图片大小不能超过%vMB", cfg.ImageSize)
		}
		if len(cfg.ImageType) > 0 && !validate.InSlice(strings.Split(cfg.ImageType, `,`), meta.Ext) {
			return ErrInvalidFileType
		}
	case KindDoc:
		if !IsDocType(meta.Ext) {
			return ErrInvalidFileType
		}
	case KindAudio:
		if !IsAudioType(meta.Ext) {
			return ErrInvalidFileType
		}
	case KindVideo:
		if !IsVideoType(meta.Ext) {
			return ErrInvalidFileType
		}
	case KindZip:
		if !IsZipType(meta.Ext) {
			return ErrInvalidFileType
		}
	case KindOther:
		fallthrough
	default:
		if cfg.FileSize > 0 && meta.Size > cfg.FileSize*1024*1024 {
			return ErrFileTooLarge
		}
		if len(cfg.FileType) > 0 && !validate.InSlice(strings.Split(cfg.FileType, `,`), meta.Ext) {
			return ErrInvalidFileType
		}
	}
	return nil
}

// GetDefaultBasePath 获取默认基础路径
func GetDefaultBasePath(ctx context.Context, driver string) string {
	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return "uploads/"
	}

	switch driver {
	case consts.StorageDriverLocal:
		return cfg.LocalPath
	case consts.StorageDriverOss:
		return cfg.OssPath
	case consts.StorageDriverCos:
		return cfg.CosPath
	case consts.StorageDriverQiNiu:
		return cfg.QiNiuPath
	case consts.StorageDriverUCloud:
		return cfg.UCloudPath
	case consts.StorageDriverMinio:
		return cfg.MinioPath
	default:
		return "uploads/"
	}
}

// HasFile 检查文件hash是否已存在
func HasFile(ctx context.Context, md5 string) (*entity.SysFile, error) {
	var file *entity.SysFile
	err := dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().FileHash, md5).Scan(&file)
	if err != nil {
		return nil, gerror.Wrap(err, "检查文件hash失败")
	}

	if file == nil {
		return nil, nil
	}

	// 更新最后访问时间
	if file.Id != "" {
		update := g.Map{
			dao.SysFile.Columns().Status:    consts.StatusEnabled,
			dao.SysFile.Columns().UpdatedAt: gtime.Now(),
		}
		_, _ = dao.SysFile.Ctx(ctx).WherePri(file.Id).Data(update).Update()
	}

	return file, nil
}

// SaveFileRecord 保存文件记录到数据库
func SaveFileRecord(ctx context.Context, meta *FileMeta, objectKey, driver string) (*entity.SysFile, error) {
	record := &entity.SysFile{
		Id:        guid.S(),
		CreatedBy: token.UserId(ctx),
		Driver:    driver,
		FileSize:  meta.Size,
		FilePath:  objectKey,
		FileKey:   meta.Md5 + meta.Ext,
		Filename:  meta.Filename,
		Kind:      meta.Kind,
		MimeType:  meta.MimeType,
		Extension: meta.Ext,
		FileHash:  meta.Md5,
		Status:    consts.StatusEnabled,
	}

	// 生成访问URL
	url, err := GetObjectURL(ctx, objectKey, driver)
	if err != nil {
		url = objectKey
	}
	record.Url = url

	_, err = dao.SysFile.Ctx(ctx).Data(record).OmitEmptyData().Insert()
	if err != nil {
		return nil, err
	}

	return record, nil
}

// ==================== 分片上传相关 ====================

// CheckMultipart 检查文件分片
func CheckMultipart(ctx context.Context, in *InitiateMultipartUploadInput) (*CheckMultipartModel, error) {
	res := new(CheckMultipartModel)

	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return nil, err
	}

	meta := &FileMeta{
		Filename: in.Filename,
		Size:     in.Size,
		Ext:      gfile.Ext(in.Filename),
		Md5:      in.Md5,
	}
	meta.Kind = GetFileKind(meta.Ext)
	meta.MimeType = GetFileMimeType(meta.Ext)

	if err = ValidateFileMeta(ctx, in.UploadType, meta); err != nil {
		return nil, err
	}

	result, err := HasFile(ctx, in.Md5)
	if err != nil {
		return nil, err
	}

	// 文件已存在，直接返回
	if result != nil && result.Driver == cfg.Drive && result.CreatedBy == token.UserId(ctx) {
		res.Attachment = result
		return res, nil
	}

	for i := 0; i < in.ShardCount; i++ {
		res.WaitUploadIndex = append(res.WaitUploadIndex, i+1)
	}

	in.Meta = meta
	progress, err := GetOrCreateMultipartProgress(ctx, in)
	if err != nil {
		return nil, err
	}

	uploadedIndexes := make([]int, 0, len(progress.UploadedParts))
	for _, part := range progress.UploadedParts {
		uploadedIndexes = append(uploadedIndexes, part.PartNumber)
	}

	if len(uploadedIndexes) > 0 {
		res.WaitUploadIndex = util.DifferenceSlice(uploadedIndexes, res.WaitUploadIndex)
	}

	if len(res.WaitUploadIndex) == 0 {
		res.WaitUploadIndex = make([]int, 0)
	}
	res.UploadId = progress.UploadId
	res.Progress = CalcUploadProgress(uploadedIndexes, progress.ShardCount)
	res.SizeFormat = format.FileSize(progress.Meta.Size)
	return res, nil
}

// CalcUploadProgress 计算上传进度
func CalcUploadProgress(uploadedIndex []int, shardCount int) float64 {
	return format.Round2Float64(float64(len(uploadedIndex)) / float64(shardCount) * 100)
}

// GenUploadId 生成上传ID
func GenUploadId(ctx context.Context, md5 string) (string, error) {
	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%v:%v@%v", md5, token.UserId(ctx), cfg.Drive), nil
}

// GetOrCreateMultipartProgress 获取或创建分片上传进度
func GetOrCreateMultipartProgress(ctx context.Context, in *InitiateMultipartUploadInput) (*MultipartProgress, error) {
	uploadId, err := GenUploadId(ctx, in.Md5)
	if err != nil {
		return nil, err
	}

	res, err := loadProgress(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	if res != nil {
		return res, nil
	}

	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return nil, err
	}

	// 生成 ObjectKey（在调用驱动之前）
	basePath := GetDefaultBasePath(ctx, cfg.Drive)
	objectKey := GenObjectKey(basePath, in.Md5, gfile.Ext(in.Filename))

	// 创建带有 ObjectKey 的输入
	inputWithKey := &InitiateMultipartUploadInput{
		UploadType: in.UploadType,
		Filename:   in.Filename,
		Size:       in.Size,
		Md5:        in.Md5,
		ShardCount: in.ShardCount,
		Meta:       in.Meta,
		ObjectKey:  objectKey,
	}

	return Get(cfg.Drive).InitiateMultipartUpload(ctx, inputWithKey)
}

// GetMultipartProgress 获取分片上传进度
func GetMultipartProgress(ctx context.Context, uploadId string) (*MultipartProgress, error) {
	return loadProgress(ctx, uploadId)
}

// CreateMultipartProgress 创建分片上传进度
func CreateMultipartProgress(ctx context.Context, in *MultipartProgress) error {
	return saveProgress(ctx, in)
}

// UpdateMultipartProgress 更新分片上传进度
func UpdateMultipartProgress(ctx context.Context, in *MultipartProgress) error {
	return saveProgress(ctx, in)
}

// DelMultipartProgress 删除分片上传进度
func DelMultipartProgress(ctx context.Context, in *MultipartProgress) error {
	return deleteProgress(ctx, in.UploadId)
}

// UploadPart 上传分片
func UploadPart(ctx context.Context, in *UploadPartInput) (*UploadPartOutput, error) {
	progress, err := loadProgress(ctx, in.UploadId)
	if err != nil {
		return nil, err
	}
	if progress == nil {
		return nil, ErrMultipartNotFound
	}
	in.Progress = progress

	// 检查分片是否已上传
	for _, part := range progress.UploadedParts {
		if part.PartNumber == in.Index {
			return nil, ErrPartAlreadyUploaded
		}
	}

	cfg, err := getStorageConfig(ctx)
	if err != nil {
		return nil, err
	}

	// 设置驱动
	in.Driver = cfg.Drive

	return Get(cfg.Drive).UploadPart(ctx, in)
}

// ListParts 列出已上传的分片
// driver 为空则使用默认驱动
func ListParts(ctx context.Context, uploadId string, driver string) ([]UploadedPartInfo, error) {
	return Get(driver).ListParts(ctx, uploadId)
}

// CompleteMultipartUpload 完成分片上传
// driver 为空则使用默认驱动
func CompleteMultipartUpload(ctx context.Context, uploadId string, driver string) (string, error) {
	return Get(driver).CompleteMultipartUpload(ctx, uploadId)
}

// AbortMultipartUpload 取消分片上传
// driver 为空则使用默认驱动
func AbortMultipartUpload(ctx context.Context, uploadId string, driver string) error {
	return Get(driver).AbortMultipartUpload(ctx, uploadId)
}
