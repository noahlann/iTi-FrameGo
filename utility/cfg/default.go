package cfg

import (
	"context"
	"reflect"
	"strings"

	"iTi-FrameGo/utility/types"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

// DefaultConfigItem 结构体默认配置项
// 用于配置分组自动初始化时生成数据库记录
type DefaultConfigItem struct {
	Key          string
	DefaultValue string
	Type         string
}

// FillStructDefaults 填充结构体的默认值（基于 tag）
// 支持 tag: `d:"value"` 或 `default:"value"`
// 只填充零值字段，不覆盖已有值
func FillStructDefaults(ctx context.Context, ptr any) error {
	if ptr == nil {
		return gerror.New("ptr cannot be nil")
	}

	structValue, err := indirectStructValue(ptr)
	if err != nil {
		return err
	}

	return fillStructDefaults(ctx, structValue, "")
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

		if !field.CanSet() {
			continue
		}

		currentPath := fieldType.Name
		if fieldPath != "" {
			currentPath = fieldPath + "." + fieldType.Name
		}

		if field.Kind() == reflect.Struct {
			if err := fillStructDefaults(ctx, field, currentPath); err != nil {
				return err
			}
			continue
		}

		if field.Kind() == reflect.Ptr && field.Type().Elem().Kind() == reflect.Struct {
			if field.IsNil() {
				field.Set(reflect.New(field.Type().Elem()))
			}
			if err := fillStructDefaults(ctx, field.Elem(), currentPath); err != nil {
				return err
			}
			continue
		}

		defaultValue := fieldType.Tag.Get("d")
		if defaultValue == "" {
			defaultValue = fieldType.Tag.Get("default")
		}
		if defaultValue == "" {
			continue
		}

		if !isZeroValue(field) {
			continue
		}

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

func indirectStructValue(ptr any) (reflect.Value, error) {
	rv := reflect.ValueOf(ptr)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return reflect.Value{}, gerror.New("ptr must be a non-nil pointer")
	}

	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			if !rv.CanSet() {
				return reflect.Value{}, gerror.New("ptr must point to a settable struct")
			}
			rv.Set(reflect.New(rv.Type().Elem()))
		}
		rv = rv.Elem()
	}

	if rv.Kind() != reflect.Struct {
		return reflect.Value{}, gerror.New("ptr must point to a struct")
	}
	return rv, nil
}

func indirectStructType(ptr any) (reflect.Type, error) {
	rt := reflect.TypeOf(ptr)
	if rt == nil {
		return nil, gerror.New("ptr cannot be nil")
	}
	for rt.Kind() == reflect.Ptr {
		rt = rt.Elem()
	}
	if rt.Kind() != reflect.Struct {
		return nil, gerror.New("ptr must point to a struct")
	}
	return rt, nil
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
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
		value = strings.Trim(value, "[]")
	}

	if value == "" {
		return nil
	}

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
	if err := gconv.Scan(dbConfig, target); err != nil {
		return gerror.Wrap(err, "配置转换失败")
	}

	if err := FillStructDefaults(ctx, target); err != nil {
		return gerror.Wrap(err, "填充默认值失败")
	}

	return nil
}

// ExtractDefaultConfigItemsFromStruct 从 struct tag 提取默认配置项
func ExtractDefaultConfigItemsFromStruct(ctx context.Context, ptr any) ([]DefaultConfigItem, error) {
	if ptr == nil {
		return nil, gerror.New("ptr cannot be nil")
	}

	rt, err := indirectStructType(ptr)
	if err != nil {
		return nil, err
	}

	items := make([]DefaultConfigItem, 0)
	for i := 0; i < rt.NumField(); i++ {
		fieldType := rt.Field(i)

		if !fieldType.IsExported() {
			continue
		}

		jsonTag := fieldType.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}
		key := strings.Split(jsonTag, ",")[0]

		defaultValue, hasDefault := fieldType.Tag.Lookup("d")
		if !hasDefault {
			defaultValue, hasDefault = fieldType.Tag.Lookup("default")
		}
		if !hasDefault {
			continue
		}

		items = append(items, DefaultConfigItem{
			Key:          key,
			DefaultValue: defaultValue,
			Type:         types.Detect(reflect.Zero(fieldType.Type).Interface()),
		})
	}

	return items, nil
}

// ExtractDefaultsFromStruct 从 struct tag 提取默认值到 Map（用于插入数据库）
// 返回 map[key]defaultValue
func ExtractDefaultsFromStruct(ctx context.Context, ptr any) (map[string]string, error) {
	items, err := ExtractDefaultConfigItemsFromStruct(ctx, ptr)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string, len(items))
	for _, item := range items {
		result[item.Key] = item.DefaultValue
	}

	return result, nil
}
