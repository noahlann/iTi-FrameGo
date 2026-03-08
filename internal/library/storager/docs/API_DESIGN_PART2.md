# API 设计文档 - Part 2: 分片上传与 ObjectKey

## 一、分片上传接口（multipart.go）

### 1.1 接口设计思路

**问题：** 各厂商分片上传实现差异大
- OSS/COS：原生支持，有完整的 SDK
- QiNiu：使用 ResumeUploader
- UCloud：需要手动管理 state
- Local/Minio：需要项目模拟

**解决方案：** 统一接口定义，各驱动按自己的方式实现

### 1.2 数据模型（model.go 精简）

```go
package storager

import (
    "github.com/gogf/gf/v2/os/gtime"
)

// MultipartProgress 分片上传进度
type MultipartProgress struct {
    UploadId      string             `json:"uploadId"`      // 本地上传事件ID
    ThirdUploadId string             `json:"thirdUploadId"` // 第三方上传事件ID（云厂商返回）
    ObjectKey     string             `json:"objectKey"`     // 目标文件对象键
    ShardCount    int                `json:"shardCount"`    // 分片总数
    UploadedParts []UploadedPartInfo `json:"uploadedParts"` // 已上传的分片信息
    CreatedAt     *gtime.Time        `json:"createdAt"`     // 创建时间
}

// UploadedPartInfo 已上传分片信息
type UploadedPartInfo struct {
    PartNumber int    `json:"partNumber"` // 分片序号（从1开始）
    ETag       string `json:"etag"`       // 分片ETag（用于OSS等）
    Size       int64  `json:"size"`       // 分片大小
    MD5        string `json:"md5"`        // 分片MD5（用于秒传）
}

// InitiateMultipartUploadInput 初始化分片上传输入
type InitiateMultipartUploadInput struct {
    ObjectKey  string `json:"objectKey"  dc:"对象键"`
    TotalParts int    `json:"totalParts" dc:"分片总数"`
}

// InitiateMultipartUploadOutput 初始化分片上传输出
type InitiateMultipartUploadOutput struct {
    UploadId  string `json:"uploadId"  dc:"上传事件ID"`
    WaitParts []int  `json:"waitParts" dc:"等待上传的分片索引"`
}

// UploadPartInput 分片上传输入
type UploadPartInput struct {
    UploadId   string      `json:"uploadId"   dc:"上传事件ID"`
    PartNumber int         `json:"partNumber" dc:"分片序号（从1开始）"`
    Reader     io.Reader   `json:"-"          dc:"分片数据"`
    Size       int64       `json:"size"       dc:"分片大小"`
    MD5        string      `json:"md5"        dc:"分片MD5（可选，用于秒传）"`
    Progress   *MultipartProgress `json:"-"  dc:"进度信息（内部使用）"`
}

// UploadPartOutput 分片上传输出
type UploadPartOutput struct {
    NeedUpload bool    `json:"needUpload" dc:"是否需要实际上传（false表示秒传）"`
    Progress   float64 `json:"progress"   dc:"上传进度（0-100）"`
    Finished   bool    `json:"finished"   dc:"是否完成"`
}
```

### 1.3 驱动接口实现

```go
// StorageDriver 接口中的分片上传方法

// InitiateMultipartUpload 初始化分片上传
// 返回 uploadId 和等待上传的分片索引（支持断点续传）
func (d *OssDriver) InitiateMultipartUpload(ctx context.Context, in *InitiateMultipartUploadInput) (*MultipartProgress, error) {
    // 1. 调用云厂商 SDK 初始化
    imur, err := d.bucket.InitiateMultipartUpload(in.ObjectKey)
    if err != nil {
        return nil, err
    }
    
    // 2. 生成本地 uploadId
    uploadId := generateUploadId()
    
    // 3. 创建进度记录
    progress := &MultipartProgress{
        UploadId:      uploadId,
        ThirdUploadId: imur.UploadID,
        ObjectKey:     in.ObjectKey,
        ShardCount:    in.TotalParts,
        UploadedParts: make([]UploadedPartInfo, 0),
        CreatedAt:     gtime.Now(),
    }
    
    // 4. 保存到缓存（Redis）
    saveMultipartProgress(ctx, progress)
    
    return progress, nil
}

// UploadPart 上传分片
func (d *OssDriver) UploadPart(ctx context.Context, in *UploadPartInput) (*UploadPartOutput, error) {
    // 1. 获取进度信息
    progress := in.Progress
    if progress == nil {
        var err error
        progress, err = getMultipartProgress(ctx, in.UploadId)
        if err != nil {
            return nil, err
        }
    }
    
    // 2. 检查分片是否已上传（秒传）
    for _, part := range progress.UploadedParts {
        if part.PartNumber == in.PartNumber {
            if in.MD5 != "" && part.MD5 == in.MD5 {
                // 分片已存在且MD5匹配，秒传
                return &UploadPartOutput{
                    NeedUpload: false,
                    Progress:   calculateProgress(progress),
                    Finished:   len(progress.UploadedParts) == progress.ShardCount,
                }, nil
            }
        }
    }
    
    // 3. 实际上传分片
    part, err := d.bucket.UploadPart(oss.InitiateMultipartUploadResult{
        UploadID: progress.ThirdUploadId,
        Key:      progress.ObjectKey,
    }, in.Reader, in.Size, in.PartNumber)
    if err != nil {
        return nil, err
    }
    
    // 4. 更新进度
    progress.UploadedParts = append(progress.UploadedParts, UploadedPartInfo{
        PartNumber: in.PartNumber,
        ETag:       part.ETag,
        Size:       in.Size,
        MD5:        in.MD5,
    })
    updateMultipartProgress(ctx, progress)
    
    // 5. 检查是否完成
    finished := len(progress.UploadedParts) == progress.ShardCount
    
    return &UploadPartOutput{
        NeedUpload: true,
        Progress:   calculateProgress(progress),
        Finished:   finished,
    }, nil
}

// CompleteMultipartUpload 完成分片上传
func (d *OssDriver) CompleteMultipartUpload(ctx context.Context, uploadId string) (string, error) {
    // 1. 获取进度信息
    progress, err := getMultipartProgress(ctx, uploadId)
    if err != nil {
        return "", err
    }
    
    // 2. 检查是否所有分片都已上传
    if len(progress.UploadedParts) != progress.ShardCount {
        return "", gerror.New("分片未全部上传")
    }
    
    // 3. 调用云厂商 SDK 完成上传
    var parts []oss.UploadPart
    for _, p := range progress.UploadedParts {
        parts = append(parts, oss.UploadPart{
            PartNumber: p.PartNumber,
            ETag:       p.ETag,
        })
    }
    
    _, err = d.bucket.CompleteMultipartUpload(oss.InitiateMultipartUploadResult{
        UploadID: progress.ThirdUploadId,
        Key:      progress.ObjectKey,
    }, parts)
    if err != nil {
        return "", err
    }
    
    // 4. 删除进度记录
    deleteMultipartProgress(ctx, uploadId)
    
    return progress.ObjectKey, nil
}
```

### 1.4 进度管理（使用缓存）

```go
// 进度保存到 Redis（使用 cache 模块）
func saveMultipartProgress(ctx context.Context, progress *MultipartProgress) error {
    key := fmt.Sprintf("storager:multipart:%s", progress.UploadId)
    return cache.Instance().Set(ctx, key, progress, time.Hour*24*7) // 7天过期
}

func getMultipartProgress(ctx context.Context, uploadId string) (*MultipartProgress, error) {
    key := fmt.Sprintf("storager:multipart:%s", uploadId)
    var progress *MultipartProgress
    err := cache.Instance().Get(ctx, key).Scan(&progress)
    return progress, err
}

func updateMultipartProgress(ctx context.Context, progress *MultipartProgress) error {
    return saveMultipartProgress(ctx, progress)
}

func deleteMultipartProgress(ctx context.Context, uploadId string) error {
    key := fmt.Sprintf("storager:multipart:%s", uploadId)
    _, err := cache.Instance().Remove(ctx, key)
    return err
}
```

## 二、ObjectKey 生成策略（object_key.go 增强）

### 2.1 增强的生成器接口

```go
package storager

import (
    "context"
    "fmt"
    "strings"
    "time"
    "github.com/gogf/gf/v2/os/gtime"
)

// ObjectKeyGenerator 对象键生成器接口
type ObjectKeyGenerator interface {
    // Generate 生成对象键
    Generate(ctx context.Context, params *GenerateParams) string
}

// GenerateParams 生成参数
type GenerateParams struct {
    BasePath string            // 基础路径（如 "uploads/"）
    Hash     string            // 文件hash（MD5）
    Ext      string            // 文件扩展名（如 ".jpg"）
    Metadata map[string]string // 业务元数据（可选）
}

// 便捷函数：从元数据获取值
func (p *GenerateParams) GetMetadata(key string, defaultValue ...string) string {
    if v, ok := p.Metadata[key]; ok {
        return v
    }
    if len(defaultValue) > 0 {
        return defaultValue[0]
    }
    return ""
}
```

### 2.2 内置生成器

```go
// DefaultObjectKeyGenerator 默认生成器
// 格式：basePath + hash + ext
// 例如：uploads/abc123.jpg
type DefaultObjectKeyGenerator struct{}

func (g *DefaultObjectKeyGenerator) Generate(ctx context.Context, params *GenerateParams) string {
    basePath := strings.TrimSuffix(params.BasePath, "/")
    if basePath != "" {
        basePath += "/"
    }
    return basePath + params.Hash + params.Ext
}

// DateObjectKeyGenerator 按日期分类生成器
// 格式：basePath + YYYY/MM/DD/ + hash + ext
// 例如：uploads/2024/02/12/abc123.jpg
type DateObjectKeyGenerator struct{}

func (g *DateObjectKeyGenerator) Generate(ctx context.Context, params *GenerateParams) string {
    basePath := strings.TrimSuffix(params.BasePath, "/")
    if basePath != "" {
        basePath += "/"
    }
    now := gtime.Now()
    return fmt.Sprintf("%s%d/%02d/%02d/%s%s", 
        basePath, now.Year(), now.Month(), now.Day(), params.Hash, params.Ext)
}

// HashPrefixObjectKeyGenerator 按hash前缀分类生成器
// 格式：basePath + hash[0:2]/ + hash[2:4]/ + hash + ext
// 例如：uploads/ab/c1/abc123.jpg（避免单目录文件过多）
type HashPrefixObjectKeyGenerator struct{}

func (g *HashPrefixObjectKeyGenerator) Generate(ctx context.Context, params *GenerateParams) string {
    basePath := strings.TrimSuffix(params.BasePath, "/")
    if basePath != "" {
        basePath += "/"
    }
    
    hash := params.Hash
    if len(hash) >= 4 {
        return fmt.Sprintf("%s%s/%s/%s%s", 
            basePath, hash[0:2], hash[2:4], hash, params.Ext)
    }
    return basePath + hash + params.Ext
}

// BusinessCategoryGenerator 业务分类生成器
// 格式：basePath + category/ + YYYY/MM/ + hash + ext
// 例如：uploads/avatar/2024/02/abc123.jpg
type BusinessCategoryGenerator struct{}

func (g *BusinessCategoryGenerator) Generate(ctx context.Context, params *GenerateParams) string {
    basePath := strings.TrimSuffix(params.BasePath, "/")
    if basePath != "" {
        basePath += "/"
    }
    
    // 从元数据获取分类
    category := params.GetMetadata("category", "default")
    now := gtime.Now()
    
    return fmt.Sprintf("%s%s/%d/%02d/%s%s", 
        basePath, category, now.Year(), now.Month(), params.Hash, params.Ext)
}

// UserIdGenerator 按用户ID分类生成器
// 格式：basePath + userId/ + hash + ext
// 例如：uploads/user_123/abc123.jpg
type UserIdGenerator struct{}

func (g *UserIdGenerator) Generate(ctx context.Context, params *GenerateParams) string {
    basePath := strings.TrimSuffix(params.BasePath, "/")
    if basePath != "" {
        basePath += "/"
    }
    
    userId := params.GetMetadata("userId", "anonymous")
    return fmt.Sprintf("%s%s/%s%s", basePath, userId, params.Hash, params.Ext)
}
```

### 2.3 使用示例

```go
// 示例1：默认生成器
generator := &storager.DefaultObjectKeyGenerator{}
objectKey := generator.Generate(ctx, &storager.GenerateParams{
    BasePath: "uploads/",
    Hash:     "abc123",
    Ext:      ".jpg",
})
// 结果：uploads/abc123.jpg

// 示例2：日期生成器
generator := &storager.DateObjectKeyGenerator{}
objectKey := generator.Generate(ctx, &storager.GenerateParams{
    BasePath: "uploads/",
    Hash:     "abc123",
    Ext:      ".jpg",
})
// 结果：uploads/2024/02/12/abc123.jpg

// 示例3：业务分类生成器
generator := &storager.BusinessCategoryGenerator{}
objectKey := generator.Generate(ctx, &storager.GenerateParams{
    BasePath: "uploads/",
    Hash:     "abc123",
    Ext:      ".jpg",
    Metadata: map[string]string{
        "category": "avatar",
    },
})
// 结果：uploads/avatar/2024/02/abc123.jpg

// 示例4：用户ID生成器
generator := &storager.UserIdGenerator{}
objectKey := generator.Generate(ctx, &storager.GenerateParams{
    BasePath: "uploads/",
    Hash:     "abc123",
    Ext:      ".jpg",
    Metadata: map[string]string{
        "userId": "user_123",
    },
})
// 结果：uploads/user_123/abc123.jpg
```

### 2.4 自定义生成器

```go
// 自定义生成器：按订单ID分类
type OrderIdGenerator struct{}

func (g *OrderIdGenerator) Generate(ctx context.Context, params *storager.GenerateParams) string {
    basePath := strings.TrimSuffix(params.BasePath, "/")
    if basePath != "" {
        basePath += "/"
    }
    
    orderId := params.GetMetadata("orderId", "unknown")
    docType := params.GetMetadata("docType", "attachment")
    
    return fmt.Sprintf("%s%s/%s/%s%s", 
        basePath, orderId, docType, params.Hash, params.Ext)
}

// 使用
generator := &OrderIdGenerator{}
objectKey := generator.Generate(ctx, &storager.GenerateParams{
    BasePath: "orders/",
    Hash:     "abc123",
    Ext:      ".pdf",
    Metadata: map[string]string{
        "orderId": "ORDER_20240212_001",
        "docType": "invoice",
    },
})
// 结果：orders/ORDER_20240212_001/invoice/abc123.pdf
```

## 三、便捷函数（storage.go 精简）

### 3.1 保留的工具函数

```go
// GenObjectKey 生成对象键（使用默认生成器）
func GenObjectKey(basePath, hash, ext string) string {
    generator := &DefaultObjectKeyGenerator{}
    return generator.Generate(context.Background(), &GenerateParams{
        BasePath: basePath,
        Hash:     hash,
        Ext:      ext,
    })
}

// GenObjectKeyWith 使用指定生成器生成对象键
func GenObjectKeyWith(ctx context.Context, generator ObjectKeyGenerator, params *GenerateParams) string {
    if generator == nil {
        generator = &DefaultObjectKeyGenerator{}
    }
    return generator.Generate(ctx, params)
}
```

### 3.2 废弃的业务函数（标记但保留）

```go
// Deprecated: 业务逻辑应在 logic/file 中实现，此函数将在 v2.0 移除
func CalcFileMd5(file *ghttp.UploadFile) (string, error) {
    g.Log().Warning(context.Background(), "CalcFileMd5 已废弃，请在业务层实现")
    // ... 保留原实现
}

// Deprecated: 业务逻辑应在 logic/file 中实现，此函数将在 v2.0 移除
func ValidateFileMeta(ctx context.Context, typ string, meta *FileMeta) error {
    g.Log().Warning(ctx, "ValidateFileMeta 已废弃，请在业务层实现")
    // ... 保留原实现
}

// Deprecated: 业务逻辑应在 logic/file 中实现，此函数将在 v2.0 移除
func HasFile(ctx context.Context, md5 string) (*entity.SysFile, error) {
    g.Log().Warning(ctx, "HasFile 已废弃，请在业务层实现")
    // ... 保留原实现
}

// Deprecated: 业务逻辑应在 logic/file 中实现，此函数将在 v2.0 移除
func SaveFileRecord(ctx context.Context, meta *FileMeta, objectKey, driver string) (*entity.SysFile, error) {
    g.Log().Warning(ctx, "SaveFileRecord 已废弃，请在业务层实现")
    // ... 保留原实现
}
```

---

**下一步：** 查看 `DRIVER_IMPLEMENTATION.md` 了解驱动实现细节

