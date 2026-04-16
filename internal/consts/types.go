package consts

// 数据类型常量（用于配置、属性等需要类型支持的场景）
const (
	TypeString      = "string"
	TypeInt         = "int"
	TypeInt8        = "int8"
	TypeInt16       = "int16"
	TypeInt32       = "int32"
	TypeInt64       = "int64"
	TypeUint        = "uint"
	TypeUint8       = "uint8"
	TypeUint16      = "uint16"
	TypeUint32      = "uint32"
	TypeUint64      = "uint64"
	TypeFloat32     = "float32"
	TypeFloat64     = "float64"
	TypeBool        = "bool"
	TypeDate        = "date"
	TypeDateTime    = "datetime"
	TypeSliceString = "[]string"
	TypeSliceInt    = "[]int"
	TypeSliceInt64  = "[]int64"
	TypeJSONArray   = "json_array"
)

// Types 所有支持的类型列表
var Types = []string{
	TypeString,
	TypeInt, TypeInt8, TypeInt16, TypeInt32, TypeInt64,
	TypeUint, TypeUint8, TypeUint16, TypeUint32, TypeUint64,
	TypeFloat32, TypeFloat64,
	TypeBool,
	TypeDate, TypeDateTime,
	TypeSliceString, TypeSliceInt, TypeSliceInt64,
	TypeJSONArray,
}
