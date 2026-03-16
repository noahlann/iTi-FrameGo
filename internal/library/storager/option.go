package storager

// PutOption 上传选项
// 用于配置文件上传行为
// 所有选项都是可选的
type PutOption func(*PutOptions)

// PutOptions 上传选项集合
// 包含所有可配置的上传参数
type PutOptions struct {
	ObjectKey       string            // 对象键（完整路径）
	Size            int64             // 文件大小（字节）
	ContentType     string            // MIME类型
	CacheControl    string            // 缓存控制
	ContentEncoding string            // 内容编码
	Metadata        map[string]string // 自定义元数据
	ACL             string            // 访问控制
}

// WithObjectKey 设置对象键
// 如果不设置，驱动会生成默认对象键
func WithObjectKey(objectKey string) PutOption {
	return func(o *PutOptions) {
		o.ObjectKey = objectKey
	}
}

// WithSize 设置文件大小
// 主要用于分片上传时的进度计算
func WithSize(size int64) PutOption {
	return func(o *PutOptions) {
		o.Size = size
	}
}

// WithContentType 设置内容类型
// 如果不设置，驱动会根据文件扩展名自动判断
func WithContentType(contentType string) PutOption {
	return func(o *PutOptions) {
		o.ContentType = contentType
	}
}

// WithCacheControl 设置缓存控制
// 用于CDN和浏览器缓存控制
func WithCacheControl(cacheControl string) PutOption {
	return func(o *PutOptions) {
		o.CacheControl = cacheControl
	}
}

// WithContentEncoding 设置内容编码
// 用于压缩文件等场景
func WithContentEncoding(contentEncoding string) PutOption {
	return func(o *PutOptions) {
		o.ContentEncoding = contentEncoding
	}
}

// WithMetadata 设置自定义元数据
// 用于存储文件相关的业务数据
func WithMetadata(metadata map[string]string) PutOption {
	return func(o *PutOptions) {
		o.Metadata = metadata
	}
}

// WithACL 设置访问控制
// 用于配置文件的访问权限
func WithACL(acl string) PutOption {
	return func(o *PutOptions) {
		o.ACL = acl
	}
}

// GetURLOption 获取URL选项
// 用于配置文件访问URL的行为

type GetURLOption func(*GetURLOptions)

// GetURLOptions 获取URL选项集合
// 包含所有可配置的URL参数
type GetURLOptions struct {
	AccessType    string // 访问类型: public/private
	ExpireSeconds int64  // 过期时间（秒）
}

// WithAccessType 设置访问类型
// 默认为 public，私有文件需要认证
func WithAccessType(accessType string) GetURLOption {
	return func(o *GetURLOptions) {
		o.AccessType = accessType
	}
}

// WithExpireSeconds 设置过期时间
// 仅对私有文件有效，单位秒
func WithExpireSeconds(seconds int64) GetURLOption {
	return func(o *GetURLOptions) {
		o.ExpireSeconds = seconds
	}
}

// ApplyPutOptions 应用上传选项
// 将选项函数应用到 PutOptions 结构体
func ApplyPutOptions(opts ...PutOption) *PutOptions {
	options := &PutOptions{
		Metadata: make(map[string]string),
	}
	for _, opt := range opts {
		opt(options)
	}
	return options
}

// ApplyGetURLOptions 应用获取URL选项
// 将选项函数应用到 GetURLOptions 结构体
func ApplyGetURLOptions(opts ...GetURLOption) *GetURLOptions {
	options := &GetURLOptions{
		AccessType:    "public",
		ExpireSeconds: 3600,
	}
	for _, opt := range opts {
		opt(options)
	}
	return options
}
