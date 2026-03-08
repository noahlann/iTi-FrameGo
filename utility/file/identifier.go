package file

import (
	"github.com/gogf/gf/v2/text/gstr"
)

// IsFileKey 判断字符串是文件Key还是文件ID
// 文件Key包含扩展名（如：5d41402abc4b2a76b9719d911017c592.jpg）
// 文件ID是32字节的guid（如：1a2b3c4d5e6f7g8h9i0j1k2l3m4n5o6p）
func IsFileKey(str string) bool {
	if str == "" {
		return false
	}

	// 包含扩展名，是Key
	if gstr.Contains(str, ".") {
		return true
	}

	// 默认认为是ID
	return false
}
