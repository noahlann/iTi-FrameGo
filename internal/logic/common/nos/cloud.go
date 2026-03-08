package nos

import (
	"context"
	"iTi-FrameGo/internal/library/storager"
	"iTi-FrameGo/internal/model/entity"
	"io"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// getThumbnailFromCloud 从云厂商获取缩略图
func (s *sNos) getThumbnailFromCloud(ctx context.Context, fileInfo *entity.SysFile, width, height int) ([]byte, string, error) {
	// 获取缩略图URL
	thumbnailURL, err := storager.GetThumbnailURL(ctx, fileInfo.FilePath, fileInfo.Driver, width, height)
	if err != nil {
		return nil, "", gerror.Wrap(err, "获取缩略图URL失败")
	}

	// 通过HTTP下载缩略图
	resp, err := g.Client().Get(ctx, thumbnailURL)
	if err != nil {
		return nil, "", gerror.Wrap(err, "下载缩略图失败")
	}
	defer resp.Close()

	// 检查HTTP状态码
	if resp.StatusCode != 200 {
		return nil, "", gerror.Newf("下载缩略图失败，HTTP状态码: %d", resp.StatusCode)
	}

	// 读取响应内容
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", gerror.Wrap(err, "读取缩略图内容失败")
	}

	// 获取Content-Type
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = fileInfo.MimeType
	}

	return content, contentType, nil
}
