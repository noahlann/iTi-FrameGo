package account

import (
	"strings"

	"github.com/gogf/gf/v2/util/guid"
)

const GeneratedUsernamePrefix = "u_"

func NormalizeUsername(value string) string {
	return strings.TrimSpace(value)
}

func NewGeneratedUsername() string {
	value := strings.ToLower(guid.S())
	if len(value) > 10 {
		value = value[:10]
	}
	return GeneratedUsernamePrefix + value
}

func IsGeneratedUsername(value string) bool {
	value = NormalizeUsername(value)
	if !strings.HasPrefix(value, GeneratedUsernamePrefix) {
		return false
	}
	suffix := strings.TrimPrefix(value, GeneratedUsernamePrefix)
	if len(suffix) != 10 {
		return false
	}
	for _, r := range suffix {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}
