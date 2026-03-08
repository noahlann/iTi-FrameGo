package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"strings"

	"github.com/gogf/gf/v2/encoding/gbase64"
	"golang.org/x/crypto/pbkdf2"
)

const (
	// DefaultSaltLength 默认 salt 长度（字节）
	DefaultSaltLength = 16
	// DefaultIterations 默认迭代次数
	DefaultIterations = 150000
	// DefaultKeyLength 默认密钥长度（SHA256 输出 32 字节）
	DefaultKeyLength = 32
	// HashFormat hash 格式：pbkdf2:sha256:迭代次数$salt$hash
	HashFormat = "pbkdf2:sha256:%d$%s$%s"
)

// HashPassword 快捷 hash 方法，只传入密码明文，使用默认参数生成 hash
// 返回格式：pbkdf2:sha256:迭代次数$salt$hash
// salt 为 base64 编码，hash 为十六进制编码
func HashPassword(password string) (string, error) {
	return HashPasswordWithParams(password, DefaultSaltLength, DefaultIterations, DefaultKeyLength)
}

// HashPasswordWithParams 自定义参数的 hash 方法
// password: 密码明文
// saltLength: salt 长度（字节）
// iterations: 迭代次数
// keyLength: 密钥长度（字节）
func HashPasswordWithParams(password string, saltLength, iterations, keyLength int) (string, error) {
	// 生成 salt
	salt, err := GenerateSalt(saltLength)
	if err != nil {
		return "", fmt.Errorf("生成 salt 失败: %w", err)
	}

	// 计算 hash
	hash := pbkdf2.Key([]byte(password), salt, iterations, keyLength, sha256.New)

	// salt 使用 base64 编码（移除填充）
	saltEncoded := strings.TrimRight(base64.StdEncoding.EncodeToString(salt), "=")
	// hash 使用十六进制编码
	hashEncoded := hex.EncodeToString(hash)

	// 格式化返回：pbkdf2:sha256:迭代次数$salt$hash
	return fmt.Sprintf(HashFormat, iterations, saltEncoded, hashEncoded), nil
}

// VerifyPassword 快速 verify 方法，传入明文和 hash 进行验证
// password: 密码明文
// hashedPassword: 已 hash 的密码（格式：pbkdf2:sha256:迭代次数$salt$hash）
// 验证方法：从 hash 中提取参数，用相同参数再次 hash 后直接比较
func VerifyPassword(password, hashedPassword string) (bool, error) {
	// 解析：pbkdf2:sha256:迭代次数$salt$hash
	parts := strings.Split(hashedPassword, "$")
	if len(parts) != 3 {
		return false, fmt.Errorf("无效的 hash 格式")
	}

	// 提取迭代次数
	prefix := strings.Split(parts[0], ":")
	if len(prefix) != 3 {
		return false, fmt.Errorf("无效的 hash 格式")
	}
	var iterations int
	fmt.Sscanf(prefix[2], "%d", &iterations)

	// 解码 salt（base64）
	saltStr := parts[1]
	if len(saltStr)%4 != 0 {
		saltStr += strings.Repeat("=", 4-len(saltStr)%4)
	}
	salt, err := base64.StdEncoding.DecodeString(saltStr)
	if err != nil {
		return false, err
	}

	// 使用相同参数再次 hash
	storedHashHex := parts[2]
	newHash := pbkdf2.Key([]byte(password), salt, iterations, len(storedHashHex)/2, sha256.New)

	// 直接比较
	return hex.EncodeToString(newHash) == storedHashHex, nil
}

// 生成盐
func GenerateSalt(length int) ([]byte, error) {
	salt := make([]byte, length)
	_, err := rand.Read(salt)
	if err != nil {
		return nil, err
	}
	return salt, nil
}

// DecryptText 解密文本
func DecryptText(text string) (string, error) {
	str, err := gbase64.Decode([]byte(text))
	if err != nil {
		return "", err
	}

	str, err = AesECBDecrypt(str, consts.RequestEncryptKey)
	if err != nil {
		return "", err
	}
	return string(str), nil
}
