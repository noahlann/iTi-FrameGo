package http

import (
	"net/url"

	"github.com/gogf/gf/v2/net/ghttp"
)

// SetFileHeaders 设置文件响应头
// filename: 文件名
// contentType: 内容类型（如：image/jpeg, application/pdf）
// isDownload: 是否为下载模式（true=下载，false=预览）
func SetFileHeaders(r *ghttp.Request, filename string, contentType string, isDownload bool) {
	if contentType != "" {
		r.Response.Header().Set("Content-Type", contentType)
	}

	// URL编码文件名，避免中文乱码
	encodedFilename := url.QueryEscape(filename)

	if isDownload {
		// 下载模式：设置 Content-Disposition 为 attachment
		r.Response.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"; filename*=UTF-8''`+encodedFilename)
	} else {
		// 预览模式：设置 Content-Disposition 为 inline
		r.Response.Header().Set("Content-Disposition", `inline; filename="`+filename+`"; filename*=UTF-8''`+encodedFilename)
	}

	// 设置缓存控制
	r.Response.Header().Set("Cache-Control", "public, max-age=31536000")
	r.Response.Header().Set("Accept-Ranges", "bytes")
}

// SetImageHeaders 设置图片响应头（预览模式）
func SetImageHeaders(r *ghttp.Request, filename string, contentType string) {
	SetFileHeaders(r, filename, contentType, false)
}

// SetDownloadHeaders 设置下载响应头（下载模式）
func SetDownloadHeaders(r *ghttp.Request, filename string, contentType string) {
	SetFileHeaders(r, filename, contentType, true)
}
