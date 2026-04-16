package consts

// RequestEncryptKey
// 请求加密密钥用于敏感数据加密，16位字符，前后端需保持一致
// 安全起见，生产环境运行时请注意修改
var RequestEncryptKey = []byte("noahlannoahlan..")

// 配置分组常量
const (
	ConfigGroupWechat  = "wechat"  // 微信配置
	ConfigGroupNos     = "nos"     // NOS配置
	ConfigGroupStorage = "storage" // 上传配置
	ConfigGroupSms     = "sms"     // 短信配置
	ConfigGroupAuth    = "auth"    // 登录配置
	ConfigGroupBasic   = "basic"   // 基础配置
	ConfigGroupGeo     = "geo"     // 地理配置
	ConfigGroupSmtp    = "smtp"    // 邮件配置
	ConfigGroupRole    = "role"    // 角色配置
	ConfigGroupRisk    = "risk"    // 风险验证配置
	ConfigGroupSocial  = "social"  // 社交登录配置
)

// ConfigGroups 所有配置分组（用于遍历）
var ConfigGroups = []string{
	ConfigGroupWechat,
	ConfigGroupNos,
	ConfigGroupStorage,
	ConfigGroupSms,
	ConfigGroupAuth,
	ConfigGroupBasic,
	ConfigGroupGeo,
	ConfigGroupSmtp,
	ConfigGroupRole,
	ConfigGroupRisk,
	ConfigGroupSocial,
}

// ConfigGroupNames 配置分组名称映射
var ConfigGroupNames = map[string]string{
	ConfigGroupWechat:  "微信配置",
	ConfigGroupNos:     "NOS配置",
	ConfigGroupStorage: "上传配置",
	ConfigGroupSms:     "短信配置",
	ConfigGroupAuth:    "登录配置",
	ConfigGroupBasic:   "基础配置",
	ConfigGroupGeo:     "地理配置",
	ConfigGroupSmtp:    "邮件配置",
	ConfigGroupRole:    "角色配置",
	ConfigGroupRisk:    "风险验证配置",
	ConfigGroupSocial:  "社交登录配置",
}

// ConfigMaskDemoField 演示环境下需要隐藏的配置
var ConfigMaskDemoField = map[string]struct{}{
	// 邮箱
	"smtp.user": {}, "smtp.password": {},

	// 云存储
	"storage.ucloudPublicKey": {}, "storage.ucloudPrivateKey": {}, "storage.cosSecretId": {}, "storage.cosSecretKey": {},
	"storage.ossSecretId": {}, "storage.ossSecretKey": {}, "storage.qiNiuAccessKey": {}, "storage.qiNiuSecretKey": {},
	"storage.minioAccessKey": {}, "storage.minioSecretKey": {},

	// 地图
	"geo.amapWebKey": {},

	// 短信
	"sms.aliyunAccessKeyId": {}, "sms.aliyunAccessKeySecret": {}, "sms.tencentSecretId": {}, "sms.tencentSecretKey": {},

	// 支付
	"payWxPayMchId": {}, "payWxPaySerialNo": {}, "payWxPayAPIv3Key": {}, "payWxPayPrivateKey": {}, "payQQPayMchId": {}, "payQQPayApiKey": {},

	// 微信
	"wechat.officialAccount.appSecret": {}, "wechat.officialAccount.token": {}, "wechat.officialAccount.encodingAESKey": {},
	"wechat.openPlatform.appSecret": {}, "wechat.openPlatform.token": {}, "wechat.openPlatform.encodingAESKey": {},

	// 风险验证 / 社交
	"risk.geetest.captchaId": {}, "risk.geetest.captchaKey": {},
	"social.providers": {},
}
