package common

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ========== 文件预览 ==========

type FilePreviewReq struct {
	g.Meta  `path:"/nos/preview/{idOrKey}" tags:"Nos" method:"get" summary:"文件预览" dc:"支持通过文件ID或文件Key预览文件，返回文件流"`
	IdOrKey string `json:"idOrKey" dc:"文件ID或Key（路径参数）"`
}

type FilePreviewRes struct {
	g.Meta `mime:"*/*" dc:"返回文件流，Content-Type根据文件类型动态设置"`
}

// ========== 文件下载 ==========

type FileDownloadReq struct {
	g.Meta   `path:"/nos/download/{idOrKey}" tags:"Nos" method:"get" summary:"文件下载" dc:"支持通过文件ID或文件Key下载文件，返回文件流"`
	IdOrKey  string `json:"idOrKey" dc:"文件ID或Key（路径参数）"`
	Filename string `json:"filename" dc:"下载文件名（可选，不传则使用原文件名）"`
}

type FileDownloadRes struct {
	g.Meta `mime:"application/octet-stream" dc:"返回文件流，Content-Disposition设置为attachment"`
}

// ========== 文件缩略图 ==========

type FileThumbnailReq struct {
	g.Meta  `path:"/nos/thumbnail/{idOrKey}" tags:"Nos" method:"get" summary:"文件缩略图" dc:"支持图片和视频文件的缩略图生成，返回缩略图文件流"`
	IdOrKey string `json:"idOrKey" dc:"文件ID或Key（路径参数）"`
	Width   int    `json:"w" d:"200" v:"between:1,2000#宽度必须在1-2000之间" dc:"缩略图宽度"`
	Height  int    `json:"h" d:"200" v:"between:1,2000#高度必须在1-2000之间" dc:"缩略图高度"`
	Quality int    `json:"quality" d:"80" v:"between:1,100#质量必须在1-100之间" dc:"图片质量（1-100）"`
}

type FileThumbnailRes struct {
	g.Meta `mime:"image/*" dc:"返回缩略图文件流，Content-Type根据图片格式设置"`
}
