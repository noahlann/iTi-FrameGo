package storager

import (
	"context"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/utility/hash"

	"github.com/gogf/gf/v2/frame/g"
)

// 驱动常量（自包含，不依赖 consts 包）
const (
	DriverLocal  = "local"
	DriverOss    = "oss"
	DriverCos    = "cos"
	DriverMinio  = "minio"
	DriverQiNiu  = "qiniu"
	DriverUCloud = "ucloud"

	MultipartStrategyAuto       = "auto"
	MultipartStrategyNative     = "native"
	MultipartStrategyLocalSpool = "local_spool"

	multipartModeNative     = "native"
	multipartModeLocalSpool = "local_spool"
)

// DriverFactory 驱动工厂函数
// 用于创建驱动实例，支持依赖注入
type DriverFactory func(cfg *model.StorageConfig) (StorageDriver, error)

// Manager 驱动管理器
// 负责驱动的注册、创建和管理
type Manager struct {
	mu            sync.RWMutex
	ctx           context.Context
	drivers       map[string]StorageDriver
	factories     map[string]DriverFactory
	capabilityProfiles map[string]DriverCapabilityProfile
	defaultName   string
	defaultDriver StorageDriver
	localDriver   *LocalDriver
	config        *model.StorageConfig
	progressStore *progressStore
	multipart     *multipartCoordinator
}

var defaultManager *Manager

// builtinFactories 内置工厂
// 包含所有支持的驱动工厂
func builtinFactories(m *Manager) map[string]DriverFactory {
	baseCtx := m.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	return map[string]DriverFactory{
		DriverLocal: func(cfg *model.StorageConfig) (StorageDriver, error) {
			serverRoot := g.Cfg().MustGetWithEnv(baseCtx, "server.serverRoot").String()
			ld := NewLocalDriver(cfg, serverRoot)
			m.localDriver = ld
			return ld, nil
		},
		DriverOss: func(cfg *model.StorageConfig) (StorageDriver, error) {
			return NewOssDriver(cfg)
		},
		DriverCos: func(cfg *model.StorageConfig) (StorageDriver, error) {
			return NewCosDriver(cfg)
		},
		DriverQiNiu: func(cfg *model.StorageConfig) (StorageDriver, error) {
			return NewQiNiuDriver(cfg)
		},
		DriverUCloud: func(cfg *model.StorageConfig) (StorageDriver, error) {
			return NewUCloudDriver(cfg)
		},
		DriverMinio: func(cfg *model.StorageConfig) (StorageDriver, error) {
			return NewMinioDriver(cfg, m.localDriver)
		},
	}
}

// ---- 生命周期 ----

// Init 初始化
func Init(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	// 先注册可用 manager，保证后续不会出现 nil/panic。
	defaultManager = newBootstrapManager(ctx)

	cfg, err := config.GetStorage(ctx)
	if err != nil {
		g.Log().Errorf(ctx, "获取存储配置失败: %v", err)
		return
	}

	driverName := cfg.Drive
	if driverName == "" {
		driverName = DriverLocal
	}

	m := newBootstrapManager(ctx)
	m.defaultName = driverName
	m.config = cfg
	m.factories = builtinFactories(m)
	m.capabilityProfiles = builtinCapabilityProfiles()

	// 始终优先创建 LocalDriver（其他驱动可能依赖它）
	if driverName != DriverLocal {
		localFactory := m.factories[DriverLocal]
		localDriver, err := localFactory(cfg)
		if err != nil {
			g.Log().Errorf(ctx, "初始化本地存储驱动失败: %v", err)
			defaultManager = m
			return
		}
		m.drivers[DriverLocal] = localDriver
	}

	// 创建默认驱动
	factory, ok := m.factories[driverName]
	if !ok {
		g.Log().Errorf(ctx, "不支持的存储驱动: %s", driverName)
		defaultManager = m
		return
	}

	driver, err := factory(cfg)
	if err != nil {
		g.Log().Errorf(ctx, "初始化存储驱动 %s 失败: %v", driverName, err)
		defaultManager = m
		return
	}

	m.defaultDriver = driver
	m.drivers[driverName] = driver
	defaultManager = m
}

// GetManager 获取默认管理器
func GetManager() *Manager {
	if defaultManager == nil {
		defaultManager = newBootstrapManager(context.Background())
	}
	return defaultManager
}

// ClearCache 清除驱动缓存，配置变更后调用
func (m *Manager) ClearCache() {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.drivers = make(map[string]StorageDriver)
	m.defaultDriver = nil
}

// ---- 驱动获取 ----

// Instance 获取默认驱动（未初始化 panic）
func (m *Manager) Instance() StorageDriver {
	if m == nil || m.defaultDriver == nil {
		return m.Get(DriverLocal)
	}
	return m.defaultDriver
}

// Get 获取命名驱动（回退默认）
func (m *Manager) Get(name ...string) StorageDriver {
	if m == nil {
		return nil
	}
	if len(name) == 0 || name[0] == "" {
		return m.Instance()
	}

	driverName := name[0]

	// 读锁检查
	m.mu.RLock()
	driver, exists := m.drivers[driverName]
	m.mu.RUnlock()
	if exists {
		return driver
	}

	// 写锁创建
	m.mu.Lock()
	defer m.mu.Unlock()

	// 双重检查
	if driver, exists = m.drivers[driverName]; exists {
		return driver
	}

	// 查找工厂
	if m.config == nil {
		g.Log().Warningf(m.ctx, "storager 未完成初始化，驱动 %s 回退默认驱动", driverName)
		return m.Instance()
	}
	factory, ok := m.factories[driverName]
	if !ok {
		g.Log().Warningf(m.ctx, "存储驱动 %s 未注册，回退默认驱动", driverName)
		return m.defaultDriver
	}

	// 加载配置创建驱动
	var err error
	driver, err = factory(m.config)
	if err != nil {
		g.Log().Errorf(m.ctx, "创建存储驱动 %s 失败: %v，回退默认驱动", driverName, err)
		return m.defaultDriver
	}

	m.drivers[driverName] = driver
	return driver
}

// ---- 注册扩展 ----

// RegisterDriverFactory 注册驱动工厂
func (m *Manager) RegisterDriverFactory(name string, factory DriverFactory) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.factories[name] = factory
}

// RegisterDriver 注册驱动实例
func (m *Manager) RegisterDriver(name string, driver StorageDriver) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.drivers[name] = driver
}

// ---- 分片上传（Managed: 编排模式）----

func (m *Manager) InitiateManagedMultipartUpload(ctx context.Context, objectKey string, totalParts int,
	driverName string, opts ...PutOption) (*MultipartUpload, error) {
	if m == nil || m.multipart == nil {
		return nil, ErrDriverInitFailed
	}
	return m.multipart.Initiate(ctx, objectKey, totalParts, driverName, opts...)
}

func (m *Manager) UploadManagedPart(ctx context.Context, uploadId string, partNumber int,
	reader io.Reader, size int64, fingerprints ...string) (*UploadPartStatus, error) {
	if m == nil || m.multipart == nil {
		return nil, ErrDriverInitFailed
	}
	return m.multipart.UploadPart(ctx, uploadId, partNumber, reader, size, fingerprints...)
}

func (m *Manager) CompleteManagedMultipartUpload(ctx context.Context, uploadId string) (string, error) {
	if m == nil || m.multipart == nil {
		return "", ErrDriverInitFailed
	}
	return m.multipart.Complete(ctx, uploadId)
}

func (m *Manager) AbortManagedMultipartUpload(ctx context.Context, uploadId string) error {
	if m == nil || m.multipart == nil {
		return ErrDriverInitFailed
	}
	return m.multipart.Abort(ctx, uploadId)
}

func (m *Manager) GetManagedUploadProgress(ctx context.Context, uploadId string) (*UploadProgress, error) {
	if m == nil || m.multipart == nil {
		return nil, ErrDriverInitFailed
	}
	return m.multipart.Progress(ctx, uploadId)
}

func (m *Manager) RecoverManagedMultipartUpload(ctx context.Context, uploadId, driverName, objectKey string, totalParts int) (*UploadProgress, error) {
	if m == nil || m.multipart == nil {
		return nil, ErrDriverInitFailed
	}
	return m.multipart.Recover(ctx, uploadId, driverName, objectKey, totalParts)
}

// ---- 工具 ----

// CalcMd5 计算 io.Reader 的 MD5
func CalcMd5(reader io.Reader) (string, error) {
	return hash.CalcMd5(reader)
}

func newBootstrapManager(ctx context.Context) *Manager {
	if ctx == nil {
		ctx = context.Background()
	}
	cfg := &model.StorageConfig{
		Drive:             DriverLocal,
		LocalPath:         "storage/uploads",
		MultipartStrategy: MultipartStrategyAuto,
	}
	serverRoot := g.Cfg().MustGetWithEnv(ctx, "server.serverRoot").String()
	if serverRoot == "" {
		if wd, err := os.Getwd(); err == nil {
			serverRoot = wd
		} else {
			serverRoot = "."
		}
	}
	localDriver := NewLocalDriver(cfg, serverRoot)
	m := &Manager{
		ctx:           ctx,
		drivers:       make(map[string]StorageDriver),
		factories:     make(map[string]DriverFactory),
		capabilityProfiles: builtinCapabilityProfiles(),
		defaultName:   DriverLocal,
		defaultDriver: localDriver,
		localDriver:   localDriver,
		config:        cfg,
		progressStore: newProgressStore(30 * time.Minute),
	}
	m.drivers[DriverLocal] = localDriver
	m.multipart = newMultipartCoordinator(m)
	return m
}

func (m *Manager) resolveMultipartStrategy(driverName string) string {
	if m == nil || m.config == nil {
		return MultipartStrategyAuto
	}

	var strategy string
	switch strings.ToLower(driverName) {
	case DriverCos:
		strategy = m.config.CosMultipart
	case DriverOss:
		strategy = m.config.OssMultipart
	case DriverMinio:
		strategy = m.config.MinioMultipart
	case DriverQiNiu:
		strategy = m.config.QiNiuMultipart
	case DriverUCloud:
		strategy = m.config.UCloudMultipart
	}

	if strategy == "" {
		strategy = m.config.MultipartStrategy
	}

	switch strings.ToLower(strategy) {
	case MultipartStrategyNative:
		return MultipartStrategyNative
	case MultipartStrategyLocalSpool:
		return MultipartStrategyLocalSpool
	default:
		return MultipartStrategyAuto
	}
}
