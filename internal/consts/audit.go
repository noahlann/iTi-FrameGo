package consts

// 审计模块
const (
	AuditModuleAuth       = "AUTH"       // 认证授权（等保要求）
	AuditModuleUser       = "USER"       // 用户管理（等保要求）
	AuditModuleRole       = "ROLE"       // 角色管理
	AuditModulePermission = "PERMISSION" // 权限管理（等保要求）
	AuditModuleData       = "DATA"       // 数据操作
	AuditModuleSystem     = "SYSTEM"     // 系统配置
	AuditModuleFile       = "FILE"       // 文件操作
)

// 审计操作
const (
	AuditActionCreate = "CREATE" // 创建
	AuditActionUpdate = "UPDATE" // 更新
	AuditActionDelete = "DELETE" // 删除
	AuditActionGrant  = "GRANT"  // 授权
	AuditActionRevoke = "REVOKE" // 撤销
	AuditActionExport = "EXPORT" // 导出
	AuditActionImport = "IMPORT" // 导入
	AuditActionLogin  = "LOGIN"  // 登录（等保要求）
	AuditActionLogout = "LOGOUT" // 登出（等保要求）
	AuditActionView   = "VIEW"   // 查看（敏感数据）
)

// 审计级别（基于信息敏感度和影响范围）
type AuditLevel = int

const (
	AuditLevelInfo     AuditLevel = 1 // 信息级：一般性操作，影响范围小
	AuditLevelWarning  AuditLevel = 2 // 警告级：敏感操作，需要关注
	AuditLevelCritical AuditLevel = 3 // 严重级：高风险操作，必须审计
	AuditLevelSecurity AuditLevel = 4 // 安全级：安全相关，等保要求
)

// 风险等级
const (
	RiskLevelLow      = "LOW"      // 低风险
	RiskLevelMedium   = "MEDIUM"   // 中风险
	RiskLevelHigh     = "HIGH"     // 高风险
	RiskLevelCritical = "CRITICAL" // 严重风险
)

// 操作人类型
const (
	OperatorTypeUser   = "USER"   // 用户操作
	OperatorTypeSystem = "SYSTEM" // 系统操作
	OperatorTypeAPI    = "API"    // API调用
)

// 审计日志状态
type AuditStatus = int

const (
	AuditStatusSuccess AuditStatus = 1 // 成功
	AuditStatusFail    AuditStatus = 2 // 失败
)

// AuditRequiredOperations 需要审计的操作映射（等保要求）
var AuditRequiredOperations = map[string]AuditLevel{
	// 安全级（等保要求必审）
	"AUTH.LOGIN":           AuditLevelSecurity, // 用户登录
	"AUTH.LOGOUT":          AuditLevelSecurity, // 用户登出
	"USER.CREATE":          AuditLevelSecurity, // 创建用户
	"USER.DELETE":          AuditLevelSecurity, // 删除用户
	"USER.UPDATE_PASSWORD": AuditLevelSecurity, // 修改密码
	"ROLE.CREATE":          AuditLevelSecurity, // 创建角色
	"ROLE.DELETE":          AuditLevelSecurity, // 删除角色
	"PERMISSION.GRANT":     AuditLevelSecurity, // 授予权限
	"PERMISSION.REVOKE":    AuditLevelSecurity, // 撤销权限

	// 严重级（高风险操作）
	"USER.UPDATE":          AuditLevelCritical, // 修改用户信息
	"ROLE.UPDATE":          AuditLevelCritical, // 修改角色
	"DATA.DELETE":          AuditLevelCritical, // 删除数据
	"DATA.EXPORT":          AuditLevelCritical, // 导出数据
	"SYSTEM.UPDATE_CONFIG": AuditLevelCritical, // 修改系统配置

	// 警告级（敏感操作）
	"DATA.UPDATE":     AuditLevelWarning, // 修改数据
	"DATA.IMPORT":     AuditLevelWarning, // 导入数据
	"FILE.UPLOAD":     AuditLevelWarning, // 上传文件
	"USER.VIEW":       AuditLevelWarning, // 查看他人敏感信息
	"SYSTEM.VIEW":     AuditLevelWarning, // 查看敏感配置

	// 信息级（一般操作）
	"USER.UPDATE_PROFILE": AuditLevelInfo, // 修改个人资料
	"SYSTEM.VIEW_CONFIG":  AuditLevelInfo, // 查看配置
}

