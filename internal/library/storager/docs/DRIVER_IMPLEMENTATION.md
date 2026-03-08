# 驱动实现指南

## 一、驱动结构优化

### 1.1 配置注入模式

**当前问题：**
```go
// 每次都查询配置
func (d *OssDriver) getBucket(ctx context.Context) (*oss.Bucket, *model.StorageConfig, error) {
    cfg, err := config.GetStorage(ctx)  // 重复查询
    // ...
}
```

**优化后：**
```go
// OssDriver 驱动结构
type OssDriver struct {
    config *model.StorageConfig
    client *oss.Client
    bucket *oss.Bucket
    caps   DriverCapabilities
}

// NewOssDriver 创建 OSS 驱动实例（由 manager 调用）
func NewOssDriver(ctx context.Context, cfg *model.StorageConfig) (*OssDriver, error) {
    // 创建客户端
    client, err := oss.New(cfg.OssEndpoint, cfg.OssSecretId, cfg.OssSecretKey)
    if err != nil {
        return nil, err
    }
    
    // 获取 Bucket
    bucket, err := client.Bucket(cfg.OssBucket)
    if err != nil {
        return nil, err
    }
    
    return &OssDriver{
        config: cfg,
        client: client,
        bucket: bucket,
        caps:   NewOssCapabilities(),
    }, nil
}

// Capabilities 实现能力声明
func (d *OssDriver) Capabilities() DriverCapabilities {
    return d.caps
}
```

### 1.2 各驱动结构定义

```go
// LocalDriver
type LocalDriver struct {
    config *model.StorageConfig
    caps   DriverCapabilities
}

func NewLocalDriver(ctx context.Context, cfg *model.StorageConfig) (*LocalDriver, error) {
    return &LocalDriver{
        config: cfg,
        caps:   NewLocalCapabilities(),
    }, nil
}

// CosDriver
type CosDriver struct {
    config *model.StorageConfig
    client *cos.Client
    caps   DriverCapabilities
}

func NewCosDriver(ctx context.Context, cfg *model.StorageConfig) (*CosDriver, error) {
    URL, _ := url.Parse(cfg.CosBucketURL)
    client := cos.NewClient(&cos.BaseURL{BucketURL: URL}, &http.Client{
        Transport: &cos.AuthorizationTransport{
            SecretID:  cfg.CosSecretId,
            SecretKey: cfg.CosSecretKey,
        },
    })
    
    return &CosDriver{
        config: cfg,
        client: client,
        caps:   NewCosCapabilities(),
    }, nil
}

// QiNiuDriver
type QiNiuDriver struct {
    config        *model.StorageConfig
    mac           *qbox.Mac
    storageConfig *storage.Config
    caps          DriverCapabilities
}

func NewQiNiuDriver(ctx context.Context, cfg *model.StorageConfig) (*QiNiuDriver, error) {
    mac := qbox.NewMac(cfg.QiNiuAccessKey, cfg.QiNiuSecretKey)
    
    // 获取存储配置
    storageConfig := &storage.Config{
        UseHTTPS:      true,
        UseCdnDomains: false,
    }
    region, err := storage.GetRegion(cfg.QiNiuAccessKey, cfg.QiNiuBucket)
    if err != nil {
        return nil, err
    }
    storageConfig.Region = region
    
    return &QiNiuDriver{
        config:        cfg,
        mac:           mac,
        storageConfig: storageConfig,
        caps:          NewQiNiuCapabilities(),
    }, nil
}

// UCloudDriver
type UCloudDriver struct {
    config *model.StorageConfig
    client *upload.UFileRequest
    caps   DriverCapabilities
}

func NewUCloudDriver(ctx context.Context, cfg *model.StorageConfig) (*UCloudDriver, error) {
    client, err := upload.NewFileRequest(&upload.Config{
        PublicKey:       cfg.UCloudPublicKey,
        PrivateKey:      cfg.UCloudPrivateKey,
        BucketHost:      cfg.UCloudBucketHost,
        BucketName:      cfg.UCloudBucketName,
        FileHost:        cfg.UCloudFileHost,
        Endpoint:        cfg.UCloudEndpoint,
        VerifyUploadMD5: false,
    }, nil)
    if err != nil {
        return nil, err
    }
    
    return &UCloudDriver{
        config: cfg,
        client: client,
        caps:   NewUCloudCapabilities(),
    }, nil
}

// MinioDriver
type MinioDriver struct {
    config *model.StorageConfig
    client *minio.Client
    caps   DriverCapabilities
}

func NewMinioDriver(ctx context.Context, cfg *model.StorageConfig) (*MinioDriver, error) {
    client, err := minio.New(cfg.MinioEndpoint, &minio.Options{
        Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
        Secure: cfg.MinioUseSSL == 1,
    })
    if err != nil {
        return nil, err
    }
    
    return &MinioDriver{
        config: cfg,
        client: client,
        caps:   NewMinioCapabilities(),
    }, nil
}
```

## 二、流式上传优化

### 2.1 避免 io.ReadAll

**错误示例：**
```go
// ❌ 会导致大文件内存问题
func (d *LocalDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (string, error) {
    data, err := io.ReadAll(reader)  // 全部读入内存
    if err != nil {
        return "", err
    }
    gfile.PutBytes(fullPath, data)
    return objectKey, nil
}
```

**正确示例：**
```go
// ✅ 流式写入
func (d *LocalDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (string, error) {
    options := ApplyPutOptions(opts...)
    objectKey := options.ObjectKey
    
    // 获取完整路径
    sp := g.Cfg().MustGet(ctx, "server.serverRoot")
    fullPath := strings.Trim(sp.String(), "/") + "/" + objectKey
    
    // 确保目录存在
    dir := filepath.Dir(fullPath)
    if !gfile.Exists(dir) {
        if err := gfile.Mkdir(dir); err != nil {
            return "", err
        }
    }
    
    // 创建文件
    file, err := os.Create(fullPath)
    if err != nil {
        return "", err
    }
    defer file.Close()
    
    // 流式写入
    _, err = io.Copy(file, reader)
    if err != nil {
        return "", err
    }
    
    return objectKey, nil
}
```

### 2.2 PutObjectStream 实现

```go
// PutObjectStream 流式上传（支持 io.ReaderAt）
func (d *LocalDriver) PutObjectStream(ctx context.Context, reader io.ReaderAt, size int64, opts ...PutOption) (string, error) {
    options := ApplyPutOptions(opts...)
    objectKey := options.ObjectKey
    
    // 获取完整路径
    sp := g.Cfg().MustGet(ctx, "server.serverRoot")
    fullPath := strings.Trim(sp.String(), "/") + "/" + objectKey
    
    // 确保目录存在
    dir := filepath.Dir(fullPath)
    if !gfile.Exists(dir) {
        if err := gfile.Mkdir(dir); err != nil {
            return "", err
        }
    }
    
    // 创建文件
    file, err := os.Create(fullPath)
    if err != nil {
        return "", err
    }
    defer file.Close()
    
    // 使用 io.SectionReader 包装 io.ReaderAt
    sectionReader := io.NewSectionReader(reader, 0, size)
    
    // 流式写入
    _, err = io.Copy(file, sectionReader)
    if err != nil {
        return "", err
    }
    
    return objectKey, nil
}

// OSS 驱动的流式上传
func (d *OssDriver) PutObjectStream(ctx context.Context, reader io.ReaderAt, size int64, opts ...PutOption) (string, error) {
    options := ApplyPutOptions(opts...)
    
    // OSS SDK 支持 io.Reader，使用 SectionReader 包装
    sectionReader := io.NewSectionReader(reader, 0, size)
    
    // 构建 OSS 选项
    ossOpts := make([]oss.Option, 0)
    if options.ContentType != "" {
        ossOpts = append(ossOpts, oss.ContentType(options.ContentType))
    }
    
    // 上传
    err := d.bucket.PutObject(options.ObjectKey, sectionReader, ossOpts...)
    if err != nil {
        return "", err
    }
    
    return options.ObjectKey, nil
}
```

## 三、缩略图 URL 返回策略

### 3.1 原生支持的驱动

```go
// OssDriver - 原生支持
func (d *OssDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
    options := ApplyGetURLOptions(opts...)
    
    baseURL := d.config.OssBucketURL + "/" + objectKey
    
    // 构建处理参数
    var process string
    if width > 0 && height > 0 {
        process = fmt.Sprintf("?x-oss-process=image/resize,m_fill,w_%d,h_%d", width, height)
    } else if width > 0 {
        process = fmt.Sprintf("?x-oss-process=image/resize,w_%d", width)
    } else if height > 0 {
        process = fmt.Sprintf("?x-oss-process=image/resize,h_%d", height)
    }
    
    url := baseURL + process
    
    // 如果是私有访问，需要签名
    if options.AccessType == consts.FileAccessPrivate {
        signedURL, err := d.bucket.SignURL(objectKey+process, oss.HTTPGet, options.ExpireSeconds)
        if err != nil {
            return "", err
        }
        return signedURL, nil
    }
    
    return url, nil
}

// CosDriver - 原生支持
func (d *CosDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
    options := ApplyGetURLOptions(opts...)
    
    baseURL := d.config.CosBucketURL + "/" + objectKey
    
    // 构建处理参数
    var process string
    if width > 0 && height > 0 {
        process = fmt.Sprintf("?imageMogr2/thumbnail/%dx%d", width, height)
    } else if width > 0 {
        process = fmt.Sprintf("?imageMogr2/thumbnail/%dx", width)
    } else if height > 0 {
        process = fmt.Sprintf("?imageMogr2/thumbnail/x%d", height)
    }
    
    url := baseURL + process
    
    // 如果是私有访问，需要签名
    if options.AccessType == consts.FileAccessPrivate {
        presignedURL, err := d.client.Object.GetPresignedURL(ctx, http.MethodGet, objectKey+process,
            d.config.CosSecretId, d.config.CosSecretKey, 
            time.Duration(options.ExpireSeconds)*time.Second, nil)
        if err != nil {
            return "", err
        }
        return presignedURL.String(), nil
    }
    
    return url, nil
}

// QiNiuDriver - 原生支持
func (d *QiNiuDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
    options := ApplyGetURLOptions(opts...)
    
    baseURL := d.config.QiNiuDomain + "/" + objectKey
    
    // 构建处理参数
    var process string
    if width > 0 && height > 0 {
        process = fmt.Sprintf("?imageView2/1/w/%d/h/%d", width, height)
    } else if width > 0 {
        process = fmt.Sprintf("?imageView2/1/w/%d", width)
    } else if height > 0 {
        process = fmt.Sprintf("?imageView2/1/h/%d", height)
    }
    
    url := baseURL + process
    
    // 如果是私有访问，需要签名
    if options.AccessType == consts.FileAccessPrivate {
        deadline := time.Now().Add(time.Duration(options.ExpireSeconds) * time.Second).Unix()
        credentials := auth.New(d.mac.AccessKey, string(d.mac.SecretKey))
        privateURL := storage.MakePrivateURL(credentials, d.config.QiNiuDomain, objectKey+process, deadline)
        return privateURL, nil
    }
    
    return url, nil
}

// UCloudDriver - 原生支持
func (d *UCloudDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
    baseURL := d.config.UCloudEndpoint + "/" + objectKey
    
    // 构建处理参数
    var process string
    if width > 0 && height > 0 {
        process = fmt.Sprintf("?iopcmd=thumbnail&type=6&width=%d&height=%d", width, height)
    } else if width > 0 {
        process = fmt.Sprintf("?iopcmd=thumbnail&type=6&width=%d", width)
    } else if height > 0 {
        process = fmt.Sprintf("?iopcmd=thumbnail&type=6&height=%d", height)
    }
    
    return baseURL + process, nil
}
```

### 3.2 不支持的驱动（返回项目 API）

```go
// LocalDriver - 不支持，返回项目 API
func (d *LocalDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
    // 返回项目缩略图 API 地址
    // 业务层会实现 /api/thumbnail 接口来处理
    return fmt.Sprintf("/api/thumbnail?key=%s&w=%d&h=%d", 
        url.QueryEscape(objectKey), width, height), nil
}

// MinioDriver - 不支持，返回项目 API
func (d *MinioDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
    // 返回项目缩略图 API 地址
    return fmt.Sprintf("/api/thumbnail?key=%s&w=%d&h=%d", 
        url.QueryEscape(objectKey), width, height), nil
}
```

## 四、分片上传实现要点

### 4.1 原生支持的驱动（OSS/COS）

```go
// 已在 API_DESIGN_PART2.md 中详细说明
// 关键点：
// 1. InitiateMultipartUpload: 调用云厂商 SDK 初始化
// 2. UploadPart: 支持分片秒传（检查 MD5）
// 3. CompleteMultipartUpload: 调用云厂商 SDK 完成
// 4. 进度保存到 Redis
```

### 4.2 需要模拟的驱动（Local）

```go
// LocalDriver 分片上传实现
func (d *LocalDriver) UploadPart(ctx context.Context, in *UploadPartInput) (*UploadPartOutput, error) {
    // 1. 获取进度
    progress := in.Progress
    
    // 2. 检查分片秒传
    for _, part := range progress.UploadedParts {
        if part.PartNumber == in.PartNumber && part.MD5 == in.MD5 {
            return &UploadPartOutput{
                NeedUpload: false,
                Progress:   calculateProgress(progress),
                Finished:   len(progress.UploadedParts) == progress.ShardCount,
            }, nil
        }
    }
    
    // 3. 保存分片到临时目录
    sp := g.Cfg().MustGet(ctx, "server.serverRoot")
    tempDir := strings.Trim(sp.String(), "/") + "/" + d.config.LocalPath + "tmp/" + progress.UploadId
    
    if !gfile.Exists(tempDir) {
        gfile.Mkdir(tempDir)
    }
    
    partFile := filepath.Join(tempDir, fmt.Sprintf("part_%d", in.PartNumber))
    file, err := os.Create(partFile)
    if err != nil {
        return nil, err
    }
    defer file.Close()
    
    // 流式写入分片
    _, err = io.Copy(file, in.Reader)
    if err != nil {
        return nil, err
    }
    
    // 4. 更新进度
    progress.UploadedParts = append(progress.UploadedParts, UploadedPartInfo{
        PartNumber: in.PartNumber,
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

// CompleteMultipartUpload 合并分片
func (d *LocalDriver) CompleteMultipartUpload(ctx context.Context, uploadId string) (string, error) {
    // 1. 获取进度
    progress, err := getMultipartProgress(ctx, uploadId)
    if err != nil {
        return "", err
    }
    
    // 2. 合并分片
    sp := g.Cfg().MustGet(ctx, "server.serverRoot")
    tempDir := strings.Trim(sp.String(), "/") + "/" + d.config.LocalPath + "tmp/" + uploadId
    finalPath := strings.Trim(sp.String(), "/") + "/" + progress.ObjectKey
    
    // 确保目标目录存在
    dir := filepath.Dir(finalPath)
    if !gfile.Exists(dir) {
        gfile.Mkdir(dir)
    }
    
    // 创建最终文件
    finalFile, err := os.Create(finalPath)
    if err != nil {
        return "", err
    }
    defer finalFile.Close()
    
    // 按顺序合并分片
    sort.Slice(progress.UploadedParts, func(i, j int) bool {
        return progress.UploadedParts[i].PartNumber < progress.UploadedParts[j].PartNumber
    })
    
    for _, part := range progress.UploadedParts {
        partFile := filepath.Join(tempDir, fmt.Sprintf("part_%d", part.PartNumber))
        partData, err := os.Open(partFile)
        if err != nil {
            return "", err
        }
        
        _, err = io.Copy(finalFile, partData)
        partData.Close()
        if err != nil {
            return "", err
        }
    }
    
    // 3. 删除临时文件
    os.RemoveAll(tempDir)
    
    // 4. 删除进度
    deleteMultipartProgress(ctx, uploadId)
    
    return progress.ObjectKey, nil
}
```

---

**下一步：** 查看 `BUSINESS_LAYER.md` 了解业务层如何使用 storager

