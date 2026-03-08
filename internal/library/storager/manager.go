package storager

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"sync"
)

// 驱动实例管理（参考 cache 库设计）
var (
	defaultDriver StorageDriver                    // 默认驱动实例
	driverMap     = make(map[string]StorageDriver) // 驱动实例映射
	driverMutex   sync.RWMutex                     // 驱动映射锁
)

// Instance 获取默认驱动实例
func Instance() StorageDriver {
	if defaultDriver == nil {
		panic("storager uninitialized, please call storager.SetDefaultDriver() in global.Init()")
	}
	return defaultDriver
}

// Get 获取指定驱动实例（懒加载 + 缓存）
// driverName: 驱动名称（local/oss/cos/qiniu/ucloud/minio），如果为空则返回默认实例
func Get(driverName ...string) StorageDriver {
	// 如果未指定驱动，返回默认实例
	if len(driverName) == 0 || driverName[0] == "" {
		return Instance()
	}

	name := driverName[0]

	// 读锁检查
	driverMutex.RLock()
	driver, exists := driverMap[name]
	driverMutex.RUnlock()

	if exists {
		return driver
	}

	// 写锁创建
	driverMutex.Lock()
	defer driverMutex.Unlock()

	// 双重检查
	if driver, exists := driverMap[name]; exists {
		return driver
	}

	// 创建新驱动
	driver = createDriver(name)
	if driver == nil {
		// 如果创建失败，返回默认驱动
		return Instance()
	}

	driverMap[name] = driver
	return driver
}

// Local 获取本地存储驱动实例（便捷方法）
func Local() StorageDriver {
	return Get(consts.StorageDriverLocal)
}

// Oss 获取阿里云OSS驱动实例（便捷方法）
func Oss() StorageDriver {
	return Get(consts.StorageDriverOss)
}

// Cos 获取腾讯云COS驱动实例（便捷方法）
func Cos() StorageDriver {
	return Get(consts.StorageDriverCos)
}

// QiNiu 获取七牛云驱动实例（便捷方法）
func QiNiu() StorageDriver {
	return Get(consts.StorageDriverQiNiu)
}

// UCloud 获取UCloud驱动实例（便捷方法）
func UCloud() StorageDriver {
	return Get(consts.StorageDriverUCloud)
}

// Minio 获取MinIO驱动实例（便捷方法）
func Minio() StorageDriver {
	return Get(consts.StorageDriverMinio)
}

// SetDefaultDriver 设置默认驱动（在 global.Init 中调用）
// driverName: 驱动名称，如果为空则使用 local
func SetDefaultDriver(ctx context.Context, driverName string) {
	if driverName == "" {
		driverName = consts.StorageDriverLocal
	}

	driver := createDriver(driverName)
	if driver == nil {
		// 降级到本地驱动
		defaultDriver = &LocalDriver{}
		driverName = consts.StorageDriverLocal
	} else {
		defaultDriver = driver
	}

	// 将默认驱动也加入映射
	driverMutex.Lock()
	driverMap[driverName] = defaultDriver
	driverMutex.Unlock()
}

// createDriver 创建驱动实例
func createDriver(driverName string) StorageDriver {
	switch driverName {
	case consts.StorageDriverLocal:
		return &LocalDriver{}
	case consts.StorageDriverOss:
		return &OssDriver{}
	case consts.StorageDriverCos:
		return &CosDriver{}
	case consts.StorageDriverQiNiu:
		return &QiNiuDriver{}
	case consts.StorageDriverUCloud:
		return &UCloudDriver{}
	case consts.StorageDriverMinio:
		return &MinioDriver{}
	default:
		return nil
	}
}

// RegisterDriver 注册自定义驱动
// name: 驱动名称
// driver: 驱动实例
func RegisterDriver(name string, driver StorageDriver) {
	driverMutex.Lock()
	defer driverMutex.Unlock()
	driverMap[name] = driver
}

// ClearCache 清除驱动缓存（用于配置更新后）
func ClearCache() {
	driverMutex.Lock()
	defer driverMutex.Unlock()

	for k := range driverMap {
		delete(driverMap, k)
	}
}
