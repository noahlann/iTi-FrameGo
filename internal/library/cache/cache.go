package cache

import (
	"context"
	"iTi-FrameGo/internal/library/cache/file"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gfile"
)

// 缓存适配器类型
const (
	AdapterMemory = "memory" // 内存缓存
	AdapterRedis  = "redis"  // Redis缓存
	AdapterFile   = "file"   // 文件缓存
)

// 缓存实例管理器
var (
	defaultCache *gcache.Cache                    // 默认缓存实例
	cacheMap     = make(map[string]*gcache.Cache) // 多适配器缓存实例映射
	cacheMutex   sync.RWMutex                     // 缓存映射锁
)

// Instance 获取默认缓存实例
func Instance() *gcache.Cache {
	if defaultCache == nil {
		panic("cache uninitialized.")
	}
	return defaultCache
}

// Get 获取指定适配器的缓存实例
// adapterName: 适配器名称（memory/redis/file），如果为空则返回默认实例
func Get(adapterName ...string) *gcache.Cache {
	// 如果未指定适配器，返回默认实例
	if len(adapterName) == 0 || adapterName[0] == "" {
		return Instance()
	}

	name := adapterName[0]

	cacheMutex.RLock()
	cache, exists := cacheMap[name]
	cacheMutex.RUnlock()

	if exists {
		return cache
	}

	// 如果不存在，尝试创建
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	// 双重检查
	if cache, exists := cacheMap[name]; exists {
		return cache
	}

	// 创建新的缓存实例
	adapter := createAdapter(context.Background(), name)
	if adapter == nil {
		// 如果创建失败，返回默认实例
		return Instance()
	}

	cache = gcache.New()
	cache.SetAdapter(adapter)
	cacheMap[name] = cache

	return cache
}

// Memory 获取内存缓存实例（便捷方法）
func Memory() *gcache.Cache {
	return Get(AdapterMemory)
}

// Redis 获取Redis缓存实例（便捷方法）
func Redis() *gcache.Cache {
	return Get(AdapterRedis)
}

// File 获取文件缓存实例（便捷方法）
func File() *gcache.Cache {
	return Get(AdapterFile)
}

// SetAdapter 设置默认缓存适配器
func SetAdapter(ctx context.Context) {
	var adapter gcache.Adapter

	adapterType := g.Cfg().MustGet(ctx, "cache.adapter").String()
	adapter = createAdapter(ctx, adapterType)

	// 数据库缓存，默认和通用缓存驱动一致
	g.DB().GetCache().SetAdapter(adapter)

	// 设置默认缓存
	defaultCache = gcache.New()
	defaultCache.SetAdapter(adapter)

	// 将默认适配器也加入映射
	cacheMutex.Lock()
	cacheMap[adapterType] = defaultCache
	cacheMutex.Unlock()
}

// RegisterAdapter 注册自定义适配器
// name: 适配器名称
// adapter: 适配器实例
func RegisterAdapter(name string, adapter gcache.Adapter) *gcache.Cache {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	cache := gcache.New()
	cache.SetAdapter(adapter)
	cacheMap[name] = cache

	return cache
}

// createAdapter 创建适配器实例
func createAdapter(ctx context.Context, adapterType string) gcache.Adapter {
	switch adapterType {
	case AdapterRedis:
		return gcache.NewAdapterRedis(g.Redis())

	case AdapterFile:
		fileDir := g.Cfg().MustGet(ctx, "cache.fileDir").String()
		if fileDir == "" {
			g.Log().Warning(ctx, "file path must be configured for file caching, fallback to memory.")
			return gcache.NewAdapterMemory()
		}

		if !gfile.Exists(fileDir) {
			if err := gfile.Mkdir(fileDir); err != nil {
				g.Log().Warningf(ctx, "failed to create the cache directory, fallback to memory. err:%+v", err)
				return gcache.NewAdapterMemory()
			}
		}
		return file.NewAdapterFile(fileDir)

	case AdapterMemory:
		fallthrough
	default:
		return gcache.NewAdapterMemory()
	}
}

// Clear 清空指定适配器的缓存
func Clear(ctx context.Context, adapterName ...string) error {
	c := Get(adapterName...)
	return c.Clear(ctx)
}

// Size 获取指定适配器的缓存大小
func Size(ctx context.Context, adapterName ...string) (int, error) {
	cache := Get(adapterName...)
	return cache.Size(ctx)
}
