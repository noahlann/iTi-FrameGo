package diff

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/r3labs/diff/v3"
)

// Compare 比较两个对象的差异
// 返回差异列表（JSON格式）
func Compare(oldValue, newValue any) (*gjson.Json, error) {
	if oldValue == nil && newValue == nil {
		return gjson.New([]byte("[]")), nil
	}

	changelog, err := diff.Diff(oldValue, newValue)
	if err != nil {
		return nil, err
	}

	// 转换为JSON
	data, err := json.Marshal(changelog)
	if err != nil {
		return nil, err
	}

	return gjson.New(data), nil
}

// Format 格式化差异为可读文本
func Format(diffJson *gjson.Json) string {
	if diffJson.IsNil() || diffJson.Var().IsEmpty() {
		return ""
	}

	var changes []diff.Change
	if err := diffJson.Scan(&changes); err != nil {
		return ""
	}

	if len(changes) == 0 {
		return ""
	}

	var result strings.Builder
	for i, change := range changes {
		if i > 0 {
			result.WriteString("\n")
		}

		switch change.Type {
		case diff.CREATE:
			fmt.Fprintf(&result, "[新增] %s = %v",
				formatPath(change.Path), formatValue(change.To))
		case diff.UPDATE:
			fmt.Fprintf(&result, "[修改] %s: %v → %v",
				formatPath(change.Path), formatValue(change.From), formatValue(change.To))
		case diff.DELETE:
			fmt.Fprintf(&result, "[删除] %s = %v",
				formatPath(change.Path), formatValue(change.From))
		}
	}

	return result.String()
}

// formatPath 格式化路径
func formatPath(path []string) string {
	if len(path) == 0 {
		return ""
	}
	return strings.Join(path, ".")
}

// formatValue 格式化值
func formatValue(value any) string {
	if value == nil {
		return "null"
	}

	switch v := value.(type) {
	case string:
		if len(v) > 100 {
			return fmt.Sprintf(`"%s..."`, v[:100])
		}
		return fmt.Sprintf(`"%s"`, v)
	case []any:
		return fmt.Sprintf("[%d items]", len(v))
	case map[string]any:
		return fmt.Sprintf("{%d fields}", len(v))
	default:
		return fmt.Sprintf("%v", v)
	}
}

// CompareAndFormat 比较并格式化（便捷方法）
func CompareAndFormat(oldValue, newValue any) (diffJson *gjson.Json, formatted string, err error) {
	diffJson, err = Compare(oldValue, newValue)
	if err != nil {
		return nil, "", err
	}

	formatted = Format(diffJson)
	return diffJson, formatted, nil
}
