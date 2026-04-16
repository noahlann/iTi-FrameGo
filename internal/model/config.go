package model

// 后台配置.

// BasicConfig 基础配置
type BasicConfig struct {
	CloseText  string `json:"closeText" legacy:"basicCloseText" d:"系统维护中"`               // 网站关闭信息
	Copyright  string `json:"copyright" legacy:"basicCopyright" d:"© 2024 iTi-FrameGo"` // 网站版权信息
	IcpCode    string `json:"icpCode" legacy:"basicIcpCode" d:""`                      // 网站ICP备案号
	Logo       string `json:"logo" legacy:"basicLogo" d:""`                            // 网站Logo
	Name       string `json:"name" legacy:"basicName" d:"iTi-FrameGo"`                 // 网站名称
	Domain     string `json:"domain" legacy:"basicDomain" d:""`                        // 网站域名
	WsAddr     string `json:"wsAddr" legacy:"basicWsAddr" d:""`                        // 网站WebSocket地址
	SystemOpen bool   `json:"systemOpen" legacy:"basicSystemOpen" d:"true"`            // 网站开启访问
}

// EmailTemplate 邮件模板
type EmailTemplate struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// EmailConfig 邮箱配置
type EmailConfig struct {
	User         string           `json:"user" legacy:"smtpUser" d:""`
	Password     string           `json:"password" legacy:"smtpPass" d:""`
	Addr         string           `json:"addr" legacy:"smtpAddr" d:""`
	Host         string           `json:"host" legacy:"smtpHost" d:"smtp.qq.com"`
	Port         int64            `json:"port" legacy:"smtpPort" d:"587"`
	SendName     string           `json:"sendName" legacy:"smtpSendName" d:"iTi-FrameGo"`
	AdminMailbox string           `json:"adminMailbox" legacy:"smtpAdminMailbox" d:""`
	MinInterval  int              `json:"minInterval" legacy:"smtpMinInterval" d:"60"`
	MaxIpLimit   int              `json:"maxIpLimit" legacy:"smtpMaxIpLimit" d:"10"`
	CodeExpire   int              `json:"codeExpire" legacy:"smtpCodeExpire" d:"300"`
	Template     []*EmailTemplate `json:"template" legacy:"smtpTemplate" d:"[]"`
}

// StorageConfig 存储配置
type StorageConfig struct {
	// 通用配置
	Drive                   string `json:"drive" legacy:"storageDrive" d:"local"`
	FileSize                int64  `json:"fileSize" legacy:"storageFileSize" d:"10485760"` // 10MB
	FileType                string `json:"fileType" legacy:"storageFileType" d:"*"`
	ImageSize               int64  `json:"imageSize" legacy:"storageImageSize" d:"5242880"` // 5MB
	ImageType               string `json:"imageType" legacy:"storageImageType" d:"jpg,jpeg,png,gif,webp"`
	IngressChunkSize        int64  `json:"ingressChunkSize" legacy:"storageIngressChunkSize" d:"8388608"`          // 8MiB
	IngressChunkConcurrency int    `json:"ingressChunkConcurrency" legacy:"storageIngressChunkConcurrency" d:"3"`  // 中转分片并发
	IngressMaxPartCount     int    `json:"ingressMaxPartCount" legacy:"storageIngressMaxPartCount" d:"10000"`      // 中转最大分片数
	MultipartThreshold      int64  `json:"multipartThreshold" legacy:"storageMultipartThreshold" d:"104857600"`     // 兼容旧配置：全局阈值，100MiB
	MultipartPartSize       int64  `json:"multipartPartSize" legacy:"storageMultipartPartSize" d:"8388608"`        // 兼容旧配置：全局partSize，8MiB
	MultipartStrategy       string `json:"multipartStrategy" legacy:"storageMultipartStrategy" d:"auto"`            // 兼容旧配置

	// 本地存储配置
	LocalPath         string `json:"localPath" legacy:"storageLocalPath" d:"storage/uploads"`                           // 本地存储路径
	LocalFileBaseURL  string `json:"localFileBaseURL" legacy:"storageLocalFileBaseURL" d:""`                           // 本地文件访问基础URL（如：http://localhost:8080/files 或 /files）
	LocalThumbBaseURL string `json:"localThumbBaseURL" legacy:"storageLocalThumbBaseURL" d:"/api/system/thumbnail"`   // 本地缩略图访问基础URL（格式：/api/system/thumbnail/{objectKey}?w={width}&h={height}）

	// UCloud对象存储配置
	UCloudBucketHost       string `json:"ucloudBucketHost" legacy:"storageUCloudBucketHost"`
	UCloudBucketName       string `json:"ucloudBucketName" legacy:"storageUCloudBucketName"`
	UCloudEndpoint         string `json:"ucloudEndpoint" legacy:"storageUCloudEndpoint"`
	UCloudFileHost         string `json:"ucloudFileHost" legacy:"storageUCloudFileHost"`
	UCloudPath             string `json:"ucloudPath" legacy:"storageUCloudPath"`
	UCloudPrivateKey       string `json:"ucloudPrivateKey" legacy:"storageUCloudPrivateKey"`
	UCloudPublicKey        string `json:"ucloudPublicKey" legacy:"storageUCloudPublicKey"`
	UCloudUploadMode       string `json:"ucloudUploadMode" legacy:"storageUCloudUploadMode" d:"relay"`                     // relay/direct
	UCloudThreshold        int64  `json:"ucloudMultipartThreshold" legacy:"storageUCloudMultipartThreshold" d:"104857600"` // 100MiB
	UCloudPartSize         int64  `json:"ucloudMultipartPartSize" legacy:"storageUCloudMultipartPartSize" d:"8388608"`    // 8MiB
	UCloudChunkConcurrency int    `json:"ucloudChunkConcurrency" legacy:"storageUCloudChunkConcurrency" d:"3"`
	UCloudMultipart        string `json:"ucloudMultipartStrategy" legacy:"storageUCloudMultipartStrategy"` // 兼容旧配置

	// 腾讯云COS配置
	CosSecretId         string `json:"cosSecretId" legacy:"storageCosSecretId"`
	CosSecretKey        string `json:"cosSecretKey" legacy:"storageCosSecretKey"`
	CosBucketURL        string `json:"cosBucketURL" legacy:"storageCosBucketURL"`
	CosPath             string `json:"cosPath" legacy:"storageCosPath"`
	CosUploadMode       string `json:"cosUploadMode" legacy:"storageCosUploadMode" d:"direct"`                     // relay/direct
	CosThreshold        int64  `json:"cosMultipartThreshold" legacy:"storageCosMultipartThreshold" d:"104857600"` // 100MiB
	CosPartSize         int64  `json:"cosMultipartPartSize" legacy:"storageCosMultipartPartSize" d:"8388608"`     // 8MiB
	CosChunkConcurrency int    `json:"cosChunkConcurrency" legacy:"storageCosChunkConcurrency" d:"3"`
	CosMultipart        string `json:"cosMultipartStrategy" legacy:"storageCosMultipartStrategy"` // 兼容旧配置

	// 阿里云OSS配置
	OssSecretId         string `json:"ossSecretId" legacy:"storageOssSecretId"`
	OssSecretKey        string `json:"ossSecretKey" legacy:"storageOssSecretKey"`
	OssEndpoint         string `json:"ossEndpoint" legacy:"storageOssEndpoint"`
	OssBucketURL        string `json:"ossBucketURL" legacy:"storageOssBucketURL"`
	OssPath             string `json:"ossPath" legacy:"storageOssPath"`
	OssBucket           string `json:"ossBucket" legacy:"storageOssBucket"`
	OssUploadMode       string `json:"ossUploadMode" legacy:"storageOssUploadMode" d:"direct"`                     // relay/direct
	OssThreshold        int64  `json:"ossMultipartThreshold" legacy:"storageOssMultipartThreshold" d:"104857600"` // 100MiB
	OssPartSize         int64  `json:"ossMultipartPartSize" legacy:"storageOssMultipartPartSize" d:"8388608"`     // 8MiB
	OssChunkConcurrency int    `json:"ossChunkConcurrency" legacy:"storageOssChunkConcurrency" d:"3"`
	OssMultipart        string `json:"ossMultipartStrategy" legacy:"storageOssMultipartStrategy"` // 兼容旧配置

	// 七牛云对象存储配置
	QiNiuAccessKey        string `json:"qiNiuAccessKey" legacy:"storageQiNiuAccessKey"`
	QiNiuSecretKey        string `json:"qiNiuSecretKey" legacy:"storageQiNiuSecretKey"`
	QiNiuDomain           string `json:"qiNiuDomain" legacy:"storageQiNiuDomain"`
	QiNiuPath             string `json:"qiNiuPath" legacy:"storageQiNiuPath"`
	QiNiuBucket           string `json:"qiNiuBucket" legacy:"storageQiNiuBucket"`
	QiNiuUploadMode       string `json:"qiNiuUploadMode" legacy:"storageQiNiuUploadMode" d:"direct"`                     // relay/direct
	QiNiuThreshold        int64  `json:"qiNiuMultipartThreshold" legacy:"storageQiNiuMultipartThreshold" d:"104857600"` // 100MiB
	QiNiuPartSize         int64  `json:"qiNiuMultipartPartSize" legacy:"storageQiNiuMultipartPartSize" d:"8388608"`     // 8MiB
	QiNiuChunkConcurrency int    `json:"qiNiuChunkConcurrency" legacy:"storageQiNiuChunkConcurrency" d:"3"`
	QiNiuMultipart        string `json:"qiNiuMultipartStrategy" legacy:"storageQiNiuMultipartStrategy"` // 兼容旧配置

	// MinIO配置
	MinioAccessKey        string `json:"minioAccessKey" legacy:"storageMinioAccessKey"`
	MinioSecretKey        string `json:"minioSecretKey" legacy:"storageMinioSecretKey"`
	MinioEndpoint         string `json:"minioEndpoint" legacy:"storageMinioEndpoint"`
	MinioUseSSL           int    `json:"minioUseSSL" legacy:"storageMinioUseSSL"`
	MinioPath             string `json:"minioPath" legacy:"storageMinioPath"`
	MinioBucket           string `json:"minioBucket" legacy:"storageMinioBucket"`
	MinioDomain           string `json:"minioDomain" legacy:"storageMinioDomain"`
	MinioUploadMode       string `json:"minioUploadMode" legacy:"storageMinioUploadMode" d:"direct"`                     // relay/direct
	MinioThreshold        int64  `json:"minioMultipartThreshold" legacy:"storageMinioMultipartThreshold" d:"104857600"` // 100MiB
	MinioPartSize         int64  `json:"minioMultipartPartSize" legacy:"storageMinioMultipartPartSize" d:"8388608"`     // 8MiB
	MinioChunkConcurrency int    `json:"minioChunkConcurrency" legacy:"storageMinioChunkConcurrency" d:"3"`
	MinioMultipart        string `json:"minioMultipartStrategy" legacy:"storageMinioMultipartStrategy"` // 兼容旧配置
}

// NosConfig NOS配置
type NosConfig struct {
	GuestOwnerId            string `json:"guestOwnerId" legacy:"nosGuestOwnerId" d:"guest"`                         // 游客owner_id
	UploadConflictPolicy    string `json:"uploadConflictPolicy" legacy:"nosUploadConflictPolicy" d:"overwrite"`     // 冲突策略 overwrite/reject/rename
	UploadSameContentPolicy string `json:"uploadSameContentPolicy" legacy:"nosUploadSameContentPolicy" d:"noop"`    // 同内容策略 noop/revision
	NormalizeVirtualPath    bool   `json:"normalizeVirtualPath" legacy:"nosNormalizeVirtualPath" d:"true"`          // 是否标准化虚拟路径
}

// GeoConfig 地理配置
type GeoConfig struct {
	GeoAmapWebKey string `json:"amapWebKey" legacy:"geoAmapWebKey"`
}

// SmsTemplate 短信模板
type SmsTemplate struct {
	Key   string `json:"key"`   // key，对应event
	Value string `json:"value"` // 值
}

// SmsConfig 短信配置
type SmsConfig struct {
	// 基础
	SmsDrive              string `json:"drive" legacy:"smsDrive" d:"aliyun"`                         // 短信驱动
	SmsMinInterval        int    `json:"minInterval" legacy:"smsMinInterval" d:"60"`                // 短信最低间隔时长（s） 0不限制
	SmsMaxIpLimit         int    `json:"maxIpLimit" legacy:"smsMaxIpLimit" d:"10"`                  // 单IP最大单日发送次数 0不限制
	SmsCodeExpire         int    `json:"codeExpire" legacy:"smsCodeExpire" d:"300"`                 // 短信验证码默认过期时间(s)
	SmsCodeLength         int    `json:"codeLength" legacy:"smsCodeLength" d:"6"`                   // 短信验证码长度
	SmsCodeMaxVerifyTimes int    `json:"codeMaxVerifyTimes" legacy:"smsCodeMaxVerifyTimes" d:"5"`   // 短信验证码最大验证次数
	// 阿里云
	AliYunAccessKeyID     string         `json:"aliyunAccessKeyId" legacy:"smsAliYunAccessKeyID"`
	AliYunAccessKeySecret string         `json:"aliyunAccessKeySecret" legacy:"smsAliYunAccessKeySecret"`
	AliYunSign            string         `json:"aliyunSign" legacy:"smsAliYunSign"`
	AliYunTemplate        []*SmsTemplate `json:"aliyunTemplate" legacy:"smsAliYunTemplate" d:"[]"` // 模板列表
	// 腾讯云
	TencentSecretId  string         `json:"tencentSecretId" legacy:"smsTencentSecretId"`
	TencentSecretKey string         `json:"tencentSecretKey" legacy:"smsTencentSecretKey"`
	TencentEndpoint  string         `json:"tencentEndpoint" legacy:"smsTencentEndpoint"`
	TencentRegion    string         `json:"tencentRegion" legacy:"smsTencentRegion"`
	TencentAppId     string         `json:"tencentAppId" legacy:"smsTencentAppId"`
	TencentSign      string         `json:"tencentSign" legacy:"smsTencentSign"`
	TencentTemplate  []*SmsTemplate `json:"tencentTemplate" legacy:"smsTencentTemplate" d:"[]"` // 模板列表
}

// WechatOfficialAccountConfig 微信公众号配置
type WechatOfficialAccountConfig struct {
	OfficialAppID          string `json:"appId" legacy:"officialAccountAppId"`                   // appid
	OfficialAppSecret      string `json:"appSecret" legacy:"officialAccountAppSecret"`           // app secret
	OfficialToken          string `json:"token" legacy:"officialAccountToken"`                   // token
	OfficialEncodingAESKey string `json:"encodingAESKey" legacy:"officialAccountEncodingAESKey"` // EncodingAESKey
}

// WechatOpenPlatformConfig 微信开放平台配置
type WechatOpenPlatformConfig struct {
	OpenAppID          string `json:"appId" legacy:"openPlatformAppId"`                   // appid
	OpenAppSecret      string `json:"appSecret" legacy:"openPlatformAppSecret"`           // app secret
	OpenToken          string `json:"token" legacy:"openPlatformToken"`                   // token
	OpenEncodingAESKey string `json:"encodingAESKey" legacy:"openPlatformEncodingAESKey"` // EncodingAESKey
}

// WechatConfig 微信配置
type WechatConfig struct {
	OfficialAccount *WechatOfficialAccountConfig `json:"officialAccount" d:""`
	OpenPlatform    *WechatOpenPlatformConfig    `json:"openPlatform" d:""`
}

type GeeTestConfig struct {
	Enabled    bool   `json:"enabled" legacy:"riskGeeTestEnabled" d:"false"`
	CaptchaID  string `json:"captchaId" legacy:"riskGeeTestCaptchaID" d:""`
	CaptchaKey string `json:"captchaKey" legacy:"riskGeeTestCaptchaKey" d:""`
	APIHost    string `json:"apiHost" legacy:"riskGeeTestAPIHost" d:"gcaptcha4.geetest.com"`
}

type RiskScenePolicy struct {
	Scene           string   `json:"scene"`
	BotMethods      []string `json:"botMethods"`
	StepUpMethods   []string `json:"stepUpMethods"`
	RequireBotCheck bool     `json:"requireBotCheck"`
	TTLSeconds      int      `json:"ttlSeconds"`
}

type RiskConfig struct {
	DefaultBotProvider      string             `json:"defaultBotProvider" legacy:"riskDefaultBotProvider" d:"captcha"`
	DefaultCodeExpire       int                `json:"defaultCodeExpire" legacy:"riskDefaultCodeExpire" d:"300"`
	DefaultLinkExpire       int                `json:"defaultLinkExpire" legacy:"riskDefaultLinkExpire" d:"1800"`
	DefaultSessionExpire    int                `json:"defaultSessionExpire" legacy:"riskDefaultSessionExpire" d:"600"`
	DefaultRecoveryExpire   int                `json:"defaultRecoveryExpire" legacy:"riskDefaultRecoveryExpire" d:"1800"`
	MaxVerifyFailures       int                `json:"maxVerifyFailures" legacy:"riskMaxVerifyFailures" d:"5"`
	MaxSendPerTargetPerHour int                `json:"maxSendPerTargetPerHour" legacy:"riskMaxSendPerTargetPerHour" d:"10"`
	GeeTest                 *GeeTestConfig     `json:"geetest" d:""`
	ScenePolicies           []*RiskScenePolicy `json:"scenePolicies" legacy:"riskScenePolicies" d:"[]"`
}

type SocialProviderConfig struct {
	Key          string   `json:"key"`
	Enabled      bool     `json:"enabled" d:"false"`
	AppID        string   `json:"appId" d:""`
	ClientID     string   `json:"clientId" d:""`
	ClientSecret string   `json:"clientSecret" d:""`
	AppSecret    string   `json:"appSecret" d:""`
	RedirectURI  string   `json:"redirectUri" d:""`
	Scopes       []string `json:"scopes" d:""`
	APIBaseURL   string   `json:"apiBaseUrl" d:""`
	Extra        string   `json:"extra" d:""`
}

type PasskeyConfig struct {
	Enabled                 bool     `json:"enabled" d:"false"`
	RPID                    string   `json:"rpId" legacy:"rpId" d:""`
	RPDisplayName           string   `json:"rpDisplayName" d:"iTi-FrameGo"`
	RPOrigins               []string `json:"rpOrigins" d:"[]"`
	RequireResident         bool     `json:"requireResident" d:"false"`
	RequireUserVerification string   `json:"requireUserVerification" d:"preferred"`
}

type SocialConfig struct {
	DefaultAutoBind bool                    `json:"defaultAutoBind" legacy:"socialDefaultAutoBind" d:"false"`
	Passkey         *PasskeyConfig          `json:"passkey" d:""`
	Providers       []*SocialProviderConfig `json:"providers" legacy:"socialProviders" d:"[]"`
}

// AuthConfig 鉴权配置 登录、注册配置
type AuthConfig struct {
	RegisterEnabled    bool     `json:"registerEnabled" d:"true"`         // 是否启用注册功能
	RegisterCaptcha    bool     `json:"registerCaptcha" d:"false"`        // 是否启用注册验证码
	RegisterAutoLogin  bool     `json:"registerAutoLogin" d:"false"`      // 是否注册后自动登录
	LoginCaptcha       bool     `json:"loginCaptcha" d:"true"`            // 是否启用登录验证码
	LoginAutoRegister  bool     `json:"loginAutoRegister" d:"false"`      // 登录无用户时自动注册
	LoginRequireMFA    bool     `json:"loginRequireMFA" d:"true"`         // 登录时是否要求执行MFA
	CaptchaType        int      `json:"captchaType" d:"1"`                // 图形验证码类型
	DefaultUserRoleIds []string `json:"defaultUserRoleIds" d:"[]"`        // 默认注册用户角色ID列表，与Code对应，优先取ID
	DefaultUserRoles   []string `json:"defaultUserRoles" d:"[\"user\"]"`  // 默认注册用户角色Code列表
	DefaultUserDepts   []string `json:"defaultUserDepts" d:"[]"`          // 默认注册用户部门ID列表
	DefaultUserPosts   []string `json:"defaultUserPosts" d:"[]"`          // 默认注册用户岗位ID列表
	DefaultPassword    string   `json:"defaultPassword" d:"123456"`       // 默认注册用户密码（验证码注册的情况）
	ActivationExpire   int      `json:"activationExpire" d:"259200"`      // 激活链接有效期（秒）
}

// RoleConfig 角色配置
type RoleConfig struct {
	MaxInheritLevel int    `json:"maxInheritLevel" d:"10"`    // 角色继承最大层级（1-20）
	DeleteStrategy  string `json:"deleteStrategy" d:"forbid"` // 删除策略：forbid-禁止删除有子角色的角色 | cascade-级联删除 | promote-提升子角色
	InheritEnabled  bool   `json:"inheritEnabled" d:"true"`   // 是否启用角色继承功能
}
