# API 设计文档 - Part 1: 核心接口

## 一、驱动管理（manager.go）

### 1.1 DriverManager 结构

```go
package storager

import (
    "context"
    "sync"
    "iTi-FrameGo/internal/library/config"
)

// DriverManager 驱动管理器（单例）
type DriverManager struct {
    drivers sync.Map // map[string]StorageDriver
}

var (
    defaultManager     *DriverManager
    defaultManagerOnce sync.Once
)

// GetManager 获取驱动管理器单例
func GetManager() *DriverManager {
    defaultManagerOnce.Do(func() {
        defaultManager = &DriverManager{}
    })
    return defaultManager
}
```

### 1.2 核心方法

```go
// GetDriver 获取驱动实例（带缓存）
func (m *DriverManager) GetDriver(ctx context.Context, name string) (StorageDriver, error) {
    // 如果 name 为空，使用默认驱动
    if name == "" {
        cfg, err := config.GetStorage(ctx)
        if err != nil {
            return nil, err
        }
        name = cfg.Drive
    }
    
    // 从缓存获取
    if driver, ok := m.drivers.Load(name); ok {
        return driver.(StorageDriver), nil
    }
    
    // 创建新驱动实例
    driver, err := m.createDriver(ctx, name)
    if err != nil {
        return nil, err
    }
    
    // 存入缓存
    m.drivers.Store(name, driver)
    return driver, nil
}

// createDriver 创建驱动实例
func (m *DriverManager) createDriver(ctx context.Context, name string) (StorageDriver, error) {
    cfg, err := config.GetStorage(ctx)
    if err != nil {
        return nil, err
    }
    
    switch name {
    case consts.StorageDriverLocal:
        return &LocalDriver{config: cfg}, nil
    case consts.StorageDriverOss:
        return NewOssDriver(ctx, cfg)
    case consts.StorageDriverCos:
        return NewCosDriver(ctx, cfg)
    case consts.StorageDriverQiNiu:
        return NewQiNiuDriver(ctx, cfg)
    case consts.StorageDriverUCloud:
        return NewUCloudDriver(ctx, cfg)
    case consts.StorageDriverMinio:
        return NewMinioDriver(ctx, cfg)
    default:
        return nil, gerror.Newf("不支持的驱动类型: %s", name)
    }
}

// RegisterDriver 注册自定义驱动
func (m *DriverManager) RegisterDriver(name string, driver StorageDriver) {
    m.drivers.Store(name, driver)
}

// ClearCache 清除驱动缓存（用于配置更新后）
func (m *DriverManager) ClearCache() {
    m.drivers.Range(func(key, value interface{}) bool {
        m.drivers.Delete(key)
        return true
    })
}

// WarmUp 预热驱动（启动时调用）
func (m *DriverManager) WarmUp(ctx context.Context) error {
    cfg, err := config.GetStorage(ctx)
    if err != nil {
        return err
    }
    
    // 预创建默认驱动
    _, err = m.GetDriver(ctx, cfg.Drive)
    return err
}
```

### 1.3 全局便捷函数

```go
// GetDriver 获取驱动实例（全局便捷函数）
func GetDriver(ctx context.Context, name string) (StorageDriver, error) {
    return GetManager().GetDriver(ctx, name)
}

// GetDefaultDriver 获取默认驱动
func GetDefaultDriver(ctx context.Context) (StorageDriver, error) {
    return GetManager().GetDriver(ctx, "")
}
```

## 二、能力声明（capabilities.go）

### 2.1 接口定义

```go
package storager

// DriverCapabilities 驱动能力声明接口
type DriverCapabilities interface {
    // SupportNativeThumbnail 是否原生支持缩略图
    // true: 云厂商原生支持（OSS/COS/QiNiu/UCloud）
    // false: 需要项目提供（Local/Minio）
    SupportNativeThumbnail() bool
    
    // SupportNativeMultipart 是否原生支持分片上传
    // true: 云厂商原生支持
    // false: 需要项目模拟
    SupportNativeMultipart() bool
    
    // SupportStreamUpload 是否支持流式上传（io.ReaderAt）
    // true: 支持 io.ReaderAt 接口
    // false: 仅支持 io.Reader
    SupportStreamUpload() bool
}

// BaseCapabilities 基础能力实现（默认值）
type BaseCapabilities struct {
    nativeThumbnail bool
    nativeMultipart bool
    streamUpload    bool
}

func (c *BaseCapabilities) SupportNativeThumbnail() bool {
    return c.nativeThumbnail
}

func (c *BaseCapabilities) SupportNativeMultipart() bool {
    return c.nativeMultipart
}

func (c *BaseCapabilities) SupportStreamUpload() bool {
    return c.streamUpload
}
```

### 2.2 各驱动能力声明

```go
// LocalDriver 能力
type LocalCapabilities struct {
    BaseCapabilities
}

func NewLocalCapabilities() *LocalCapabilities {
    return &LocalCapabilities{
        BaseCapabilities: BaseCapabilities{
            nativeThumbnail: false, // 不支持
            nativeMultipart: false, // 需要项目模拟
            streamUpload:    true,  // 支持
        },
    }
}

// OssDriver 能力
type OssCapabilities struct {
    BaseCapabilities
}

func NewOssCapabilities() *OssCapabilities {
    return &OssCapabilities{
        BaseCapabilities: BaseCapabilities{
            nativeThumbnail: true, // 原生支持
            nativeMultipart: true, // 原生支持
            streamUpload:    true, // 支持
        },
    }
}

// 其他驱动类似...
```

## 三、驱动接口（driver.go 修改）

### 3.1 核心接口

```go
package storager

import (
    "context"
    "io"
)

// StorageDriver 存储驱动接口
type StorageDriver interface {
    // ========== 基础操作 ==========
    
    // PutObject 上传文件对象（普通上传，适合小文件）
    PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error)
    
    // PutObjectStream 流式上传文件对象（适合大文件）
    // reader 必须实现 io.ReaderAt 接口
    // 如果驱动不支持，返回 ErrStreamUploadNotSupported
    PutObjectStream(ctx context.Context, reader io.ReaderAt, size int64, opts ...PutOption) (objectKey string, err error)
    
    // GetObject 获取文件对象内容
    GetObject(ctx context.Context, objectKey string) (content []byte, err error)
    
    // GetObjectURL 获取文件对象访问URL
    GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (url string, err error)
    
    // DeleteObject 删除文件对象
    DeleteObject(ctx context.Context, objectKey string) error
    
    // ObjectExists 检查文件对象是否存在
    ObjectExists(ctx context.Context, objectKey string) (exists bool, err error)
    
    // ========== 缩略图 ==========
    
    // GetThumbnailURL 获取缩略图URL
    // 原生支持：返回云厂商处理参数URL（如 OSS 的 ?x-oss-process=...）
    // 不支持：返回项目API地址（如 /api/thumbnail?key=xxx&w=200&h=200）
    GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (url string, err error)
    
    // ========== 分片上传 ==========
    
    // InitiateMultipartUpload 初始化分片上传
    InitiateMultipartUpload(ctx context.Context, in *InitiateMultipartUploadInput) (res *MultipartProgress, err error)
    
    // UploadPart 上传分片
    UploadPart(ctx context.Context, in *UploadPartInput) (res *UploadPartOutput, err error)
    
    // ListParts 列出已上传的分片
    ListParts(ctx context.Context, uploadId string) (parts []UploadedPartInfo, err error)
    
    // CompleteMultipartUpload 完成分片上传（合并分片）
    CompleteMultipartUpload(ctx context.Context, uploadId string) (objectKey string, err error)
    
    // AbortMultipartUpload 取消分片上传
    AbortMultipartUpload(ctx context.Context, uploadId string) error
    
    // ========== 能力声明 ==========
    
    // Capabilities 返回驱动能力声明
    Capabilities() DriverCapabilities
}
```

### 3.2 Options 定义（保持不变）

```go
// PutOption 上传选项
type PutOption func(*PutOptions)

// PutOptions 上传选项集合
type PutOptions struct {
    ObjectKey       string            // 对象键（完整路径）
    Size            int64             // 文件大小
    ContentType     string            // MIME类型
    CacheControl    string            // 缓存控制
    ContentEncoding string            // 内容编码
    Metadata        map[string]string // 自定义元数据
    ACL             string            // 访问控制
}

// GetURLOption 获取URL选项
type GetURLOption func(*GetURLOptions)

// GetURLOptions 获取URL选项集合
type GetURLOptions struct {
    AccessType    string // public/private
    ExpireSeconds int64  // 过期时间（秒）
}

// 选项函数保持不变...
func WithObjectKey(objectKey string) PutOption { ... }
func WithSize(size int64) PutOption { ... }
func WithContentType(contentType string) PutOption { ... }
// ...
```

## 四、使用示例

### 4.1 获取驱动

```go
// 方式1：获取默认驱动
driver, err := storager.GetDefaultDriver(ctx)

// 方式2：获取指定驱动
driver, err := storager.GetDriver(ctx, "oss")

// 方式3：通过管理器获取
manager := storager.GetManager()
driver, err := manager.GetDriver(ctx, "cos")
```

### 4.2 普通上传

```go
file, _ := os.Open("avatar.jpg")
defer file.Close()

driver, _ := storager.GetDriver(ctx, "oss")

objectKey, err := driver.PutObject(ctx, file,
    storager.WithObjectKey("uploads/avatar_123.jpg"),
    storager.WithSize(1024),
    storager.WithContentType("image/jpeg"),
)
```

### 4.3 流式上传（大文件）

```go
file, _ := os.Open("video.mp4")
defer file.Close()
stat, _ := file.Stat()

driver, _ := storager.GetDriver(ctx, "oss")

// 检查是否支持流式上传
if !driver.Capabilities().SupportStreamUpload() {
    // 降级到普通上传
    objectKey, err = driver.PutObject(ctx, file, opts...)
} else {
    // 使用流式上传
    objectKey, err = driver.PutObjectStream(ctx, file, stat.Size(), opts...)
}
```

### 4.4 获取缩略图URL

```go
driver, _ := storager.GetDriver(ctx, "oss")

// 获取缩略图URL
thumbURL, err := driver.GetThumbnailURL(ctx, "uploads/photo.jpg", 200, 200)

// 判断是否原生支持
if driver.Capabilities().SupportNativeThumbnail() {
    // OSS/COS/QiNiu: thumbURL = "https://xxx.com/photo.jpg?x-oss-process=..."
} else {
    // Local/Minio: thumbURL = "/api/thumbnail?key=photo.jpg&w=200&h=200"
}
```

---

**下一步：** 查看 `API_DESIGN_PART2.md` 了解分片上传和 ObjectKey 生成

