package types

import (
	"encoding/json"
	"iTi-FrameGo/internal/consts"

	"github.com/gogf/gf/v2/util/gconv"
)

// Convert 根据类型字符串转换值
// 支持所有 consts.Type* 定义的类型
func Convert(val any, typeName string) any {
	switch typeName {
	case consts.TypeString:
		return gconv.String(val)
	case consts.TypeInt:
		return gconv.Int(val)
	case consts.TypeInt8:
		return gconv.Int8(val)
	case consts.TypeInt16:
		return gconv.Int16(val)
	case consts.TypeInt32:
		return gconv.Int32(val)
	case consts.TypeInt64:
		return gconv.Int64(val)
	case consts.TypeUint:
		return gconv.Uint(val)
	case consts.TypeUint8:
		return gconv.Uint8(val)
	case consts.TypeUint16:
		return gconv.Uint16(val)
	case consts.TypeUint32:
		return gconv.Uint32(val)
	case consts.TypeUint64:
		return gconv.Uint64(val)
	case consts.TypeFloat32:
		return gconv.Float32(val)
	case consts.TypeFloat64:
		return gconv.Float64(val)
	case consts.TypeBool:
		return gconv.Bool(val)
	case consts.TypeDate:
		return gconv.Time(val, "Y-m-d")
	case consts.TypeDateTime:
		return gconv.Time(val, "Y-m-d H:i:s")
	case consts.TypeSliceInt:
		return gconv.SliceInt(val)
	case consts.TypeSliceInt64:
		return gconv.SliceInt64(val)
	case consts.TypeSliceString:
		return gconv.SliceStr(val)
	case consts.TypeJSONArray:
		switch typed := val.(type) {
		case nil:
			return make([]any, 0)
		case string:
			if typed == "" {
				return make([]any, 0)
			}
			var result []any
			if err := json.Unmarshal([]byte(typed), &result); err != nil {
				return make([]any, 0)
			}
			return result
		case []any:
			return typed
		default:
			var result []any
			data, err := json.Marshal(typed)
			if err != nil {
				return make([]any, 0)
			}
			if err = json.Unmarshal(data, &result); err != nil {
				return make([]any, 0)
			}
			return result
		}
	default:
		return gconv.String(val)
	}
}

// Detect 自动检测值的类型（基于 Go 类型）
// 返回 consts.Type* 常量
func Detect(value any) string {
	switch value.(type) {
	case int:
		return consts.TypeInt
	case int8:
		return consts.TypeInt8
	case int16:
		return consts.TypeInt16
	case int32:
		return consts.TypeInt32
	case int64:
		return consts.TypeInt64
	case uint:
		return consts.TypeUint
	case uint8:
		return consts.TypeUint8
	case uint16:
		return consts.TypeUint16
	case uint32:
		return consts.TypeUint32
	case uint64:
		return consts.TypeUint64
	case float32:
		return consts.TypeFloat32
	case float64:
		return consts.TypeFloat64
	case bool:
		return consts.TypeBool
	case []string:
		return consts.TypeSliceString
	case []int:
		return consts.TypeSliceInt
	case []int64:
		return consts.TypeSliceInt64
	case []any, []map[string]any:
		return consts.TypeJSONArray
	default:
		return consts.TypeString
	}
}
