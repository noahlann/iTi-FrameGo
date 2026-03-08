# 业务层使用指南

## 一、业务层职责划分

### 1.1 logic/file 职责

**logic/file 负责：**
1. 文件验证（大小、类型、扩展名）
2. MD5 计算
3. 秒传检查（查询数据库）
4. 调用 storager 上传
5. 保存文件记录到数据库
6. 返回文件信息给 controller

**storager 负责：**
1. 纯粹的文件 IO 操作
2. 多驱动支持
3. ObjectKey 生成
4. 返回缩略图 URL

## 二、普通文件上传

### 2.1 完整流程示例

```go
// internal/logic/file/file.go

package file

import (
    "context"
    "iTi-FrameGo/internal/dao"
    "iTi-FrameGo/internal/library/storager"
    "iTi-FrameGo/internal/library/token"
    "iTi-FrameGo/internal/model/entity"
    "iTi-FrameGo/utility/hash"
    
    "github.com/gogf/gf/v2/errors/gerror"
    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"
    "github.com/gogf/gf/v2/os/gfile"
    "github.com/gogf/gf/v2/os/gtime"
    "github.com/gogf/gf/v2/util/guid"
)

type sFile struct{}

func New() *sFile {
    return &sFile{}
}

// Upload 上传文件
func (s *sFile) Upload(ctx context.Context, file *ghttp.UploadFile, fileType string) (*entity.SysFile, error) {
    // 1. 计算 MD5
    reader, err := file.Open()
    if err != nil {
        return nil, gerror.Wrap(err, "打开文件失败")
    }
    defer reader.Close()
    
    md5, err := hash.CalcMd5(reader)
    if err != nil {
        return nil, gerror.Wrap(err, "计算MD5失败")
    }
    
    // 2. 秒传检查
    existFile, err := s.checkInstantUpload(ctx, md5)
    if err != nil {
        return nil, err
    }
    if existFile != nil {
        g.Log().Info(ctx, "文件秒传", g.Map{"md5": md5, "fileId": existFile.Id})
        return existFile, nil
    }
    
    // 3. 文件验证
    if err := s.validateFile(ctx, file, fileType); err != nil {
        return nil, err
    }
    
    // 4. 生成 ObjectKey
    ext := gfile.Ext(file.Filename)
    generator := s.getObjectKeyGenerator(ctx, fileType)
    objectKey := generator.Generate(ctx, &storager.GenerateParams{
        BasePath: "uploads/",
        Hash:     md5,
        Ext:      ext,
        Metadata: map[string]string{
            "fileType": fileType,
            "userId":   token.UserId(ctx),
        },
    })
    
    // 5. 调用 storager 上传
    reader2, _ := file.Open()
    defer reader2.Close()
    
    driver, err := storager.GetDefaultDriver(ctx)
    if err != nil {
        return nil, err
    }
    
    _, err = driver.PutObject(ctx, reader2,
        storager.WithObjectKey(objectKey),
        storager.WithSize(file.Size),
        storager.WithContentType(storager.GetFileMimeType(ext)),
    )
    if err != nil {
        return nil, gerror.Wrap(err, "上传文件失败")
    }
    
    // 6. 获取访问 URL
    url, err := driver.GetObjectURL(ctx, objectKey)
    if err != nil {
        url = objectKey // 降级处理
    }
    
    // 7. 保存数据库记录
    record := &entity.SysFile{
        Id:        guid.S(),
        CreatedBy: token.UserId(ctx),
        Driver:    driver.Capabilities().SupportNativeThumbnail() ? "oss" : "local", // 示例
        FileSize:  file.Size,
        FilePath:  objectKey,
        FileKey:   md5 + ext,
        Filename:  file.Filename,
        Kind:      storager.GetFileKind(ext),
        MimeType:  storager.GetFileMimeType(ext),
        Extension: ext,
        FileHash:  md5,
        Url:       url,
        Status:    1,
        CreatedAt: gtime.Now(),
    }
    
    _, err = dao.SysFile.Ctx(ctx).Data(record).Insert()
    if err != nil {
        // 上传成功但保存记录失败，删除已上传的文件
        driver.DeleteObject(ctx, objectKey)
        return nil, gerror.Wrap(err, "保存文件记录失败")
    }
    
    return record, nil
}

// checkInstantUpload 检查秒传
func (s *sFile) checkInstantUpload(ctx context.Context, md5 string) (*entity.SysFile, error) {
    var file *entity.SysFile
    err := dao.SysFile.Ctx(ctx).
        Where(dao.SysFile.Columns().FileHash, md5).
        Where(dao.SysFile.Columns().Status, 1).
        Scan(&file)
    
    if err != nil {
        return nil, gerror.Wrap(err, "查询文件失败")
    }
    
    if file != nil {
        // 更新最后访问时间
        _, _ = dao.SysFile.Ctx(ctx).
            Where(dao.SysFile.Columns().Id, file.Id).
            Data(g.Map{
                dao.SysFile.Columns().UpdatedAt: gtime.Now(),
            }).
            Update()
    }
    
    return file, nil
}

// validateFile 验证文件
func (s *sFile) validateFile(ctx context.Context, file *ghttp.UploadFile, fileType string) error {
    ext := gfile.Ext(file.Filename)
    
    // 根据文件类型验证
    switch fileType {
    case storager.KindImg:
        if !storager.IsImgType(ext) {
            return gerror.New("文件类型必须是图片")
        }
        // 检查大小限制（从配置读取）
        maxSize := int64(10 * 1024 * 1024) // 10MB
        if file.Size > maxSize {
            return gerror.Newf("图片大小不能超过 %dMB", maxSize/(1024*1024))
        }
        
    case storager.KindDoc:
        if !storager.IsDocType(ext) {
            return gerror.New("文件类型必须是文档")
        }
        maxSize := int64(50 * 1024 * 1024) // 50MB
        if file.Size > maxSize {
            return gerror.Newf("文档大小不能超过 %dMB", maxSize/(1024*1024))
        }
        
    case storager.KindVideo:
        if !storager.IsVideoType(ext) {
            return gerror.New("文件类型必须是视频")
        }
        maxSize := int64(500 * 1024 * 1024) // 500MB
        if file.Size > maxSize {
            return gerror.Newf("视频大小不能超过 %dMB", maxSize/(1024*1024))
        }
        
    default:
        // 通用文件验证
        maxSize := int64(100 * 1024 * 1024) // 100MB
        if file.Size > maxSize {
            return gerror.Newf("文件大小不能超过 %dMB", maxSize/(1024*1024))
        }
    }
    
    return nil
}

// getObjectKeyGenerator 获取 ObjectKey 生成器
func (s *sFile) getObjectKeyGenerator(ctx context.Context, fileType string) storager.ObjectKeyGenerator {
    // 根据文件类型选择不同的生成器
    switch fileType {
    case storager.KindImg:
        // 图片按日期分类
        return &storager.DateObjectKeyGenerator{}
    case storager.KindDoc:
        // 文档按业务分类
        return &storager.BusinessCategoryGenerator{}
    default:
        // 默认生成器
        return &storager.DefaultObjectKeyGenerator{}
    }
}
```

## 三、分片上传

### 3.1 初始化分片上传

```go
// InitMultipartUpload 初始化分片上传
func (s *sFile) InitMultipartUpload(ctx context.Context, filename string, size int64, md5 string, totalParts int) (*InitMultipartResult, error) {
    // 1. 秒传检查
    existFile, err := s.checkInstantUpload(ctx, md5)
    if err != nil {
        return nil, err
    }
    if existFile != nil {
        return &InitMultipartResult{
            InstantUpload: true,
            File:          existFile,
        }, nil
    }
    
    // 2. 生成 ObjectKey
    ext := gfile.Ext(filename)
    generator := &storager.DateObjectKeyGenerator{}
    objectKey := generator.Generate(ctx, &storager.GenerateParams{
        BasePath: "uploads/",
        Hash:     md5,
        Ext:      ext,
    })
    
    // 3. 调用 storager 初始化
    driver, err := storager.GetDefaultDriver(ctx)
    if err != nil {
        return nil, err
    }
    
    progress, err := driver.InitiateMultipartUpload(ctx, &storager.InitiateMultipartUploadInput{
        ObjectKey:  objectKey,
        TotalParts: totalParts,
    })
    if err != nil {
        return nil, gerror.Wrap(err, "初始化分片上传失败")
    }
    
    // 4. 返回结果
    return &InitMultipartResult{
        InstantUpload: false,
        UploadId:      progress.UploadId,
        ObjectKey:     objectKey,
        WaitParts:     s.getWaitParts(progress),
    }, nil
}

// getWaitParts 获取等待上传的分片索引
func (s *sFile) getWaitParts(progress *storager.MultipartProgress) []int {
    uploaded := make(map[int]bool)
    for _, part := range progress.UploadedParts {
        uploaded[part.PartNumber] = true
    }
    
    waitParts := make([]int, 0)
    for i := 1; i <= progress.ShardCount; i++ {
        if !uploaded[i] {
            waitParts = append(waitParts, i)
        }
    }
    
    return waitParts
}

type InitMultipartResult struct {
    InstantUpload bool            `json:"instantUpload"` // 是否秒传
    File          *entity.SysFile `json:"file"`          // 秒传时返回
    UploadId      string          `json:"uploadId"`      // 上传ID
    ObjectKey     string          `json:"objectKey"`     // 对象键
    WaitParts     []int           `json:"waitParts"`     // 等待上传的分片
}
```

### 3.2 上传分片

```go
// UploadPart 上传分片
func (s *sFile) UploadPart(ctx context.Context, uploadId string, partNumber int, file *ghttp.UploadFile, partMD5 string) (*UploadPartResult, error) {
    // 1. 打开文件
    reader, err := file.Open()
    if err != nil {
        return nil, gerror.Wrap(err, "打开文件失败")
    }
    defer reader.Close()
    
    // 2. 调用 storager 上传分片
    driver, err := storager.GetDefaultDriver(ctx)
    if err != nil {
        return nil, err
    }
    
    output, err := driver.UploadPart(ctx, &storager.UploadPartInput{
        UploadId:   uploadId,
        PartNumber: partNumber,
        Reader:     reader,
        Size:       file.Size,
        MD5:        partMD5,
    })
    if err != nil {
        return nil, gerror.Wrap(err, "上传分片失败")
    }
    
    // 3. 如果完成，保存文件记录
    var fileRecord *entity.SysFile
    if output.Finished {
        fileRecord, err = s.saveMultipartFileRecord(ctx, uploadId)
        if err != nil {
            return nil, err
        }
    }
    
    return &UploadPartResult{
        NeedUpload: output.NeedUpload,
        Progress:   output.Progress,
        Finished:   output.Finished,
        File:       fileRecord,
    }, nil
}

type UploadPartResult struct {
    NeedUpload bool            `json:"needUpload"` // 是否需要实际上传
    Progress   float64         `json:"progress"`   // 上传进度
    Finished   bool            `json:"finished"`   // 是否完成
    File       *entity.SysFile `json:"file"`       // 完成时返回
}

// saveMultipartFileRecord 保存分片上传的文件记录
func (s *sFile) saveMultipartFileRecord(ctx context.Context, uploadId string) (*entity.SysFile, error) {
    // 1. 获取进度信息
    progress, err := storager.GetMultipartProgress(ctx, uploadId)
    if err != nil {
        return nil, err
    }
    
    // 2. 完成上传
    driver, _ := storager.GetDefaultDriver(ctx)
    objectKey, err := driver.CompleteMultipartUpload(ctx, uploadId)
    if err != nil {
        return nil, gerror.Wrap(err, "完成分片上传失败")
    }
    
    // 3. 获取 URL
    url, _ := driver.GetObjectURL(ctx, objectKey)
    
    // 4. 计算总大小和 MD5
    var totalSize int64
    for _, part := range progress.UploadedParts {
        totalSize += part.Size
    }
    
    // 5. 保存记录
    ext := gfile.Ext(objectKey)
    record := &entity.SysFile{
        Id:        guid.S(),
        CreatedBy: token.UserId(ctx),
        Driver:    "oss", // 从配置获取
        FileSize:  totalSize,
        FilePath:  objectKey,
        FileKey:   progress.UploadId, // 使用 uploadId 作为 fileKey
        Filename:  objectKey,
        Kind:      storager.GetFileKind(ext),
        MimeType:  storager.GetFileMimeType(ext),
        Extension: ext,
        FileHash:  "", // 分片上传可能没有整体 MD5
        Url:       url,
        Status:    1,
        CreatedAt: gtime.Now(),
    }
    
    _, err = dao.SysFile.Ctx(ctx).Data(record).Insert()
    if err != nil {
        return nil, gerror.Wrap(err, "保存文件记录失败")
    }
    
    return record, nil
}
```

## 四、缩略图处理

### 4.1 Controller 实现

```go
// internal/controller/file/file.go

package file

import (
    "context"
    "io"
    "iTi-FrameGo/api/v1"
    "iTi-FrameGo/internal/dao"
    "iTi-FrameGo/internal/library/storager"
    
    "github.com/gogf/gf/v2/errors/gerror"
    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"
)

type cFile struct{}

func New() *cFile {
    return &cFile{}
}

// Thumbnail 获取缩略图
func (c *cFile) Thumbnail(ctx context.Context, req *v1.ThumbnailReq) {
    r := g.RequestFromCtx(ctx)
    
    // 1. 查询文件记录
    var file *entity.SysFile
    err := dao.SysFile.Ctx(ctx).
        Where(dao.SysFile.Columns().FileKey, req.FileKey).
        Scan(&file)
    if err != nil || file == nil {
        r.Response.WriteStatus(404)
        return
    }
    
    // 2. 获取驱动
    driver, err := storager.GetDriver(ctx, file.Driver)
    if err != nil {
        r.Response.WriteStatus(500)
        return
    }
    
    // 3. 判断是否原生支持缩略图
    if driver.Capabilities().SupportNativeThumbnail() {
        // 原生支持：获取处理 URL，下载后流式返回
        c.handleNativeThumbnail(ctx, driver, file, req.Width, req.Height)
    } else {
        // 不支持：下载原图，生成缩略图，流式返回
        c.handleGeneratedThumbnail(ctx, driver, file, req.Width, req.Height)
    }
}

// handleNativeThumbnail 处理原生支持的缩略图
func (c *cFile) handleNativeThumbnail(ctx context.Context, driver storager.StorageDriver, file *entity.SysFile, width, height int) {
    r := g.RequestFromCtx(ctx)
    
    // 1. 获取缩略图 URL（私有访问）
    thumbURL, err := driver.GetThumbnailURL(ctx, file.FilePath, width, height,
        storager.WithAccessType("private"),
        storager.WithExpireSeconds(3600),
    )
    if err != nil {
        r.Response.WriteStatus(500)
        return
    }
    
    // 2. 下载缩略图
    resp, err := g.Client().Get(ctx, thumbURL)
    if err != nil {
        r.Response.WriteStatus(500)
        return
    }
    defer resp.Close()
    
    // 3. 流式返回
    r.Response.Header().Set("Content-Type", file.MimeType)
    r.Response.Header().Set("Content-Disposition", "inline")
    r.Response.Header().Set("Cache-Control", "public, max-age=86400")
    
    io.Copy(r.Response.Writer, resp.Body)
}

// handleGeneratedThumbnail 处理需要生成的缩略图
func (c *cFile) handleGeneratedThumbnail(ctx context.Context, driver storager.StorageDriver, file *entity.SysFile, width, height int) {
    r := g.RequestFromCtx(ctx)
    
    // 1. 下载原图
    content, err := driver.GetObject(ctx, file.FilePath)
    if err != nil {
        r.Response.WriteStatus(500)
        return
    }
    
    // 2. 生成缩略图（使用图像处理库，如 imaging）
    thumbnail, err := generateThumbnail(content, width, height)
    if err != nil {
        r.Response.WriteStatus(500)
        return
    }
    
    // 3. 流式返回
    r.Response.Header().Set("Content-Type", "image/jpeg")
    r.Response.Header().Set("Content-Disposition", "inline")
    r.Response.Header().Set("Cache-Control", "public, max-age=86400")
    
    r.Response.Write(thumbnail)
}

// generateThumbnail 生成缩略图（示例）
func generateThumbnail(content []byte, width, height int) ([]byte, error) {
    // 使用图像处理库生成缩略图
    // 例如：github.com/disintegration/imaging
    // 这里只是示例，实际实现需要引入图像处理库
    return content, nil
}
```

## 五、完整使用流程

### 5.1 普通上传流程

```
Controller (接收请求)
    ↓
Logic/File (业务处理)
    ├─ 计算 MD5
    ├─ 秒传检查（查数据库）
    ├─ 文件验证
    ├─ 生成 ObjectKey
    ├─ 调用 Storager 上传
    ├─ 保存数据库记录
    └─ 返回文件信息
    ↓
Controller (返回响应)
```

### 5.2 分片上传流程

```
1. 初始化
Controller → Logic/File → Storager
    ├─ 秒传检查
    ├─ 生成 ObjectKey
    └─ 初始化分片上传

2. 上传分片（循环）
Controller → Logic/File → Storager
    ├─ 分片秒传检查
    ├─ 上传分片
    └─ 更新进度

3. 完成上传
Controller → Logic/File → Storager
    ├─ 合并分片
    ├─ 保存数据库记录
    └─ 返回文件信息
```

### 5.3 缩略图流程

```
Controller (接收请求)
    ↓
查询文件记录（数据库）
    ↓
获取驱动（Storager）
    ↓
判断是否原生支持
    ├─ 原生支持：
    │   ├─ 获取处理 URL
    │   ├─ 下载图片
    │   └─ 流式返回
    │
    └─ 不支持：
        ├─ 下载原图
        ├─ 生成缩略图
        └─ 流式返回
```

---

**下一步：** 查看 `MIGRATION_GUIDE.md` 了解如何迁移现有代码

