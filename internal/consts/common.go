package consts

// 性别
type Gender string

const (
	GenderSecure Gender = "secure" // 保密
	GenderMale   Gender = "male"   // 男
	GenderFemale Gender = "female" // 女
)

// 通用状态类型（使用 int 类型）
type Status = int

const (
	StatusDisabled Status = 0 // 禁用
	StatusEnabled  Status = 1 // 启用
)

var StatusSlice = []Status{StatusDisabled, StatusEnabled}

// 状态映射（用于数据迁移和兼容）
var StatusStringToInt = map[string]int{
	"disabled": StatusDisabled,
	"enabled":  StatusEnabled,
}

var StatusIntToString = map[int]string{
	StatusDisabled: "disabled",
	StatusEnabled:  "enabled",
}

// 验证码状态
type CodeStatus = int

const (
	CodeStatusNotUsed CodeStatus = 0 // 未使用
	CodeStatusUsed    CodeStatus = 1 // 已使用
)

const (
	Unknown               = "Unknown"
	DemoTips              = "演示系统已隐藏" // 演示系统敏感数据打码
	NilJsonToString       = "{}"      // 空json初始化值
	SuperRoleKey          = "super"   // 超管角色唯一标识符，通过角色验证超管
	MaxServeLogContentLen = 2048      // 最大保留服务日志内容大小
)
