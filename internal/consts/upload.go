package consts

// 存储驱动类型
const (
	StorageDriverLocal  = "local"  // 本地存储
	StorageDriverOss    = "oss"    // 阿里云OSS
	StorageDriverCos    = "cos"    // 腾讯云COS
	StorageDriverMinio  = "minio"  // MinIO对象存储
	StorageDriverQiNiu  = "qiniu"  // 七牛云对象存储
	StorageDriverUCloud = "ucloud" // UCloud对象存储
)

// 文件访问类型
const (
	FileAccessPublic  = "public"  // 公开访问
	FileAccessPrivate = "private" // 私有访问（签名URL）
)

// 临时文件目录
const (
	TempFileDir = "storage/temp" // 临时文件存储目录
)
