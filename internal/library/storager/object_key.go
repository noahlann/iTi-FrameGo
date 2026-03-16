package storager

import (
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/os/gtime"
)

// ObjectKeyGenerator 对象键生成器接口
type ObjectKeyGenerator interface {
	// Generate 生成对象键
	// basePath: 基础路径
	// hash: 文件hash
	// ext: 文件扩展名
	Generate(basePath, hash, ext string) string
}

// DefaultObjectKeyGenerator 默认对象键生成器
// 格式：basePath + hash + ext
// 例如：uploads/abc123.jpg
type DefaultObjectKeyGenerator struct{}

func (g *DefaultObjectKeyGenerator) Generate(basePath, hash, ext string) string {
	if basePath != "" && !strings.HasSuffix(basePath, "/") {
		basePath = basePath + "/"
	}
	return basePath + hash + ext
}

// DateObjectKeyGenerator 按日期分类的对象键生成器
// 格式：basePath + YYYY/MM/DD/ + hash + ext
// 例如：uploads/2024/02/10/abc123.jpg
type DateObjectKeyGenerator struct{}

func (g *DateObjectKeyGenerator) Generate(basePath, hash, ext string) string {
	if basePath != "" && !strings.HasSuffix(basePath, "/") {
		basePath = basePath + "/"
	}
	now := gtime.Now()
	return fmt.Sprintf("%s%d/%02d/%02d/%s%s", basePath, now.Year(), now.Month(), now.Day(), hash, ext)
}

// HashPrefixObjectKeyGenerator 按hash前缀分类的对象键生成器
// 格式：basePath + hash[0:2]/ + hash[2:4]/ + hash + ext
// 例如：uploads/ab/c1/abc123.jpg（避免单目录文件过多）
type HashPrefixObjectKeyGenerator struct{}

func (g *HashPrefixObjectKeyGenerator) Generate(basePath, hash, ext string) string {
	if basePath != "" && !strings.HasSuffix(basePath, "/") {
		basePath = basePath + "/"
	}
	if len(hash) >= 4 {
		return fmt.Sprintf("%s%s/%s/%s%s", basePath, hash[0:2], hash[2:4], hash, ext)
	}
	return basePath + hash + ext
}

// GenObjectKey 生成对象键（使用默认生成器）
func GenObjectKey(basePath, hash, ext string) string {
	return (&DefaultObjectKeyGenerator{}).Generate(basePath, hash, ext)
}

// GenObjectKeyWith 使用指定生成器生成对象键
func GenObjectKeyWith(generator ObjectKeyGenerator, basePath, hash, ext string) string {
	if generator == nil {
		generator = &DefaultObjectKeyGenerator{}
	}
	return generator.Generate(basePath, hash, ext)
}

// ObjectKeyGeneratorFunc 函数适配器，使普通函数实现 ObjectKeyGenerator 接口
type ObjectKeyGeneratorFunc func(basePath, hash, ext string) string

func (f ObjectKeyGeneratorFunc) Generate(basePath, hash, ext string) string {
	return f(basePath, hash, ext)
}
