package hash

import (
	"io"

	"github.com/gogf/gf/v2/crypto/gmd5"
)

// CalcMd5 计算 io.Reader 的 MD5
func CalcMd5(reader io.Reader) (string, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}
	return gmd5.MustEncryptBytes(data), nil
}

// CalcBytesMd5 计算字节数组的 MD5
func CalcBytesMd5(data []byte) string {
	return gmd5.MustEncryptBytes(data)
}

// CalcStringMd5 计算字符串的 MD5
func CalcStringMd5(str string) string {
	return gmd5.MustEncryptString(str)
}
