# 迁移指南

## 一、迁移概述

### 1.1 迁移目标

将现有的 storager 库从"业务+存储混合"模式迁移到"纯存储驱动"模式。

### 1.2 迁移原则

1. **渐进式迁移**：先新增，后优化，最后移除
2. **保持兼容**：旧代码继续工作，逐步迁移
3. **充分测试**：每个阶段都要测试
4. **文档同步**：及时更新文档

### 1.3 迁移时间表

| 阶段 | 时间 | 内容 |
|------|------|------|
| 阶段1 | 第1-2天 | 基础重构（新增文件） |
| 阶段2 | 第3-4天 | 功能增强 |
| 阶段3 | 第5-6天 | 业务层迁移 |
| 阶段4 | 第7天 | 测试和优化 |

## 二、阶段1：基础重构（第1-2天）

### 2.1 创建 manager.go

**文件位置：** `internal/library/storager/manager.go`

**内容：** 参考 `API_DESIGN_PART1.md` 第一章

**要点：**
- 实现驱动缓存
- 提供 `GetDriver()` 方法
- 支持自定义驱动注册

**测试：**
```go
// 测试驱动缓存
driver1, _ := storager.GetDriver(ctx, "oss")
driver2, _ := storager.GetDriver(ctx, "oss")
// driver1 和 driver2 应该是同一个实例
```

### 2.2 创建 capabilities.go

**文件位置：** `internal/library/storager/capabilities.go`

**内容：** 参考 `API_DESIGN_PART1.md` 第二章

**要点：**
- 定义 `DriverCapabilities` 接口
- 实现各驱动的能力声明

**修改各驱动：**
```go
// storage_oss.go
type OssDriver struct {
    config *model.StorageConfig
    client *oss.Client
    bucket *oss.Bucket
    caps   DriverCapabilities  // 新增
}

func NewOssDriver(ctx context.Context, cfg *model.StorageConfig) (*OssDriver, error) {
    // ... 创建客户端
    return &OssDriver{
        config: cfg,
        client: client,
        bucket: bucket,
        caps:   NewOssCapabilities(),  // 新增
    }, nil
}

func (d *OssDriver) Capabilities() DriverCapabilities {
    return d.caps
}
```

### 2.3 优化流式上传

**修改文件：** 所有 `storage_*.go`

**要点：**
- 避免 `io.ReadAll`
- 使用 `io.Copy` 流式处理

**示例：**
```go
// storage_local.go - 修改前
func (d *LocalDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (string, error) {
    data, err := io.ReadAll(reader)  // ❌ 内存问题
    gfile.PutBytes(fullPath, data)
    // ...
}

// storage_local.go - 修改后
func (d *LocalDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (string, error) {
    file, err := os.Create(fullPath)
    defer file.Close()
    io.Copy(file, reader)  // ✅ 流式写入
    // ...
}
```

### 2.4 修改 driver.go

**添加方法：**
```go
type StorageDriver interface {
    // ... 现有方法
    
    // 新增：能力声明
    Capabilities() DriverCapabilities
    
    // 新增：流式上传（可选实现）
    PutObjectStream(ctx context.Context, reader io.ReaderAt, size int64, opts ...PutOption) (objectKey string, err error)
}
```

### 2.5 测试阶段1

**测试清单：**
- [ ] 驱动缓存正常工作
- [ ] 能力声明返回正确
- [ ] 流式上传不再使用 `io.ReadAll`
- [ ] 现有功能不受影响

## 三、阶段2：功能增强（第3-4天）

### 3.1 增强 object_key.go

**修改文件：** `internal/library/storager/object_key.go`

**内容：** 参考 `API_DESIGN_PART2.md` 第二章

**要点：**
- 修改 `ObjectKeyGenerator` 接口，支持 `context` 和 `GenerateParams`
- 添加新的生成器（BusinessCategoryGenerator、UserIdGenerator）

**迁移现有生成器：**
```go
// 旧接口
type ObjectKeyGenerator interface {
    Generate(basePath, hash, ext string) string
}

// 新接口
type ObjectKeyGenerator interface {
    Generate(ctx context.Context, params *GenerateParams) string
}

// 适配器（保持兼容）
type LegacyGeneratorAdapter struct {
    old OldObjectKeyGenerator
}

func (a *LegacyGeneratorAdapter) Generate(ctx context.Context, params *GenerateParams) string {
    return a.old.Generate(params.BasePath, params.Hash, params.Ext)
}
```

### 3.2 完善缩略图逻辑

**修改文件：** 所有 `storage_*.go`

**内容：** 参考 `DRIVER_IMPLEMENTATION.md` 第三章

**要点：**
- 原生支持的驱动：返回处理参数 URL
- 不支持的驱动：返回项目 API 地址

**示例：**
```go
// storage_local.go
func (d *LocalDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
    // 返回项目 API
    return fmt.Sprintf("/api/thumbnail?key=%s&w=%d&h=%d", 
        url.QueryEscape(objectKey), width, height), nil
}

// storage_oss.go
func (d *OssDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (string, error) {
    // 返回处理参数 URL
    baseURL := d.config.OssBucketURL + "/" + objectKey
    process := fmt.Sprintf("?x-oss-process=image/resize,w_%d,h_%d", width, height)
    
    // 如果是私有访问，需要签名
    if options.AccessType == "private" {
        return d.bucket.SignURL(objectKey+process, oss.HTTPGet, options.ExpireSeconds)
    }
    
    return baseURL + process, nil
}
```

### 3.3 创建 errors.go

**文件位置：** `internal/library/storager/errors.go`

**内容：**
```go
package storager

import "github.com/gogf/gf/v2/errors/gcode"

// 错误码定义
var (
    ErrDriverNotFound          = gcode.New(50001, "驱动不存在", nil)
    ErrDriverNotSupported      = gcode.New(50002, "不支持的驱动类型", nil)
    ErrStreamUploadNotSupported = gcode.New(50003, "驱动不支持流式上传", nil)
    ErrObjectNotFound          = gcode.New(50004, "文件对象不存在", nil)
    ErrMultipartNotFound       = gcode.New(50005, "分片上传进度不存在", nil)
    ErrConfigInvalid           = gcode.New(50006, "配置无效", nil)
)
```

### 3.4 测试阶段2

**测试清单：**
- [ ] ObjectKey 生成支持元数据
- [ ] 缩略图 URL 返回正确
- [ ] 错误处理统一
- [ ] 现有功能不受影响

## 四、阶段3：业务层迁移（第5-6天）

### 4.1 创建新的 logic/file

**文件位置：** `internal/logic/file/file.go`

**内容：** 参考 `BUSINESS_LAYER.md`

**要点：**
- 实现文件验证
- 实现 MD5 计算
- 实现秒传检查
- 调用 storager 上传
- 保存数据库记录

### 4.2 迁移现有业务代码

**步骤：**

1. **识别业务代码**
   - 查找所有调用 `storager.CalcFileMd5()` 的地方
   - 查找所有调用 `storager.ValidateFileMeta()` 的地方
   - 查找所有调用 `storager.SaveFileRecord()` 的地方

2. **迁移到 logic/file**
   ```go
   // 旧代码（controller 中）
   md5, _ := storager.CalcFileMd5(file)
   err := storager.ValidateFileMeta(ctx, "image", meta)
   objectKey, _ := storager.PutObject(ctx, reader, "oss", opts...)
   record, _ := storager.SaveFileRecord(ctx, meta, objectKey, "oss")
   
   // 新代码（controller 中）
   record, err := service.File().Upload(ctx, file, "image")
   ```

3. **逐个文件迁移**
   - 先迁移简单的上传功能
   - 再迁移复杂的分片上传
   - 最后迁移特殊场景

### 4.3 实现缩略图 API

**文件位置：** `internal/controller/file/file.go`

**内容：** 参考 `BUSINESS_LAYER.md` 第四章

**要点：**
- 查询文件记录
- 判断驱动能力
- 原生支持：下载后返回
- 不支持：生成后返回

### 4.4 测试阶段3

**测试清单：**
- [ ] 普通上传功能正常
- [ ] 分片上传功能正常
- [ ] 秒传功能正常
- [ ] 缩略图功能正常
- [ ] 数据库记录正确

## 五、阶段4：清理和优化（第7天）

### 5.1 标记废弃函数

**修改文件：** `internal/library/storager/storage.go`

**添加废弃标记：**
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

### 5.2 更新 README.md

**文件位置：** `internal/library/storager/README.md`

**内容：**
```markdown
# Storager - 存储驱动库

## 简介

Storager 是一个纯粹的存储驱动层，只负责文件的 IO 操作，不涉及业务逻辑。

## 核心特性

- ✅ 多驱动支持（Local、OSS、COS、QiNiu、UCloud、Minio）
- ✅ 驱动实例缓存
- ✅ 统一接口（屏蔽厂商差异）
- ✅ 流式上传（避免内存问题）
- ✅ 分片上传（支持大文件）
- ✅ 缩略图 URL（原生支持或项目 API）
- ✅ ObjectKey 生成策略（可扩展）

## 快速开始

### 1. 获取驱动

\`\`\`go
// 获取默认驱动
driver, err := storager.GetDefaultDriver(ctx)

// 获取指定驱动
driver, err := storager.GetDriver(ctx, "oss")
\`\`\`

### 2. 上传文件

\`\`\`go
file, _ := os.Open("avatar.jpg")
defer file.Close()

objectKey, err := driver.PutObject(ctx, file,
    storager.WithObjectKey("uploads/avatar_123.jpg"),
    storager.WithSize(1024),
    storager.WithContentType("image/jpeg"),
)
\`\`\`

### 3. 获取 URL

\`\`\`go
url, err := driver.GetObjectURL(ctx, objectKey)
\`\`\`

## 详细文档

- [重构方案](docs/REFACTOR_PLAN.md)
- [API 设计 Part1](docs/API_DESIGN_PART1.md)
- [API 设计 Part2](docs/API_DESIGN_PART2.md)
- [驱动实现指南](docs/DRIVER_IMPLEMENTATION.md)
- [业务层使用指南](docs/BUSINESS_LAYER.md)
- [迁移指南](docs/MIGRATION_GUIDE.md)

## 注意事项

⚠️ **业务逻辑应在 logic/file 中实现**

以下函数已废弃，将在 v2.0 移除：
- `CalcFileMd5()` - 请在业务层实现
- `ValidateFileMeta()` - 请在业务层实现
- `HasFile()` - 请在业务层实现
- `SaveFileRecord()` - 请在业务层实现

请参考 [业务层使用指南](docs/BUSINESS_LAYER.md) 了解如何正确使用。
```

### 5.3 补充单元测试

**创建测试文件：**
- `manager_test.go` - 测试驱动管理
- `capabilities_test.go` - 测试能力声明
- `object_key_test.go` - 测试 ObjectKey 生成
- `storage_local_test.go` - 测试本地驱动（已存在，需更新）

**示例：**
```go
// manager_test.go
func TestDriverCache(t *testing.T) {
    ctx := context.Background()
    
    // 第一次获取
    driver1, err := storager.GetDriver(ctx, "oss")
    assert.Nil(t, err)
    assert.NotNil(t, driver1)
    
    // 第二次获取（应该从缓存）
    driver2, err := storager.GetDriver(ctx, "oss")
    assert.Nil(t, err)
    assert.NotNil(t, driver2)
    
    // 应该是同一个实例
    assert.Equal(t, fmt.Sprintf("%p", driver1), fmt.Sprintf("%p", driver2))
}
```

### 5.4 性能测试

**测试项目：**
1. 驱动实例创建次数
2. 大文件上传内存占用
3. 接口响应时间

**基准测试：**
```go
// benchmark_test.go
func BenchmarkGetDriver(b *testing.B) {
    ctx := context.Background()
    for i := 0; i < b.N; i++ {
        storager.GetDriver(ctx, "oss")
    }
}

func BenchmarkPutObject(b *testing.B) {
    ctx := context.Background()
    driver, _ := storager.GetDriver(ctx, "local")
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        reader := strings.NewReader("test content")
        driver.PutObject(ctx, reader,
            storager.WithObjectKey(fmt.Sprintf("test_%d.txt", i)),
            storager.WithSize(12),
        )
    }
}
```

## 六、验收标准

### 6.1 功能验收

- [ ] 驱动实例缓存正常工作
- [ ] 流式上传不再使用 `io.ReadAll`
- [ ] 分片上传接口统一
- [ ] 缩略图 URL 返回正确
- [ ] ObjectKey 生成支持元数据
- [ ] 能力声明接口完整
- [ ] 业务层迁移完成
- [ ] 废弃函数已标记

### 6.2 性能验收

- [ ] 驱动实例创建次数减少 90%+
- [ ] 大文件上传内存占用降低 80%+
- [ ] 接口响应时间无明显增加

### 6.3 代码质量验收

- [ ] 单元测试覆盖率 > 80%
- [ ] 无 linter 错误
- [ ] 代码注释完整
- [ ] 文档齐全

### 6.4 业务验收

- [ ] 现有功能不受影响
- [ ] 新功能正常工作
- [ ] 无性能回退
- [ ] 无安全问题

## 七、回滚方案

### 7.1 回滚触发条件

- 发现严重 bug
- 性能严重下降
- 业务功能异常

### 7.2 回滚步骤

1. **停止新代码部署**
2. **切换到旧代码分支**
3. **恢复数据库（如有必要）**
4. **验证功能正常**
5. **分析问题原因**

### 7.3 回滚预防

- 充分测试
- 灰度发布
- 监控告警
- 快速响应

## 八、常见问题

### Q1: 为什么要迁移？

**A:** 现有架构混合了业务逻辑和存储逻辑，导致：
- 职责不清晰
- 难以扩展
- 测试困难
- 代码重复

### Q2: 迁移会影响现有功能吗？

**A:** 不会。迁移采用渐进式策略，保持向后兼容。旧代码继续工作，逐步迁移到新 API。

### Q3: 迁移需要多长时间？

**A:** 预计 7 天完成：
- 基础重构：2 天
- 功能增强：2 天
- 业务迁移：2 天
- 测试优化：1 天

### Q4: 如何处理废弃函数？

**A:** 废弃函数会保留一段时间（1-2 个版本），并添加废弃标记和警告日志。业务层有足够时间迁移。

### Q5: 如何扩展新驱动？

**A:** 实现 `StorageDriver` 接口，然后通过 `RegisterDriver()` 注册即可。参考 [驱动实现指南](docs/DRIVER_IMPLEMENTATION.md)。

---

**完成迁移后，请更新本文档的完成状态！**

