package cfg

import (
	"context"
	"reflect"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

// FillStructDefaults 填充结构体的默认值（基于 tag）
// 支持 tag: `d:"value"` 或 `default:"value"`
// 只填充零值字段，不覆盖已有值
func FillStructDefaults(ctx context.Context, ptr any) error {
	if ptr == nil {
		return gerror.New("ptr cannot be nil")
	}

	rv := reflect.ValueOf(ptr)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return gerror.New("ptr must be a non-nil pointer")
	}

	return fillStructDefaults(ctx, rv.Elem(), "")
}

// fillStructDefaults 递归填充默认值
func fillStructDefaults(ctx context.Context, rv reflect.Value, fieldPath string) error {
	if rv.Kind() != reflect.Struct {
		return nil
	}

	rt := rv.Type()
	for i := 0; i < rv.NumField(); i++ {
		field := rv.Field(i)
		fieldType := rt.Field(i)

		// 跳过不可设置的字段
		if !field.CanSet() {
			continue
		}

		currentPath := fieldType.Name
		if fieldPath != "" {
			currentPath = fieldPath + "." + fieldType.Name
		}

		// 处理嵌套结构体
		if field.Kind() == reflect.Struct {
			if err := fillStructDefaults(ctx, field, currentPath); err != nil {
				return err
			}
			continue
		}

		// 处理指针类型的结构体
		if field.Kind() == reflect.Ptr && field.Type().Elem().Kind() == reflect.Struct {
			if !field.IsNil() {
				if err := fillStructDefaults(ctx, field.Elem(), currentPath); err != nil {
					return err
				}
			}
			continue
		}

		// 获取默认值 tag（优先 d，其次 default）
		defaultValue := fieldType.Tag.Get("d")
		if defaultValue == "" {
			defaultValue = fieldType.Tag.Get("default")
		}
		if defaultValue == "" {
			continue
		}

		// 检查字段是否为零值
		if !isZeroValue(field) {
			continue
		}

		// 设置默认值
		if err := setFieldValue(field, defaultValue); err != nil {
			g.Log().Warningf(ctx,
				"[Config] 设置字段 [%s] 默认值失败: %v",
				currentPath, err)
			continue
		}

		g.Log().Debugf(ctx,
			"[Config] 字段 [%s] 使用 tag 默认值: %v",
			currentPath, defaultValue)
	}

	return nil
}

// isZeroValue 判断是否为零值
func isZeroValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.String:
		return v.String() == ""
	case reflect.Slice, reflect.Map, reflect.Array:
		return v.Len() == 0
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	default:
		return false
	}
}

// setFieldValue 设置字段值
func setFieldValue(field reflect.Value, value string) error {
	switch field.Kind() {
	case reflect.Bool:
		field.SetBool(gconv.Bool(value))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		field.SetInt(gconv.Int64(value))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		field.SetUint(gconv.Uint64(value))
	case reflect.Float32, reflect.Float64:
		field.SetFloat(gconv.Float64(value))
	case reflect.String:
		field.SetString(value)
	case reflect.Slice:
		return setSliceValue(field, value)
	default:
		return gerror.Newf("unsupported field type: %v", field.Kind())
	}
	return nil
}

// setSliceValue 设置切片值
func setSliceValue(field reflect.Value, value string) error {
	// 去除首尾的 [] 符号
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
		value = strings.Trim(value, "[]")
	}

	if value == "" {
		return nil
	}

	// 分割字符串
	parts := strings.Split(value, ",")
	slice := reflect.MakeSlice(field.Type(), len(parts), len(parts))

	for i, part := range parts {
		part = strings.TrimSpace(strings.Trim(part, `"`))
		if err := setFieldValue(slice.Index(i), part); err != nil {
			return err
		}
	}

	field.Set(slice)
	return nil
}

// MergeWithDefaults 合并数据库配置和默认值
func MergeWithDefaults(ctx context.Context, dbConfig g.Map, target any) error {
	// 先转换数据库配置
	if err := gconv.Scan(dbConfig, target); err != nil {
		return gerror.Wrap(err, "配置转换失败")
	}

	// 再填充默认值（只填充零值字段）
	if err := FillStructDefaults(ctx, target); err != nil {
		return gerror.Wrap(err, "填充默认值失败")
	}

	return nil
}

// ExtractDefaultsFromStruct 从 struct tag 提取默认值到 Map（用于插入数据库）
// 返回 map[key]defaultValue
func ExtractDefaultsFromStruct(ctx context.Context, ptr any) (map[string]string, error) {
	if ptr == nil {
		return nil, gerror.New("ptr cannot be nil")
	}

	rv := reflect.ValueOf(ptr)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}

	if rv.Kind() != reflect.Struct {
		return nil, gerror.New("ptr must point to a struct")
	}

	result := make(map[string]string)
	rt := rv.Type()

	for i := 0; i < rv.NumField(); i++ {
		fieldType := rt.Field(i)

		// 跳过不可导出的字段
		if !fieldType.IsExported() {
			continue
		}

		// 获取 json tag 作为 key
		jsonTag := fieldType.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}
		// 处理 json tag 中的选项（如 omitempty）
		key := strings.Split(jsonTag, ",")[0]

		// 获取默认值 tag
		defaultValue := fieldType.Tag.Get("d")
		if defaultValue == "" {
			defaultValue = fieldType.Tag.Get("default")
		}

		if defaultValue != "" {
			result[key] = defaultValue
		}
	}

	return result, nil
}
