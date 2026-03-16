package nos

import (
	"bytes"
	"fmt"
	ierrs "iTi-FrameGo/internal/errors"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/util/grand"
)

// extractVideoFrame 从视频中提取关键帧
func (s *sNos) extractVideoFrame(videoContent []byte, width, height, quality int) ([]byte, string, error) {
	// 创建临时目录
	tempDir := filepath.Join(os.TempDir(), "video_thumbnails")
	if !gfile.Exists(tempDir) {
		if err := gfile.Mkdir(tempDir); err != nil {
			return nil, "", gerror.WrapCode(ierrs.ErrNosThumbnailGenerateFail, err)
		}
	}

	// 生成临时文件名
	videoFile := filepath.Join(tempDir, grand.S(16)+".mp4")
	imageFile := filepath.Join(tempDir, grand.S(16)+".jpg")

	// 清理临时文件
	defer func() {
		gfile.Remove(videoFile)
		gfile.Remove(imageFile)
	}()

	// 保存视频到临时文件
	if err := gfile.PutBytes(videoFile, videoContent); err != nil {
		return nil, "", gerror.WrapCode(ierrs.ErrNosThumbnailGenerateFail, err)
	}

	// 使用ffmpeg提取第1秒的帧
	// ffmpeg -i input.mp4 -ss 00:00:01 -vframes 1 -q:v 2 output.jpg
	args := []string{
		"-i", videoFile,
		"-ss", "00:00:01", // 从第1秒开始
		"-vframes", "1", // 只提取1帧
		"-q:v", fmt.Sprintf("%d", 100-quality), // 质量（ffmpeg的q:v是反向的，2最好，31最差）
	}

	// 如果指定了尺寸，添加缩放参数
	if width > 0 && height > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2", width, height, width, height))
	} else if width > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale=%d:-1", width))
	} else if height > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale=-1:%d", height))
	}

	args = append(args, imageFile)

	// 执行ffmpeg命令
	cmd := exec.Command("ffmpeg", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		// 如果ffmpeg不可用，返回友好的错误信息
		if _, lookErr := exec.LookPath("ffmpeg"); lookErr != nil {
			return nil, "", gerror.WrapCode(ierrs.ErrNosThumbnailGenerateFail, lookErr)
		}
		return nil, "", gerror.WrapCode(ierrs.ErrNosThumbnailGenerateFail, fmt.Errorf("extract video frame failed: %w, stderr: %s", err, stderr.String()))
	}

	// 读取生成的图片
	imageContent := gfile.GetBytes(imageFile)
	if len(imageContent) == 0 {
		return nil, "", gerror.NewCode(ierrs.ErrNosThumbnailGenerateFail)
	}

	return imageContent, "image/jpeg", nil
}

// extractVideoFrameWithGo 使用纯Go实现提取视频帧（备用方案）
// 注意：这个方法需要额外的依赖库，如 github.com/3d0c/gmf
func (s *sNos) extractVideoFrameWithGo(videoContent []byte, width, height, quality int) ([]byte, string, error) {
	// TODO: 实现纯Go的视频帧提取
	// 可以使用 github.com/3d0c/gmf 或其他Go视频处理库
	// 这里暂时返回错误
	return nil, "", gerror.NewCode(ierrs.ErrNosThumbnailGenerateFail)
}
