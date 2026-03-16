package storager

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
	"iTi-FrameGo/utility/errs"
)

const defaultTempFileDir = "storage/temp"

var (
	tempFileManager *TempFileManager
	tempFileOnce    sync.Once
)

// TempFileManager 临时文件管理器
type TempFileManager struct {
	baseDir   string
	files     map[string]*TempFileInfo
	mu        sync.RWMutex
	cleanTick *time.Ticker
	stopChan  chan struct{}
}

// GetTempFileManager 获取临时文件管理器单例
func GetTempFileManager() *TempFileManager {
	tempFileOnce.Do(func() {
		tempFileManager = &TempFileManager{
			baseDir:   defaultTempFileDir,
			files:     make(map[string]*TempFileInfo),
			cleanTick: time.NewTicker(time.Hour), // 每小时清理一次
			stopChan:  make(chan struct{}),
		}

		// 确保临时目录存在
		if !gfile.Exists(tempFileManager.baseDir) {
			if err := gfile.Mkdir(tempFileManager.baseDir); err != nil {
				g.Log().Errorf(context.Background(), "创建临时文件目录失败: %v", err)
			}
		}

		// 启动清理协程
		go tempFileManager.startCleanup()
	})
	return tempFileManager
}

// SaveTempFile 保存临时文件
func (m *TempFileManager) SaveTempFile(ctx context.Context, content []byte, ext string, expireDuration time.Duration) (filePath string, err error) {
	// 生成唯一文件名
	fileName := grand.S(32) + ext
	filePath = filepath.Join(m.baseDir, fileName)

	// 写入文件
	if err = gfile.PutBytes(filePath, content); err != nil {
		return "", errs.Wrap(ErrStorageError, err)
	}

	// 记录文件信息
	m.TrackTempPath(filePath, expireDuration)

	return filePath, nil
}

// TrackTempPath 跟踪已有临时路径（文件/目录）
func (m *TempFileManager) TrackTempPath(filePath string, expireDuration time.Duration) {
	if filePath == "" {
		return
	}
	if expireDuration <= 0 {
		expireDuration = 24 * time.Hour
	}

	m.mu.Lock()
	m.files[filePath] = &TempFileInfo{
		FilePath:  filePath,
		CreatedAt: gtime.Now(),
		ExpireAt:  gtime.New(time.Now().Add(expireDuration)),
	}
	m.mu.Unlock()
}

// GetTempFilePath 获取临时文件的完整路径
func (m *TempFileManager) GetTempFilePath(fileName string) string {
	return filepath.Join(m.baseDir, fileName)
}

// DeleteTempFile 删除临时文件
func (m *TempFileManager) DeleteTempFile(filePath string) error {
	m.mu.Lock()
	delete(m.files, filePath)
	m.mu.Unlock()

	return removePath(filePath)
}

// startCleanup 启动清理协程
func (m *TempFileManager) startCleanup() {
	for {
		select {
		case <-m.cleanTick.C:
			m.cleanup()
		case <-m.stopChan:
			return
		}
	}
}

// cleanup 清理过期文件
func (m *TempFileManager) cleanup() {
	now := gtime.Now()
	m.mu.Lock()
	defer m.mu.Unlock()

	for filePath, info := range m.files {
		if info.ExpireAt != nil && info.ExpireAt.Before(now) {
			// 删除过期文件
			if err := removePath(filePath); err != nil {
				g.Log().Warningf(context.Background(), "删除过期临时文件失败: %s, error: %v", filePath, err)
			}
			delete(m.files, filePath)
		}
	}

	// 清理空目录
	m.cleanEmptyDirs()
}

// cleanEmptyDirs 清理空目录
func (m *TempFileManager) cleanEmptyDirs() {
	filepath.Walk(m.baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() && path != m.baseDir {
			// 检查目录是否为空
			entries, err := os.ReadDir(path)
			if err == nil && len(entries) == 0 {
				os.Remove(path)
			}
		}
		return nil
	})
}

// Stop 停止清理协程
func (m *TempFileManager) Stop() {
	close(m.stopChan)
	m.cleanTick.Stop()
}

// CleanAll 清理所有临时文件
func (m *TempFileManager) CleanAll() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for filePath := range m.files {
		if err := removePath(filePath); err != nil {
			g.Log().Warningf(context.Background(), "删除临时文件失败: %s, error: %v", filePath, err)
		}
	}

	m.files = make(map[string]*TempFileInfo)
	return nil
}

func removePath(path string) error {
	if path == "" || !gfile.Exists(path) {
		return nil
	}

	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return os.RemoveAll(path)
	}
	return os.Remove(path)
}
