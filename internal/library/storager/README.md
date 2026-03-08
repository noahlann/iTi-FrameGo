# 存储系统重构 - 完全 Options 模式

## 核心设计理念

### 1. 驱动层 Options 模式
```go
// StorageDriver 接口
type StorageDriver interface {
    PutObject(ctx, reader io.Reader, opts ...PutOption) (objectKey string, err error)
    GetObjectURL(ctx, objectKey string, opts ...GetURLOption) (url string, err error)
    // ...
}

// 驱动层选项
type PutOption func(*PutOptions)
type GetURLOption func(*GetURLOptions)
```

### 2. 业务层 Options 模式
```go
// 业务层API
func Upload(ctx, reader io.Reader, filename string, size int64, opts ...UploadOption) (*PutObjectOutput, error)

// 业务层选项
type UploadOption func(*UploadOptions)
```

### 3. 分层清晰
```
业务层 (api.go)
  ↓ 使用 UploadOption
驱动层 (driver.go)
  ↓ 使用 PutOption
具体实现 (storage_local.go, storage_oss.go, ...)
```

---

## 使用示例

### 示例1：基本上传

```go
file, _ := os.Open("avatar.jpg")
defer file.Close()
stat, _ := file.Stat()

// 最简单的用法
output, err := storager.Upload(ctx, file, "avatar.jpg", stat.Size())

println(output.ObjectKey)  // uploads/abc123.jpg
println(output.FileKey)    // abc123.jpg
println(output.URL)        // https://cdn.example.com/uploads/abc123.jpg
```

### 示例2：自定义路径

```go
// 订单发票上传
output, _ := storager.Upload(ctx, file, "invoice.pdf", size,
    storager.WithUploadBasePath("orders/ORDER123/invoices/"),
    storager.WithUploadFileType(storager.KindDoc),
)

// 结果：orders/ORDER123/invoices/abc123.pdf
```

### 示例3：使用不同的生成器

```go
// 按日期分类
output, _ := storager.Upload(ctx, file, "report.xlsx", size,
    storager.WithUploadBasePath("reports/"),
    storager.WithUploadGenerator(&storager.DateObjectKeyGenerator{}),
)

// 结果：reports/2024/02/10/abc123.xlsx
```

### 示例4：按hash前缀分类（避免单目录文件过多）

```go
output, _ := storager.Upload(ctx, file, "photo.jpg", size,
    storager.WithUploadBasePath("photos/"),
    storager.WithUploadGenerator(&storager.HashPrefixObjectKeyGenerator{}),
)

// 结果：photos/ab/c1/abc123.jpg
```

### 示例5：指定存储驱动

```go
// 上传到OSS
output, _ := storager.Upload(ctx, file, "backup.zip", size,
    storager.WithUploadDriver("oss"),
    storager.WithUploadBasePath("backups/"),
)
```

### 示例6：获取URL

```go
// 公开访问
url, _ := storager.GetURL(ctx, objectKey, driver)

// 私有访问（签名URL）
url, _ := storager.GetURL(ctx, objectKey, driver,
    storager.WithAccessType("private"),
    storager.WithExpireSeconds(3600),
)
```

### 示例7：其他操作

```go
// 下载文件
data, _ := storager.Download(ctx, objectKey, driver)

// 删除文件
err := storager.Delete(ctx, objectKey, driver)

// 检查文件是否存在
exists, _ := storager.Exists(ctx, objectKey, driver)

// 获取缩略图URL
thumbURL, _ := storager.GetThumbnailURL(ctx, objectKey, driver, 200, 200)
```

---

## 驱动层实现示例

### LocalDriver 实现

```go
func (d *LocalDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (string, error) {
    // 应用选项
    options := storager.ApplyPutOptions(opts...)
    
    objectKey := options.ObjectKey
    size := options.Size
    
    // 获取完整物理路径
    sp := g.Cfg().MustGet(ctx, "server.serverRoot")
    fullPath := strings.Trim(sp.String(), "/") + "/" + objectKey
    
    // 确保目录存在
    dir := filepath.Dir(fullPath)
    if !gfile.Exists(dir) {
        gfile.Mkdir(dir)
    }
    
    // 保存文件
    data, _ := io.ReadAll(reader)
    gfile.PutBytes(fullPath, data)
    
    return objectKey, nil
}
```

### OssDriver 实现

```go
func (d *OssDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (string, error) {
    // 应用选项
    options := storager.ApplyPutOptions(opts...)
    
    bucket, _, _ := d.getBucket(ctx)
    
    // 上传到OSS
    err := bucket.PutObject(options.ObjectKey, reader,
        oss.ContentType(options.ContentType),
        oss.CacheControl(options.CacheControl),
    )
    
    return options.ObjectKey, err
}
```

---

## 业务场景示例

### 场景1：用户头像上传

```go
func UploadAvatar(ctx context.Context, file io.Reader, userId string, size int64) (string, error) {
    output, err := storager.Upload(ctx, file, "avatar.jpg", size,
        storager.WithUploadBasePath("avatars/"+userId+"/"),
        storager.WithUploadFileType(storager.KindImg),
    )
    if err != nil {
        return "", err
    }
    
    // 更新用户表
    // dao.User.Ctx(ctx).Where("id", userId).Update(g.Map{"avatar": output.URL})
    
    return output.URL, nil
}
```

### 场景2：订单附件上传

```go
func UploadOrderAttachment(ctx context.Context, file io.Reader, orderId, filename string, size int64) error {
    output, err := storager.Upload(ctx, file, filename, size,
        storager.WithUploadBasePath("orders/"+orderId+"/attachments/"),
        storager.WithUploadFileType(storager.KindDoc),
    )
    if err != nil {
        return err
    }
    
    // 保存附件记录
    // dao.OrderAttachment.Ctx(ctx).Insert(g.Map{
    //     "order_id": orderId,
    //     "file_id": output.File.Id,
    //     "url": output.URL,
    // })
    
    return nil
}
```

### 场景3：按日期归档日志

```go
func ArchiveLog(ctx context.Context, logData []byte, date time.Time) error {
    reader := bytes.NewReader(logData)
    filename := fmt.Sprintf("log_%s.txt", date.Format("20060102"))
    
    _, err := storager.Upload(ctx, reader, filename, int64(len(logData)),
        storager.WithUploadBasePath("logs/"),
        storager.WithUploadGenerator(&storager.DateObjectKeyGenerator{}),
    )
    
    return err
}
```

---

## 核心优势

### 1. 真正的 Options 模式
```go
// ✅ 参数独立，reader 不在 options 中
storager.Upload(ctx, reader, filename, size, opts...)

// ❌ 错误示例（reader 在 options 中）
storager.Upload(ctx, &Input{Reader: reader, ...})
```

### 2. 驱动层也支持 Options
```go
// 驱动层可以接收更多选项
driver.PutObject(ctx, reader,
    WithObjectKey("path/file.jpg"),
    WithSize(1024),
    WithContentType("image/jpeg"),
    WithCacheControl("max-age=3600"),
    WithMetadata(map[string]string{"user": "123"}),
)
```

### 3. 业务层灵活控制
```go
// 业务层决定路径、生成策略
storager.Upload(ctx, reader, filename, size,
    WithUploadBasePath("custom/path/"),
    WithUploadGenerator(customGenerator),
)
```

### 4. 分层清晰
- **api.go** - 业务层API（Upload, Download, Delete等）
- **driver.go** - 驱动接口定义和Options
- **storage_*.go** - 具体驱动实现
- **object_key.go** - ObjectKey生成策略
- **model.go** - 数据模型

---

## 对比旧设计

### 旧设计问题
```go
// ❌ reader 在 struct 中，不够清晰
type PutObjectInput struct {
    Reader io.Reader  // 混在一起
    Filename string
    Size int64
    CustomPath string
    // ...
}

// ❌ 不是真正的 Options 模式
PutObject(ctx, &PutObjectInput{...})
```

### 新设计优势
```go
// ✅ reader 独立，参数清晰
Upload(ctx, reader, filename, size, opts...)

// ✅ 真正的 Options 模式
WithUploadBasePath("path/")
WithUploadFileType(KindImg)
WithUploadGenerator(generator)
```

---

## 总结

1. ✅ **驱动层支持 Options** - 根源在驱动，不只是业务层
2. ✅ **Reader 独立** - 不在 options 中
3. ✅ **真正的 Options 模式** - 使用函数式选项
4. ✅ **分层清晰** - 业务层、驱动层职责明确
5. ✅ **易于扩展** - 添加新选项不影响现有代码
6. ✅ **业务控制** - 路径、策略由业务层决定
