package nos

import (
	"bytes"
	ierrs "iTi-FrameGo/internal/errors"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"

	"github.com/disintegration/imaging"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/image/bmp"
	"golang.org/x/image/webp"
)

// resizeImage 调整图片大小
func (s *sNos) resizeImage(imageContent []byte, extension string, width, height, quality int) ([]byte, string, error) {
	// 解码图片
	img, format, err := image.Decode(bytes.NewReader(imageContent))
	if err != nil {
		return nil, "", gerror.WrapCode(ierrs.ErrNosThumbnailGenerateFail, err)
	}

	// 如果宽高都为0，返回原图
	if width == 0 && height == 0 {
		return imageContent, getMimeType(format), nil
	}

	// 计算缩放后的尺寸（保持宽高比）
	var resized image.Image
	if width > 0 && height > 0 {
		// 指定了宽高，按比例缩放并裁剪
		resized = imaging.Fill(img, width, height, imaging.Center, imaging.Lanczos)
	} else if width > 0 {
		// 只指定宽度
		resized = imaging.Resize(img, width, 0, imaging.Lanczos)
	} else {
		// 只指定高度
		resized = imaging.Resize(img, 0, height, imaging.Lanczos)
	}

	// 编码图片
	var buf bytes.Buffer
	switch format {
	case "jpeg", "jpg":
		err = jpeg.Encode(&buf, resized, &jpeg.Options{Quality: quality})
	case "png":
		err = png.Encode(&buf, resized)
	case "gif":
		err = gif.Encode(&buf, resized, nil)
	case "bmp":
		err = bmp.Encode(&buf, resized)
	default:
		// 默认使用JPEG格式
		err = jpeg.Encode(&buf, resized, &jpeg.Options{Quality: quality})
		format = "jpeg"
	}

	if err != nil {
		return nil, "", gerror.WrapCode(ierrs.ErrNosThumbnailGenerateFail, err)
	}

	return buf.Bytes(), getMimeType(format), nil
}

// getMimeType 根据图片格式获取MIME类型
func getMimeType(format string) string {
	switch format {
	case "jpeg", "jpg":
		return "image/jpeg"
	case "png":
		return "image/png"
	case "gif":
		return "image/gif"
	case "bmp":
		return "image/bmp"
	case "webp":
		return "image/webp"
	default:
		return "image/jpeg"
	}
}

// init 注册额外的图片格式解码器
func init() {
	// 注册webp解码器
	image.RegisterFormat("webp", "RIFF????WEBPVP8", webp.Decode, webp.DecodeConfig)
	// 注册bmp解码器
	image.RegisterFormat("bmp", "BM", bmp.Decode, bmp.DecodeConfig)
}
