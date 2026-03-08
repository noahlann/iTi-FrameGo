package sensitive

import (
	"strings"
)

// MaskPhone 手机号脱敏（保留前3后4位）
func MaskPhone(phone string) string {
	if len(phone) != 11 {
		return phone
	}
	return phone[:3] + "****" + phone[7:]
}

// MaskEmail 邮箱脱敏（保留前2位和@后内容）
func MaskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 || len(parts[0]) < 2 {
		return email
	}
	return parts[0][:2] + "****@" + parts[1]
}

// MaskIDCard 身份证脱敏（保留前6后4位）
func MaskIDCard(idCard string) string {
	if len(idCard) < 10 {
		return idCard
	}
	return idCard[:6] + "********" + idCard[len(idCard)-4:]
}

// MaskPassword 密码脱敏（全部替换为****）
func MaskPassword(password string) string {
	if password == "" {
		return ""
	}
	return "****"
}

// MaskBankCard 银行卡脱敏（保留后4位）
func MaskBankCard(bankCard string) string {
	if len(bankCard) < 4 {
		return bankCard
	}
	return strings.Repeat("*", len(bankCard)-4) + bankCard[len(bankCard)-4:]
}

// MaskData 自动脱敏数据中的敏感字段
func MaskData(data map[string]any) map[string]any {
	if data == nil {
		return nil
	}

	result := make(map[string]any)
	for k, v := range data {
		key := strings.ToLower(k)

		// 根据字段名判断是否需要脱敏
		switch {
		case strings.Contains(key, "password") || strings.Contains(key, "pwd"):
			result[k] = MaskPassword(toString(v))
		case strings.Contains(key, "phone") || strings.Contains(key, "mobile"):
			result[k] = MaskPhone(toString(v))
		case strings.Contains(key, "email"):
			result[k] = MaskEmail(toString(v))
		case strings.Contains(key, "idcard") || strings.Contains(key, "id_card"):
			result[k] = MaskIDCard(toString(v))
		case strings.Contains(key, "bankcard") || strings.Contains(key, "bank_card"):
			result[k] = MaskBankCard(toString(v))
		default:
			result[k] = v
		}
	}

	return result
}

// MaskDataWithFields 根据字段列表脱敏
func MaskDataWithFields(data map[string]any, fields []string) map[string]any {
	if data == nil {
		return nil
	}

	if len(fields) == 0 {
		return data
	}

	result := make(map[string]any)
	for k, v := range data {
		key := strings.ToLower(k)
		masked := false

		// 检查是否在敏感字段列表中
		for _, field := range fields {
			if strings.Contains(key, strings.ToLower(field)) {
				// 根据字段类型进行脱敏
				switch {
				case strings.Contains(field, "password") || strings.Contains(field, "pwd"):
					result[k] = MaskPassword(toString(v))
				case strings.Contains(field, "phone") || strings.Contains(field, "mobile"):
					result[k] = MaskPhone(toString(v))
				case strings.Contains(field, "email"):
					result[k] = MaskEmail(toString(v))
				case strings.Contains(field, "id_card") || strings.Contains(field, "idcard"):
					result[k] = MaskIDCard(toString(v))
				case strings.Contains(field, "bank_card") || strings.Contains(field, "bankcard"):
					result[k] = MaskBankCard(toString(v))
				default:
					result[k] = "****"
				}
				masked = true
				break
			}
		}

		if !masked {
			result[k] = v
		}
	}

	return result
}

func toString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

