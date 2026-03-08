# Cache 缓存模块使用指南

## 概述

Cache模块提供了灵活的多适配器缓存管理系统，支持同时使用多种缓存引擎，并提供便捷的访问方式。

## 特性

- ✅ **多适配器支持**：同时使用Memory、Redis、File等多种缓存引擎
- ✅ **便捷访问**：无需预先配置，按需创建缓存实例
- ✅ **默认实例**：支持配置默认缓存适配器
- ✅ **自定义扩展**：支持注册自定义适配器
- ✅ **线程安全**：内置并发安全机制

## 支持的适配器

| 适配器 | 说明 | 适用场景 |
|--------|------|----------|
| Memory | 内存缓存 | 单机应用、临时数据 |
| Redis | Redis缓存 | 分布式应用、持久化需求 |
| File | 文件缓存 | 本地持久化、无Redis环境 |

## 基础使用

### 1. 使用默认缓存实例

默认缓存实例根据配置文件 `cache.adapter` 设置：

```go
import (
    "context"
    "iTi-FrameGo/internal/library/cache"
    "time"
)

func UseDefaultCache(ctx context.Context) {
    // 获取默认缓存实例
    c := cache.Instance()
    
    // 设置缓存（永不过期）
    err := c.Set(ctx, "key1", "value1", 0)
    
    // 设置缓存（10分钟后过期）
    err = c.Set(ctx, "key2", "value2", 10*time.Minute)
    
    // 获取缓存
    value, err := c.Get(ctx, "key1")
    if err != nil {
        // 处理错误
    }
    
    // 删除缓存
    _, err = c.Remove(ctx, "key1")
    
    // 检查是否存在
    exists, err := c.Contains(ctx, "key1")
}
```

### 2. 使用指定适配器（无需预先配置）

直接使用指定的适配器，系统会自动创建实例：

```go
func UseSpecificAdapter(ctx context.Context) {
    // 使用内存缓存
    memCache := cache.Get("memory")
    memCache.Set(ctx, "mem_key", "mem_value", 0)
    
    // 使用Redis缓存
    redisCache := cache.Get("redis")
    redisCache.Set(ctx, "redis_key", "redis_value", 0)
    
    // 使用文件缓存
    fileCache := cache.Get("file")
    fileCache.Set(ctx, "file_key", "file_value", 0)
}
```

### 3. 使用便捷方法

提供了更简洁的访问方式：

```go
func UseConvenientMethods(ctx context.Context) {
    // 内存缓存
    cache.Memory().Set(ctx, "key1", "value1", 0)
    
    // Redis缓存
    cache.Redis().Set(ctx, "key2", "value2", 0)
    
    // 文件缓存
    cache.File().Set(ctx, "key3", "value3", 0)
}
```

## 高级用法

### 1. 注册自定义适配器

```go
import (
    "github.com/gogf/gf/v2/os/gcache"
)

func RegisterCustomAdapter(ctx context.Context) {
    // 创建自定义适配器
    customAdapter := gcache.NewAdapterMemory()
    
    // 注册适配器
    customCache := cache.RegisterAdapter("custom", customAdapter)
    
    // 使用自定义适配器
    customCache.Set(ctx, "custom_key", "custom_value", 0)
    
    // 后续可以通过名称访问
    cache.Get("custom").Set(ctx, "another_key", "another_value", 0)
}
```

### 2. 多适配器协同使用

不同的数据使用不同的缓存引擎：

```go
func MultiAdapterUsage(ctx context.Context) {
    // 用户会话数据使用Redis（分布式共享）
    cache.Redis().Set(ctx, "session:user:123", sessionData, 30*time.Minute)
    
    // 临时计算结果使用内存（快速访问）
    cache.Memory().Set(ctx, "calc:result:456", calcResult, 5*time.Minute)
    
    // 配置数据使用文件缓存（持久化）
    cache.File().Set(ctx, "config:app", configData, 0)
}
```

### 3. 缓存管理

```go
func CacheManagement(ctx context.Context) {
    // 清空指定适配器的缓存
    err := cache.Clear(ctx, "memory")
    
    // 获取缓存大小
    size, err := cache.Size(ctx, "redis")
    
    // 清空默认缓存
    err = cache.Clear(ctx)
}
```

## 配置说明

在 `config.yaml` 中配置默认缓存适配器：

```yaml
cache:
  # 默认适配器：memory/redis/file
  adapter: "redis"
  
  # 文件缓存目录（adapter为file时需要）
  fileDir: "./storage/cache"
```

## 实际应用场景

### 场景1：用户会话管理

```go
// 使用Redis存储用户会话（支持分布式）
func SetUserSession(ctx context.Context, userId string, session interface{}) error {
    key := fmt.Sprintf("session:%s", userId)
    return cache.Redis().Set(ctx, key, session, 30*time.Minute)
}

func GetUserSession(ctx context.Context, userId string) (interface{}, error) {
    key := fmt.Sprintf("session:%s", userId)
    return cache.Redis().Get(ctx, key)
}
```

### 场景2：API限流

```go
// 使用内存缓存实现API限流（单机）
func CheckRateLimit(ctx context.Context, ip string) (bool, error) {
    key := fmt.Sprintf("ratelimit:%s", ip)
    
    count, err := cache.Memory().Get(ctx, key)
    if err != nil {
        // 首次访问
        cache.Memory().Set(ctx, key, 1, time.Minute)
        return true, nil
    }
    
    currentCount := count.Int()
    if currentCount >= 100 {
        return false, nil // 超过限制
    }
    
    cache.Memory().Set(ctx, key, currentCount+1, time.Minute)
    return true, nil
}
```

### 场景3：配置缓存

```go
// 使用文件缓存存储配置（持久化）
func CacheConfig(ctx context.Context, key string, config interface{}) error {
    return cache.File().Set(ctx, fmt.Sprintf("config:%s", key), config, 0)
}

func GetCachedConfig(ctx context.Context, key string) (interface{}, error) {
    return cache.File().Get(ctx, fmt.Sprintf("config:%s", key))
}
```

### 场景4：数据库查询缓存

```go
// 使用Redis缓存数据库查询结果
func GetUserWithCache(ctx context.Context, userId string) (*User, error) {
    key := fmt.Sprintf("user:%s", userId)
    
    // 先从缓存获取
    cached, err := cache.Redis().Get(ctx, key)
    if err == nil && !cached.IsNil() {
        var user User
        if err := cached.Scan(&user); err == nil {
            return &user, nil
        }
    }
    
    // 缓存未命中，从数据库查询
    user, err := queryUserFromDB(userId)
    if err != nil {
        return nil, err
    }
    
    // 写入缓存
    cache.Redis().Set(ctx, key, user, 10*time.Minute)
    
    return user, nil
}
```

## API参考

### 核心方法

```go
// 获取默认缓存实例
func Instance() *gcache.Cache

// 获取指定适配器的缓存实例
func Get(adapterName ...string) *gcache.Cache

// 便捷方法
func Memory() *gcache.Cache
func Redis() *gcache.Cache
func File() *gcache.Cache

// 注册自定义适配器
func RegisterAdapter(name string, adapter gcache.Adapter) *gcache.Cache

// 缓存管理
func Clear(ctx context.Context, adapterName ...string) error
func Size(ctx context.Context, adapterName ...string) (int, error)
```

### gcache.Cache 常用方法

```go
// 设置缓存
Set(ctx context.Context, key interface{}, value interface{}, duration time.Duration) error

// 获取缓存
Get(ctx context.Context, key interface{}) (*gvar.Var, error)

// 删除缓存
Remove(ctx context.Context, keys ...interface{}) (value *gvar.Var, err error)

// 检查是否存在
Contains(ctx context.Context, key interface{}) (bool, error)

// 获取或设置
GetOrSet(ctx context.Context, key interface{}, value interface{}, duration time.Duration) (*gvar.Var, error)

// 清空所有缓存
Clear(ctx context.Context) (int, error)

// 获取缓存大小
Size(ctx context.Context) (int, error)
```

## 最佳实践

1. **选择合适的适配器**
   - 单机应用：Memory
   - 分布式应用：Redis
   - 需要持久化但无Redis：File

2. **合理设置过期时间**
   - 会话数据：30分钟
   - 查询结果：5-10分钟
   - 配置数据：永不过期或很长时间

3. **使用命名空间**
   - 使用前缀区分不同类型的缓存
   - 例如：`session:`, `user:`, `config:`

4. **错误处理**
   - 缓存失败不应影响主流程
   - 缓存未命中时从源获取数据

5. **避免缓存穿透**
   - 对不存在的数据也进行缓存（设置空值）
   - 设置较短的过期时间

## 注意事项

1. **内存缓存**：数据存储在进程内存中，重启后丢失
2. **Redis缓存**：需要配置Redis连接
3. **文件缓存**：需要配置文件目录，注意磁盘空间
4. **并发安全**：所有方法都是并发安全的
5. **序列化**：复杂对象会自动序列化/反序列化

## 迁移指南

### 从旧版本迁移

旧版本：
```go
cache.Instance().Set(ctx, "key", "value", 0)
```

新版本（完全兼容）：
```go
// 方式1：继续使用默认实例
cache.Instance().Set(ctx, "key", "value", 0)

// 方式2：使用指定适配器
cache.Redis().Set(ctx, "key", "value", 0)

// 方式3：使用Get方法
cache.Get("redis").Set(ctx, "key", "value", 0)
```

新版本完全向后兼容，无需修改现有代码。
