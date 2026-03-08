package nos

import (
	"context"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/storager"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/utility/file"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sNos struct{}

func init() {
	// 注册服务会在生成service时自动处理
}

func New() *sNos {
	return &sNos{}
}

// GetFileInfo 获取文件信息
// 支持通过ID或FileKey获取
func (s *sNos) GetFileInfo(ctx context.Context, idOrKey string) (*entity.SysFile, error) {
	if idOrKey == "" {
		return nil, gerror.New("文件标识不能为空")
	}

	var fileInfo *entity.SysFile
	var err error

	// 判断是ID还是FileKey
	if file.IsFileKey(idOrKey) {
		// 通过file_key查询
		err = dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().FileKey, idOrKey).Scan(&fileInfo)
	} else {
		// 通过ID查询
		err = dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().Id, idOrKey).Scan(&fileInfo)
	}

	if err != nil {
		return nil, gerror.Wrap(err, "查询文件信息失败")
	}

	if fileInfo == nil {
		return nil, gerror.New("文件不存在")
	}

	return fileInfo, nil
}

// GetFileContent 获取文件内容
func (s *sNos) GetFileContent(ctx context.Context, fileInfo *entity.SysFile) ([]byte, error) {
	if fileInfo == nil {
		return nil, gerror.New("文件信息不能为空")
	}

	// 使用存储驱动获取文件内容
	content, err := storager.GetObject(ctx, fileInfo.FilePath, fileInfo.Driver)
	if err != nil {
		return nil, gerror.Wrap(err, "获取文件内容失败")
	}

	return content, nil
}

// GetThumbnail 获取缩略图
// 支持图片和视频文件
func (s *sNos) GetThumbnail(ctx context.Context, fileInfo *entity.SysFile, width, height, quality int) ([]byte, string, error) {
	if fileInfo == nil {
		return nil, "", gerror.New("文件信息不能为空")
	}

	// 检查文件类型
	if !s.isSupportedThumbnailType(fileInfo.Kind) {
		return nil, "", gerror.New("不支持的文件类型，仅支持图片和视频")
	}

	// 判断存储驱动是否支持缩略图
	if s.driverSupportsThumbnail(fileInfo.Driver) {
		// 云厂商支持缩略图，获取缩略图URL并下载
		return s.getThumbnailFromCloud(ctx, fileInfo, width, height)
	}

	// 本地生成缩略图
	return s.generateThumbnailLocally(ctx, fileInfo, width, height, quality)
}

// isSupportedThumbnailType 检查是否支持缩略图
func (s *sNos) isSupportedThumbnailType(kind string) bool {
	return kind == storager.KindImg || kind == storager.KindVideo
}

// driverSupportsThumbnail 判断存储驱动是否支持缩略图
func (s *sNos) driverSupportsThumbnail(driver string) bool {
	switch driver {
	case "oss", "cos", "qiniu", "ucloud":
		return true
	case "local", "minio":
		return false
	default:
		return false
	}
}

// generateThumbnailLocally 本地生成缩略图
func (s *sNos) generateThumbnailLocally(ctx context.Context, fileInfo *entity.SysFile, width, height, quality int) ([]byte, string, error) {
	// 先获取原文件
	content, err := s.GetFileContent(ctx, fileInfo)
	if err != nil {
		return nil, "", err
	}

	// 根据文件类型生成缩略图
	if fileInfo.Kind == storager.KindVideo {
		// 视频文件：提取关键帧
		return s.extractVideoFrame(content, width, height, quality)
	}

	// 图片文件：生成缩略图
	return s.resizeImage(content, fileInfo.Extension, width, height, quality)
}
