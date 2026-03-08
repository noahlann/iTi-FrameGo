package api

import (
	"context"
	"iTi-FrameGo/api/api/common"
	"iTi-FrameGo/internal/logic/common/nos"
	"iTi-FrameGo/utility/http"

	"github.com/gogf/gf/v2/net/ghttp"
)

// FilePreview 文件预览
func (c *ControllerCommon) FilePreview(ctx context.Context, req *common.FilePreviewReq) (res *common.FilePreviewRes, err error) {
	// 获取HTTP请求对象
	r := ghttp.RequestFromCtx(ctx)

	// 获取文件信息
	fileInfo, err := nos.New().GetFileInfo(ctx, req.IdOrKey)
	if err != nil {
		return nil, err
	}

	// 获取文件内容
	content, err := nos.New().GetFileContent(ctx, fileInfo)
	if err != nil {
		return nil, err
	}

	// 设置响应头（预览模式）
	http.SetFileHeaders(r, fileInfo.Filename, fileInfo.MimeType, false)

	// 直接写入响应
	r.Response.Write(content)

	return
}

// FileDownload 文件下载
func (c *ControllerCommon) FileDownload(ctx context.Context, req *common.FileDownloadReq) (res *common.FileDownloadRes, err error) {
	// 获取HTTP请求对象
	r := ghttp.RequestFromCtx(ctx)

	// 获取文件信息
	fileInfo, err := nos.New().GetFileInfo(ctx, req.IdOrKey)
	if err != nil {
		return nil, err
	}

	// 获取文件内容
	content, err := nos.New().GetFileContent(ctx, fileInfo)
	if err != nil {
		return nil, err
	}

	// 确定下载文件名
	filename := req.Filename
	if filename == "" {
		filename = fileInfo.Filename
	}

	// 设置响应头（下载模式）
	http.SetDownloadHeaders(r, filename, fileInfo.MimeType)

	// 直接写入响应
	r.Response.Write(content)

	return
}

// FileThumbnail 文件缩略图
func (c *ControllerCommon) FileThumbnail(ctx context.Context, req *common.FileThumbnailReq) (res *common.FileThumbnailRes, err error) {
	// 获取HTTP请求对象
	r := ghttp.RequestFromCtx(ctx)

	// 获取文件信息
	fileInfo, err := nos.New().GetFileInfo(ctx, req.IdOrKey)
	if err != nil {
		return nil, err
	}

	// 获取缩略图
	thumbnailContent, mimeType, err := nos.New().GetThumbnail(ctx, fileInfo, req.Width, req.Height, req.Quality)
	if err != nil {
		return nil, err
	}

	// 如果没有返回mimeType，使用原文件的mimeType
	if mimeType == "" {
		mimeType = fileInfo.MimeType
	}

	// 设置响应头（图片预览模式）
	http.SetImageHeaders(r, fileInfo.Filename, mimeType)

	// 直接写入响应
	r.Response.Write(thumbnailContent)

	return
}
