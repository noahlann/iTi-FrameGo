package model

// 后台配置.

// BasicConfig 基础配置
type BasicConfig struct {
	CloseText  string `json:"basicCloseText" d:"系统维护中"`              // 网站关闭信息
	Copyright  string `json:"basicCopyright" d:"© 2024 iTi-FrameGo"` // 网站版权信息
	IcpCode    string `json:"basicIcpCode" d:""`                     // 网站ICP备案号
	Logo       string `json:"basicLogo" d:""`                        // 网站Logo
	Name       string `json:"basicName" d:"iTi-FrameGo"`             // 网站名称
	Domain     string `json:"basicDomain" d:""`                      // 网站域名
	WsAddr     string `json:"basicWsAddr" d:""`                      // 网站WebSocket地址
	SystemOpen bool   `json:"basicSystemOpen" d:"true"`              // 网站开启访问
}

// EmailTemplate 邮件模板
type EmailTemplate struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// EmailConfig 邮箱配置
type EmailConfig struct {
	User         string           `json:"smtpUser" d:""`
	Password     string           `json:"smtpPass" d:""`
	Addr         string           `json:"smtpAddr" d:""`
	Host         string           `json:"smtpHost" d:"smtp.qq.com"`
	Port         int64            `json:"smtpPort" d:"587"`
	SendName     string           `json:"smtpSendName" d:"iTi-FrameGo"`
	AdminMailbox string           `json:"smtpAdminMailbox" d:""`
	MinInterval  int              `json:"smtpMinInterval" d:"60"`
	MaxIpLimit   int              `json:"smtpMaxIpLimit" d:"10"`
	CodeExpire   int              `json:"smtpCodeExpire" d:"300"`
	Template     []*EmailTemplate `json:"smtpTemplate" d:""`
}

// StorageConfig 存储配置
type StorageConfig struct {
	// 通用配置
	Drive             string `json:"storageDrive" d:"local"`
	FileSize          int64  `json:"storageFileSize" d:"10485760"` // 10MB
	FileType          string `json:"storageFileType" d:"*"`
	ImageSize         int64  `json:"storageImageSize" d:"5242880"` // 5MB
	ImageType         string `json:"storageImageType" d:"jpg,jpeg,png,gif,webp"`
	MultipartStrategy string `json:"storageMultipartStrategy" d:"auto"` // 全局分片策略: auto/native/local_spool

	// 本地存储配置
	LocalPath         string `json:"storageLocalPath" d:"storage/uploads"`               // 本地存储路径
	LocalFileBaseURL  string `json:"storageLocalFileBaseURL" d:""`                       // 本地文件访问基础URL（如：http://localhost:8080/files 或 /files）
	LocalThumbBaseURL string `json:"storageLocalThumbBaseURL" d:"/api/system/thumbnail"` // 本地缩略图访问基础URL（格式：/api/system/thumbnail/{objectKey}?w={width}&h={height}）

	// UCloud对象存储配置
	UCloudBucketHost string `json:"storageUCloudBucketHost"`
	UCloudBucketName string `json:"storageUCloudBucketName"`
	UCloudEndpoint   string `json:"storageUCloudEndpoint"`
	UCloudFileHost   string `json:"storageUCloudFileHost"`
	UCloudPath       string `json:"storageUCloudPath"`
	UCloudPrivateKey string `json:"storageUCloudPrivateKey"`
	UCloudPublicKey  string `json:"storageUCloudPublicKey"`
	UCloudMultipart  string `json:"storageUCloudMultipartStrategy"` // 分片策略覆盖: native/local_spool，空则走全局

	// 腾讯云COS配置
	CosSecretId  string `json:"storageCosSecretId"`
	CosSecretKey string `json:"storageCosSecretKey"`
	CosBucketURL string `json:"storageCosBucketURL"`
	CosPath      string `json:"storageCosPath"`
	CosMultipart string `json:"storageCosMultipartStrategy"` // 分片策略覆盖: native/local_spool，空则走全局

	// 阿里云OSS配置
	OssSecretId  string `json:"storageOssSecretId"`
	OssSecretKey string `json:"storageOssSecretKey"`
	OssEndpoint  string `json:"storageOssEndpoint"`
	OssBucketURL string `json:"storageOssBucketURL"`
	OssPath      string `json:"storageOssPath"`
	OssBucket    string `json:"storageOssBucket"`
	OssMultipart string `json:"storageOssMultipartStrategy"` // 分片策略覆盖: native/local_spool，空则走全局

	// 七牛云对象存储配置
	QiNiuAccessKey string `json:"storageQiNiuAccessKey"`
	QiNiuSecretKey string `json:"storageQiNiuSecretKey"`
	QiNiuDomain    string `json:"storageQiNiuDomain"`
	QiNiuPath      string `json:"storageQiNiuPath"`
	QiNiuBucket    string `json:"storageQiNiuBucket"`
	QiNiuMultipart string `json:"storageQiNiuMultipartStrategy"` // 分片策略覆盖: native/local_spool，空则走全局

	// MinIO配置
	MinioAccessKey string `json:"storageMinioAccessKey"`
	MinioSecretKey string `json:"storageMinioSecretKey"`
	MinioEndpoint  string `json:"storageMinioEndpoint"`
	MinioUseSSL    int    `json:"storageMinioUseSSL"`
	MinioPath      string `json:"storageMinioPath"`
	MinioBucket    string `json:"storageMinioBucket"`
	MinioDomain    string `json:"storageMinioDomain"`
	MinioMultipart string `json:"storageMinioMultipartStrategy"` // 分片策略覆盖: native/local_spool，空则走全局
}

// NosConfig NOS配置
type NosConfig struct {
	GuestOwnerId       string `json:"nosGuestOwnerId" d:"guest"`             // 游客owner_id
	UploadConflictPolicy string `json:"nosUploadConflictPolicy" d:"overwrite"` // 冲突策略 overwrite/reject/rename
	UploadSameContentPolicy string `json:"nosUploadSameContentPolicy" d:"noop"` // 同内容策略 noop/revision
	NormalizeVirtualPath bool   `json:"nosNormalizeVirtualPath" d:"true"`       // 是否标准化虚拟路径
}

// GeoConfig 地理配置
type GeoConfig struct {
	GeoAmapWebKey string `json:"geoAmapWebKey"`
}

// SmsTemplate 短信模板
type SmsTemplate struct {
	Key   string `json:"key"`   // key，对应event
	Value string `json:"value"` // 值
}

// SmsConfig 短信配置
type SmsConfig struct {
	// 基础
	SmsDrive              string `json:"smsDrive" d:"aliyun"`         // 短信驱动
	SmsMinInterval        int    `json:"smsMinInterval" d:"60"`       // 短信最低间隔时长（s） 0不限制
	SmsMaxIpLimit         int    `json:"smsMaxIpLimit" d:"10"`        // 单IP最大单日发送次数 0不限制
	SmsCodeExpire         int    `json:"smsCodeExpire" d:"300"`       // 短信验证码默认过期时间(s)
	SmsCodeLength         int    `json:"smsCodeLength" d:"6"`         // 短信验证码长度
	SmsCodeMaxVerifyTimes int    `json:"smsCodeMaxVerifyTimes" d:"5"` // 短信验证码最大验证次数
	// 阿里云
	AliYunAccessKeyID     string         `json:"smsAliYunAccessKeyID"`
	AliYunAccessKeySecret string         `json:"smsAliYunAccessKeySecret"`
	AliYunSign            string         `json:"smsAliYunSign"`
	AliYunTemplate        []*SmsTemplate `json:"smsAliYunTemplate"` // 模板列表
	// 腾讯云
	TencentSecretId  string         `json:"smsTencentSecretId"`
	TencentSecretKey string         `json:"smsTencentSecretKey"`
	TencentEndpoint  string         `json:"smsTencentEndpoint"`
	TencentRegion    string         `json:"smsTencentRegion"`
	TencentAppId     string         `json:"smsTencentAppId"`
	TencentSign      string         `json:"smsTencentSign"`
	TencentTemplate  []*SmsTemplate `json:"smsTencentTemplate"` // 模板列表
}

// WechatOfficialAccountConfig 微信公众号配置
type WechatOfficialAccountConfig struct {
	OfficialAppID          string `json:"officialAccountAppId"`          // appid
	OfficialAppSecret      string `json:"officialAccountAppSecret"`      // app secret
	OfficialToken          string `json:"officialAccountToken"`          // token
	OfficialEncodingAESKey string `json:"officialAccountEncodingAESKey"` // EncodingAESKey
}

// WechatOpenPlatformConfig 微信开放平台配置
type WechatOpenPlatformConfig struct {
	OpenAppID          string `json:"openPlatformAppId"`          // appid
	OpenAppSecret      string `json:"openPlatformAppSecret"`      // app secret
	OpenToken          string `json:"openPlatformToken"`          // token
	OpenEncodingAESKey string `json:"openPlatformEncodingAESKey"` // EncodingAESKey
}

// WechatConfig 微信配置
type WechatConfig struct {
	*WechatOfficialAccountConfig
	*WechatOpenPlatformConfig
}

// AuthConfig 鉴权配置 登录、注册配置
type AuthConfig struct {
	RegisterEnabled    bool     `json:"registerEnabled" d:"true"`    // 是否启用注册功能
	RegisterCaptcha    bool     `json:"registerCaptcha" d:"false"`   // 是否启用注册验证码
	RegisterAutoLogin  bool     `json:"registerAutoLogin" d:"false"` // 是否注册后自动登录
	LoginCaptcha       bool     `json:"loginCaptcha" d:"true"`       // 是否启用登录验证码
	LoginAutoRegister  bool     `json:"loginAutoRegister" d:"false"` // 登录无用户时自动注册
	CaptchaType        int      `json:"captchaType" d:"1"`           // 图形验证码类型
	DefaultUserRoleIds []string `json:"defaultUserRoleIds" d:""`     // 默认注册用户角色ID列表，与Code对应，优先取ID
	DefaultUserRoles   []string `json:"defaultUserRoles" d:"user"`   // 默认注册用户角色Code列表
	DefaultUserDepts   []string `json:"defaultUserDepts" d:""`       // 默认注册用户部门ID列表
	DefaultUserPosts   []string `json:"defaultUserPosts" d:""`       // 默认注册用户岗位ID列表
	DefaultPassword    string   `json:"defaultPassword" d:"123456"`  // 默认注册用户密码（验证码注册的情况）
}

// RoleConfig 角色配置
type RoleConfig struct {
	MaxInheritLevel int    `json:"maxInheritLevel" d:"10"`    // 角色继承最大层级（1-20）
	DeleteStrategy  string `json:"deleteStrategy" d:"forbid"` // 删除策略：forbid-禁止删除有子角色的角色 | cascade-级联删除 | promote-提升子角色
	InheritEnabled  bool   `json:"inheritEnabled" d:"true"`   // 是否启用角色继承功能
}
