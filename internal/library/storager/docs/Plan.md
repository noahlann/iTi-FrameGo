# Storager 存储库重新设计方案

## Context

当前 `storager` 库存在关键的关注点混淆：`storage.go` 中约 50% 是业务逻辑（`SaveFileRecord` 操作 `dao.SysFile`、`CheckMultipart` 查询数据库+调用 `token.UserId`），`model.go` 引用了 `entity.SysFile` 和 `ghttp.UploadFile`。

本次重设计将 storager 改造为**纯粹的底层存储库**。

**依赖边界**:
- **允许**: Go 标准库、GoFrame 核心包、云 SDK、`internal/model`
- **禁止**: `internal/logic`、`internal/service`、`internal/dao`、`internal/model/entity`、`ghttp`、`token`

---

## 一、核心接口

### 1.1 StorageDriver 接口

**文件**: `driver.go`

```go
type StorageDriver interface {
    // ---- 基础 CRUD ----
    PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error)
    GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error)
    GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (url string, err error)
    DeleteObject(ctx context.Context, objectKey string) error
    ObjectExists(ctx context.Context, objectKey string) (bool, error)

    // ---- 缩略图 ----
    // 所有驱动均返回 URL：
    //   - 云驱动返回原生图片处理 URL
    //   - Local/MinIO 基于配置生成业务缩略图 URL（如 /file/thumbnail/{objectKey}?w=200&h=200）
    //   - 若未配置缩略图，返回 ""
    GetThumbnailURL(ctx context.Context, objectKey string, width, height int,
        opts ...GetURLOption) (url string, err error)

    // ---- 分片上传（驱动级原始操作）----
    InitiateMultipartUpload(ctx context.Context, objectKey string,
        opts ...PutOption) (*MultipartUpload, error)
    UploadPart(ctx context.Context, uploadId string, partNumber int,
        reader io.Reader, size int64) (*UploadPartResult, error)
    ListParts(ctx context.Context, uploadId string) ([]UploadPartResult, error)
    CompleteMultipartUpload(ctx context.Context, uploadId string,
        parts []CompletePart) (objectKey string, err error)
    AbortMultipartUpload(ctx context.Context, uploadId string) error
}
```

**关键变更 vs 现状**:
| 现有设计 | 新设计 | 原因 |
|---------|--------|------|
| `GetObject` 返回 `[]byte` | 返回 `io.ReadCloser` | 流式读取，避免大文件全量加载内存 |
| `GetThumbnailURL` 返回 `(string, error)` | 保持 `(string, error)` | 所有驱动统一返回 URL，不需要 `supported` 标志 |
| `InitiateMultipartUpload` 接收 `*InitiateMultipartUploadInput` | 接收 `objectKey string, opts...` | 移除业务结构体依赖 |
| `UploadPart` 接收 `*UploadPartInput`（含 `*ghttp.UploadFile`） | 接收 `uploadId, partNumber, io.Reader, size` | 移除 ghttp 依赖 |
| `CompleteMultipartUpload` 接收 `uploadId` | 接收 `uploadId, []CompletePart` | 显式传递分片信息，符合 S3 协议 |

### 1.2 Options

**文件**: `option.go`

从 `driver.go` 拆分到独立文件。`PutOption`/`PutOptions`/`GetURLOption`/`GetURLOptions` 及所有 `With*`/`Apply*` 函数保持不变。增加缺失的 `WithContentEncoding`。

---

## 二、数据模型

### 2.1 保留模型

**文件**: `model.go`

```go
// FileMeta 文件元数据（纯粹，无业务依赖）
type FileMeta struct {
    Filename string `json:"filename"` // 原始文件名
    Size     int64  `json:"size"`     // 文件大小（字节）
    Kind     string `json:"kind"`     // 分类: image/doc/audio/video/zip/other
    MimeType string `json:"mimeType"` // MIME 类型
    Ext      string `json:"ext"`      // 扩展名（不含点，如 "jpg"）
    Md5      string `json:"md5"`      // 内容哈希
}

// NewFileMeta 从文件名、大小、MD5 构造，自动填充 Kind 和 MimeType
func NewFileMeta(filename string, size int64, md5 string) *FileMeta

// MultipartUpload 由 InitiateMultipartUpload 返回
type MultipartUpload struct {
    UploadId  string `json:"uploadId"`  // 驱动级上传 ID
    ObjectKey string `json:"objectKey"` // 目标对象键
}

// UploadPartResult 由 UploadPart 返回
type UploadPartResult struct {
    PartNumber int    `json:"partNumber"`
    ETag       string `json:"etag"`
    Size       int64  `json:"size"`
}

// CompletePart 传给 CompleteMultipartUpload
type CompletePart struct {
    PartNumber int    `json:"partNumber"`
    ETag       string `json:"etag"`
}

// UploadPartStatus 由包级 UploadPart 返回（含进度信息）
type UploadPartStatus struct {
    Part        UploadPartResult `json:"part"`        // 本次上传的分片
    Progress    float64          `json:"progress"`    // 总进度 (0-100)
    AllUploaded bool             `json:"allUploaded"` // 是否全部分片已上传
    WaitParts   []int            `json:"waitParts"`   // 剩余待上传分片序号
}

// UploadProgress 由 GetUploadProgress 返回
type UploadProgress struct {
    UploadId      string             `json:"uploadId"`
    ObjectKey     string             `json:"objectKey"`
    Driver        string             `json:"driver"`
    TotalParts    int                `json:"totalParts"`
    UploadedParts []UploadPartResult `json:"uploadedParts"`
    Progress      float64            `json:"progress"`
    WaitParts     []int              `json:"waitParts"`
}
```

### 2.2 移除的类型（迁移到业务层 DTO）

- `PutObjectInput` / `PutObjectOutput` / `PutObjectOption` — 混合业务概念
- `CheckMultipartModel`（含 `*entity.SysFile`）— 业务编排结果
- `UploadPartInput`（含 `*ghttp.UploadFile`）— 已由方法参数替代
- `UploadPartOutput`（含 `*entity.SysFile`）— 已由 `UploadPartStatus` 替代
- `InitiateMultipartUploadInput` — 已由方法参数替代
- `MultipartProgress` 结构体保留但改为 unexported（`multipartState`），由 storager 内部管理

---

## 三、配置

### 3.1 驱动配置结构体

**文件**: `config.go`

storager 可以导入 `internal/model`，直接使用 `model.StorageConfig`。每个驱动定义自己的配置结构体，由 `extractXxxConfig` 从 `model.StorageConfig` 提取。

```go
// DriverConfig 所有驱动共享的基础配置
type DriverConfig struct {
    BasePath string // 默认基础路径
}

type LocalConfig struct {
    DriverConfig
    RootDir      string // server.serverRoot + LocalPath 拼接后的根目录
    FileBaseURL  string // 文件访问 URL 前缀
    ThumbBaseURL string // 缩略图 URL 前缀（如 /file/thumbnail）
}

type OssConfig struct {
    DriverConfig
    Endpoint  string
    AccessKey string
    SecretKey string
    Bucket    string
    BucketURL string
}

type CosConfig struct {
    DriverConfig
    SecretId  string
    SecretKey string
    BucketURL string
}

type QiNiuConfig struct {
    DriverConfig
    AccessKey string
    SecretKey string
    Domain    string
    Bucket    string
}

type MinioConfig struct {
    DriverConfig
    Endpoint     string
    AccessKey    string
    SecretKey    string
    Bucket       string
    UseSSL       bool
    Domain       string
    ThumbBaseURL string // 缩略图 URL 前缀（同 Local）
}

type UCloudConfig struct {
    DriverConfig
    PublicKey  string
    PrivateKey string
    BucketHost string
    BucketName string
    FileHost   string
    Endpoint   string
}

// extractXxxConfig 从 model.StorageConfig 提取驱动配置
func extractLocalConfig(cfg *model.StorageConfig) LocalConfig { ... }
func extractOssConfig(cfg *model.StorageConfig) OssConfig { ... }
// ... 其他驱动
```

### 3.2 配置加载

Manager 通过注入的 `ConfigLoaderFunc` 获取 `*model.StorageConfig`。驱动在构造时接收配置，缓存为字段，不再每次方法调用重新加载。

```go
type ConfigLoaderFunc func(ctx context.Context) (*model.StorageConfig, error)
```

**`global.Init`** 中传入 `config.GetStorage`。

---

## 四、Manager 与驱动注册

### 4.1 驱动常量（自包含）

**文件**: `storager.go`

```go
const (
    DriverLocal  = "local"
    DriverOss    = "oss"
    DriverCos    = "cos"
    DriverMinio  = "minio"
    DriverQiNiu  = "qiniu"
    DriverUCloud = "ucloud"
)
```

不再引用 `internal/consts`，`consts` 包中的存储常量可删除。

### 4.2 DriverFactory 注册

```go
type DriverFactory func(cfg *model.StorageConfig) (StorageDriver, error)

type manager struct {
    mu            sync.RWMutex
    drivers       map[string]StorageDriver
    factories     map[string]DriverFactory
    defaultName   string
    defaultDriver StorageDriver
    configLoader  ConfigLoaderFunc
    progressStore *progressStore  // 内部进度存储
}

var defaultManager *manager
```

内置工厂：

```go
func builtinFactories() map[string]DriverFactory {
    return map[string]DriverFactory{
        DriverLocal: func(cfg *model.StorageConfig) (StorageDriver, error) {
            return NewLocalDriver(extractLocalConfig(cfg)), nil
        },
        DriverOss: func(cfg *model.StorageConfig) (StorageDriver, error) {
            return NewOssDriver(extractOssConfig(cfg))
        },
        // ...
    }
}
```

### 4.3 包级公共 API

```go
// ---- 生命周期 ----
func Init(ctx context.Context, configLoader ConfigLoaderFunc) error
func ClearCache()  // 清除驱动缓存，配置变更后调用

// ---- 驱动获取 ----
func Instance() StorageDriver          // 默认驱动（未初始化 panic）
func Get(name ...string) StorageDriver // 命名驱动（回退默认）
func Local() StorageDriver
func Oss() StorageDriver
func Cos() StorageDriver
func QiNiu() StorageDriver
func UCloud() StorageDriver
func Minio() StorageDriver

// ---- 注册扩展 ----
func RegisterDriverFactory(name string, factory DriverFactory)
func RegisterDriver(name string, driver StorageDriver)

// ---- 基础操作便捷包装（委托默认驱动）----
func PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (string, error)
func GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error)
func GetObjectToBytes(ctx context.Context, objectKey string) ([]byte, error)
func GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (string, error)
func DeleteObject(ctx context.Context, objectKey string) error
func ObjectExists(ctx context.Context, objectKey string) (bool, error)
func GetThumbnailURL(ctx context.Context, objectKey string, w, h int, opts ...GetURLOption) (string, error)

// ---- 分片上传（含内部进度管理）----
func InitiateMultipartUpload(ctx context.Context, objectKey string, totalParts int,
    driver string, opts ...PutOption) (*MultipartUpload, error)
func UploadPart(ctx context.Context, uploadId string, partNumber int,
    reader io.Reader, size int64) (*UploadPartStatus, error)
func CompleteMultipartUpload(ctx context.Context, uploadId string) (objectKey string, err error)
func AbortMultipartUpload(ctx context.Context, uploadId string) error
func GetUploadProgress(ctx context.Context, uploadId string) (*UploadProgress, error)

// ---- 工具 ----
func CalcMd5(reader io.Reader) (string, error)
func NewFileMeta(filename string, size int64, md5 string) *FileMeta
func GenObjectKey(basePath, hash, ext string) string
func GenObjectKeyWith(gen ObjectKeyGenerator, basePath, hash, ext string) string

// ---- MIME 工具 ----
func GetFileMimeType(ext string) string
func GetFileKind(ext string) string
func IsImgType(ext string) bool
func IsDocType(ext string) bool
func IsAudioType(ext string) bool
func IsVideoType(ext string) bool
func IsZipType(ext string) bool
```

---

## 五、分片上传内部进度管理

### 5.1 内部状态

storager 内部维护分片进度，业务层**不直接管理**进度。

```go
// unexported，内部使用
type multipartState struct {
    driverUploadId string             // 驱动级 uploadId
    driverName     string             // 驱动名称
    objectKey      string             // 目标对象键
    totalParts     int                // 总分片数
    uploadedParts  []UploadPartResult // 已上传分片
    createdAt      int64              // 创建时间戳
}

type progressStore struct {
    data sync.Map // map[string]*multipartState
}
```

### 5.2 包级分片函数流程

**InitiateMultipartUpload**:
1. 根据 `driver` 获取驱动实例
2. 调用 `driver.InitiateMultipartUpload(ctx, objectKey, opts...)`
3. 获取驱动返回的 `MultipartUpload{UploadId, ObjectKey}`
4. 创建 `multipartState`，存入内部 `progressStore`
5. 返回 `MultipartUpload` 给业务层

**UploadPart**:
1. 从 `progressStore` 加载状态
2. 检查分片是否已上传（重复检查）
3. 调用 `driver.UploadPart(ctx, driverUploadId, partNumber, reader, size)`
4. 更新 `multipartState.uploadedParts`
5. 计算进度并返回 `UploadPartStatus`

**CompleteMultipartUpload**:
1. 从 `progressStore` 加载状态
2. 构造 `[]CompletePart`
3. 调用 `driver.CompleteMultipartUpload(ctx, driverUploadId, parts)`
4. 从 `progressStore` 删除状态
5. 返回 `objectKey`

**AbortMultipartUpload**:
1. 从 `progressStore` 加载状态
2. 调用 `driver.AbortMultipartUpload(ctx, driverUploadId)`
3. 从 `progressStore` 删除状态

**GetUploadProgress**:
1. 从 `progressStore` 加载状态
2. 构造 `UploadProgress`（只读视图）返回

### 5.3 业务层使用示例

```go
// 1. 初始化分片上传
session, err := storager.InitiateMultipartUpload(ctx, objectKey, shardCount, driver)

// 2. 逐片上传
for _, partNum := range waitParts {
    reader := getPartReader(partNum) // 业务层将 ghttp.UploadFile 转为 io.Reader
    status, err := storager.UploadPart(ctx, session.UploadId, partNum, reader, partSize)
    if status.AllUploaded {
        break
    }
}

// 3. 合并
objectKey, err := storager.CompleteMultipartUpload(ctx, session.UploadId)

// 4. 业务层保存文件记录
attachment, err := saveFileRecord(ctx, meta, objectKey, driver) // 业务逻辑
```

---

## 六、缩略图策略

### 6.1 设计原则

**所有驱动统一返回 URL**，不需要 `supported` 标志：
- 云驱动返回原生图片处理 URL（完整 URL）
- Local/MinIO 基于配置的 `ThumbBaseURL` 生成业务缩略图路径（不含 host）
- 若未配置 `ThumbBaseURL`，返回空字符串

### 6.2 各驱动返回值

| 驱动 | `GetThumbnailURL` 返回值示例 |
|------|------------------------------|
| OSS | `https://bucket.oss-cn-beijing.aliyuncs.com/img.jpg?x-oss-process=image/resize,m_fill,w_200,h_200` |
| COS | `https://bucket.cos.ap-guangzhou.myqcloud.com/img.jpg?imageMogr2/thumbnail/200x200` |
| QiNiu | `https://cdn.example.com/img.jpg?imageView2/1/w/200/h/200` |
| UCloud | `https://cdn.ucloud.cn/img.jpg?iopcmd=thumbnail&type=6&width=200&height=200` |
| Local | `/file/thumbnail/storage/uploads/abc123.jpg?w=200&h=200` |
| MinIO | `/file/thumbnail/uploads/abc123.jpg?w=200&h=200` |

### 6.3 Local/MinIO 实现

```go
func (d *LocalDriver) GetThumbnailURL(ctx context.Context, objectKey string,
    width, height int, opts ...GetURLOption) (string, error) {
    if d.config.ThumbBaseURL == "" {
        return "", nil // 未配置缩略图
    }
    return fmt.Sprintf("%s/%s?w=%d&h=%d", d.config.ThumbBaseURL, objectKey, width, height), nil
}
```

### 6.4 业务层 NOS 简化

现有 `nos.go` 中的 `driverSupportsThumbnail()` 硬编码 switch 可移除。NOS 逻辑可以通过 URL 特征判断：
- 完整 URL（`http(s)://`开头）→ 从云端下载缩略图
- 相对路径（`/` 开头）→ 本地生成缩略图
- 空字符串 → 不支持缩略图

---

## 七、错误处理

**文件**: `errors.go`

保持现有 50001-50099 错误码和 i18n key 模式，无变更。

```go
const (
    CodeDriverNotFound      = 50001
    CodeObjectNotFound      = 50002
    CodeUploadFailed        = 50003
    CodeDownloadFailed      = 50004
    CodeDeleteFailed        = 50005
    CodeInvalidObjectKey    = 50006
    CodeMultipartNotFound   = 50007
    CodePartAlreadyUploaded = 50008
    CodeInvalidFileType     = 50009
    CodeFileTooLarge        = 50010
    CodeDriverInitFailed    = 50011
    CodeInvalidConfig       = 50012
    CodeMergeFailed         = 50013
    CodeStorageError        = 50099
)
```

对应 `var Err*` 预定义错误和 i18n key 保持不变。

---

## 八、ObjectKey 生成器

**文件**: `object_key.go`

保持现有接口和三个实现不变。增加函数适配器：

```go
type ObjectKeyGeneratorFunc func(basePath, hash, ext string) string

func (f ObjectKeyGeneratorFunc) Generate(basePath, hash, ext string) string {
    return f(basePath, hash, ext)
}
```

---

## 九、MIME 工具清理

**文件**: `mime.go`

- **移除** `UploadFileByte(*ghttp.UploadFile)` 函数
- **移除** `ghttp` 和 `io` 导入
- 所有类型映射和判断函数保持不变

---

## 十、各驱动实现要点

### 通用变更（所有驱动）
- 构造函数接收类型化配置（如 `NewOssDriver(cfg OssConfig) *OssDriver`）
- 云 SDK 客户端在构造时创建并缓存为结构体字段，不再每次调用重建
- `GetObject` 返回 `io.ReadCloser`
- `UploadPart` 接收 `io.Reader + size`
- 不再调用 `SaveFileRecord`、`GenUploadId`、`GetMultipartProgress` 等业务函数
- 不再调用 `getStorageConfig(ctx)` — 配置已在构造时注入

### LocalDriver (`driver_local.go`)
- `GetObject` 返回 `*os.File`（实现 `io.ReadCloser`）
- `PutObject` 改为流式写入（`io.Copy` 替代 `io.ReadAll`）
- `GetThumbnailURL` 基于 `config.ThumbBaseURL` 生成路径
- 分片：`InitiateMultipartUpload` 创建临时目录返回生成的 uploadId；`UploadPart` 写入分片文件到临时目录；`CompleteMultipartUpload` 按序合并清理
- 合并函数 `mergePartFile` 改为流式 `io.Copy` 避免内存占用

### OssDriver (`driver_oss.go`)
- `*oss.Bucket` 缓存在结构体中
- `GetObject` 返回 `bucket.GetObject()` 的 `io.ReadCloser`
- 分片使用 OSS 原生 API
- `GetThumbnailURL` 拼接 `x-oss-process` 参数

### CosDriver (`driver_cos.go`)
- `*cos.Client` 缓存在结构体中
- `GetObject` 返回 `resp.Body`
- 分片使用 COS 原生 API
- `GetThumbnailURL` 拼接 `imageMogr2` 参数

### QiNiuDriver (`driver_qiniu.go`)
- `*auth.Credentials` 缓存在结构体中
- 分片使用 `ResumeUploaderV2` 或等效 API
- `GetThumbnailURL` 拼接 `imageView2` 参数

### MinioDriver (`driver_minio.go`)
- `*minio.Client` 和 `*minio.Core` 缓存在结构体中
- `GetObject` 返回 `*minio.Object`（实现 `io.ReadCloser`）
- 分片使用 `Core.NewMultipartUpload/PutObjectPart/CompleteMultipartUpload`
- `GetThumbnailURL` 基于 `config.ThumbBaseURL` 生成路径（同 Local）

### UCloudDriver (`driver_ucloud.go`)
- UCloud SDK 客户端缓存在结构体中
- 分片使用 UCloud 原生 API
- `GetThumbnailURL` 拼接 `iopcmd=thumbnail` 参数

---

## 十一、文件结构

```
internal/library/storager/
├── storager.go          # Init()、manager、驱动常量、包级便捷函数
│                        #   包级分片函数（含内部进度管理）
├── driver.go            # StorageDriver 接口定义
├── option.go            # PutOption/GetURLOption 及 Apply 函数
├── model.go             # FileMeta、MultipartUpload、UploadPartResult、
│                        #   CompletePart、UploadPartStatus、UploadProgress
├── config.go            # 各驱动配置结构体、extractXxxConfig 函数
├── object_key.go        # ObjectKeyGenerator 接口 + 3 个实现 + 函数适配器
├── progress.go          # progressStore（unexported, sync.Map）+ multipartState
├── mime.go              # MIME 映射和文件分类工具（无 ghttp 依赖）
├── errors.go            # 错误码 50001-50099 + i18n key
├── temp_file.go         # TempFileManager（保持不变）
├── driver_local.go      # LocalDriver
├── driver_oss.go        # OssDriver
├── driver_cos.go        # CosDriver
├── driver_qiniu.go      # QiNiuDriver
├── driver_minio.go      # MinioDriver
├── driver_ucloud.go     # UCloudDriver
└── docs/                # 文档（更新）
```

---

## 十二、从 storager 移除的函数

迁移到 `internal/logic/common/upload/` 或相关业务模块：

| 函数 | 原因 |
|------|------|
| `HasFile()` | 查询 `dao.SysFile` |
| `SaveFileRecord()` | 写入 `dao.SysFile`，依赖 `token.UserId` |
| `CheckMultipart()` | 业务编排（校验+去重+进度管理） |
| `GenUploadId()` | 依赖 `token.UserId` |
| `GetOrCreateMultipartProgress()` | 业务编排 |
| `ValidateFileMeta()` | 业务校验规则 |
| `CalcFileMd5(*ghttp.UploadFile)` | 依赖 `ghttp` |
| `GetFileMeta(*ghttp.UploadFile)` | 依赖 `ghttp` |
| `UploadFileByte(*ghttp.UploadFile)` | 依赖 `ghttp` |
| `GetDefaultBasePath()` | 业务关注点（各驱动路径映射） |
| `IsSupportedDriver()` | 改为 manager 内部 `HasDriver()` |
| `New()` | 废弃方法，直接删除 |

---

## 十三、集成变更

### global/init.go

```go
// Before:
driverName := g.Cfg().MustGet(ctx, "storage.drive", "local").String()
storager.SetDefaultDriver(ctx, driverName)

// After:
if err := storager.Init(ctx, config.GetStorage); err != nil {
    g.Log().Fatalf(ctx, "storager init failed: %v", err)
}
```

### consts/upload.go

删除存储驱动常量（`StorageDriverLocal` 等），全部使用 `storager.DriverLocal`。更新所有引用点。

### 业务层

从 `storage.go` 移出的函数迁移到业务逻辑层。业务层将 `*ghttp.UploadFile` 转为 `io.Reader` 后调用 storager。

### nos.go

- `GetObject` 返回值从 `[]byte` 改为 `io.ReadCloser`
- `GetThumbnail` 移除 `driverSupportsThumbnail()` 硬编码 switch
- 通过 URL 特征判断缩略图来源

---

## 十四、实施顺序

1. **Phase 1 - 核心接口和模型**: `driver.go`、`option.go`、`model.go`、`config.go`、`errors.go`、`object_key.go`
2. **Phase 2 - Manager + 内部进度管理**: `storager.go`、`progress.go`
3. **Phase 3 - 驱动实现**: 6 个 `driver_*.go`，从 `driver_local.go` 开始
4. **Phase 4 - MIME 清理**: 移除 `ghttp` 依赖
5. **Phase 5 - 业务层迁移**: 移除的函数迁移到 `internal/logic/common/upload/`
6. **Phase 6 - 集成更新**: `global/init.go`、`consts/`、`nos/`、`file/`
7. **Phase 7 - 清理**: 删除旧文件、更新导入

---

## 十五、验证

1. **编译检查**: `go build ./...` 确保无导入循环
2. **依赖检查**: storager 包 import 中无 `dao`、`entity`、`service`、`token`、`ghttp`、`logic`
3. **接口合规**: 所有 6 个驱动实现 `StorageDriver` 接口
4. **本地驱动测试**: PutObject → GetObject → GetObjectURL → GetThumbnailURL → DeleteObject
5. **分片测试**: InitiateMultipartUpload → UploadPart × N → CompleteMultipartUpload
6. **集成测试**: 启动应用，测试文件上传/下载/缩略图完整流程
