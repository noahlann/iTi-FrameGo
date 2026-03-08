// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"iTi-FrameGo/internal/library/iorm/handler"
	"iTi-FrameGo/internal/library/storager"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	IFile interface {
		// GetFileInfo 获取文件信息
		// 支持通过ID或FileKey获取
		GetFileInfo(ctx context.Context, idOrKey string) (*entity.SysFile, error)
		// GetFileContent 获取文件内容
		GetFileContent(ctx context.Context, idOrKey string) ([]byte, error)
		// GetFileURL 获取文件访问URL
		GetFileURL(ctx context.Context, idOrKey string, opts ...storager.GetURLOption) (string, error)
		// Model 文件Orm模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// ListOrPage 获取文件列表或分页
		ListOrPage(ctx context.Context, in *systemdto.FileQueryInp) (list []*systemdto.FileItem, totalCount int, err error)
		// Detail 获取文件详情
		Detail(ctx context.Context, id string) (res *systemdto.FileDetailModel, err error)
		// Update 更新文件
		Update(ctx context.Context, in *systemdto.FileUpdateInp) error
		// Delete 删除文件
		Delete(ctx context.Context, in *basedto.IdsInp) error
		// Stats 文件统计
		Stats(ctx context.Context) (*systemdto.FileStatsModel, error)
		// GetFileById 根据ID获取文件
		GetFileById(ctx context.Context, id string) (*entity.SysFile, error)
		// UpdateFileUrl 更新文件URL
		UpdateFileUrl(ctx context.Context, id string, url string) error
		// InitiateMultipart 初始化分片上传
		InitiateMultipart(ctx context.Context, in *storager.InitiateMultipartUploadInput) (*storager.CheckMultipartModel, error)
		// UploadPart 上传分片
		UploadPart(ctx context.Context, in *storager.UploadPartInput) (*storager.UploadPartOutput, error)
		// CompleteMultipart 完成分片上传
		CompleteMultipart(ctx context.Context, uploadId string) (*storager.UploadPartOutput, error)
		// AbortMultipart 取消分片上传
		AbortMultipart(ctx context.Context, uploadId string) error
		// GetOrCreateMultipartProgress 获取或创建分片上传进度
		GetOrCreateMultipartProgress(ctx context.Context, in *storager.InitiateMultipartUploadInput) (*storager.MultipartProgress, error)
		// GetMultipartProgress 获取分片上传进度
		GetMultipartProgress(ctx context.Context, uploadId string) (*storager.MultipartProgress, error)
		// CreateMultipartProgress 创建分片上传进度
		CreateMultipartProgress(ctx context.Context, in *storager.MultipartProgress) error
		// UpdateMultipartProgress 更新分片上传进度
		UpdateMultipartProgress(ctx context.Context, in *storager.MultipartProgress) error
		// DelMultipartProgress 删除分片上传进度
		DelMultipartProgress(ctx context.Context, in *storager.MultipartProgress) error
		// GenUploadId 生成上传ID
		GenUploadId(ctx context.Context, md5 string) (string, error)
		// CalcUploadProgress 计算上传进度
		CalcUploadProgress(uploadedIndex []int, shardCount int) float64
		// ListParts 列出已上传的分片
		ListParts(ctx context.Context, uploadId string) ([]storager.UploadedPartInfo, error)
		// GetThumbnail 获取缩略图
		// 支持图片和视频文件
		GetThumbnail(ctx context.Context, idOrKey string, width int, height int, quality int) ([]byte, string, error)
		// Upload 上传文件
		Upload(ctx context.Context, file *ghttp.UploadFile, opts ...UploadOption) (*UploadResult, error)
		// UploadBatch 批量上传文件
		UploadBatch(ctx context.Context, files []*ghttp.UploadFile, opts ...UploadOption) ([]*UploadResult, error)
		// CheckFileExists 检查文件是否已存在（秒传检测）
		CheckFileExists(ctx context.Context, hash string) (*entity.SysFile, error)
		// SaveFileRecord 保存文件记录到数据库
		SaveFileRecord(ctx context.Context, meta *storager.FileMeta, objectKey string, driver string) (*entity.SysFile, error)
		// ValidateFile 验证文件类型和大小
		ValidateFile(ctx context.Context, meta *storager.FileMeta, fileType string) error
	}
)

var (
	localFile IFile
)

func File() IFile {
	if localFile == nil {
		panic("implement not found for interface IFile, forgot register?")
	}
	return localFile
}

func RegisterFile(i IFile) {
	localFile = i
}
