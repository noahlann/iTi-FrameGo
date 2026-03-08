package storager

import (
	"context"
	"sync"
)

// ProgressStore 分片上传进度存储（仅内存实现）
// 因为分片上传本质是单机操作（文件合并无法分布式），所以只需要内存存储
type ProgressStore struct {
	data sync.Map // map[string]*MultipartProgress
}

var defaultProgressStore = &ProgressStore{}

// GetProgressStore 获取进度存储实例
func GetProgressStore() *ProgressStore {
	return defaultProgressStore
}

// Save 保存进度
func (s *ProgressStore) Save(ctx context.Context, uploadId string, progress *MultipartProgress) error {
	s.data.Store(uploadId, progress)
	return nil
}

// Load 加载进度
func (s *ProgressStore) Load(ctx context.Context, uploadId string) (*MultipartProgress, error) {
	val, ok := s.data.Load(uploadId)
	if !ok {
		return nil, nil
	}
	return val.(*MultipartProgress), nil
}

// Delete 删除进度
func (s *ProgressStore) Delete(ctx context.Context, uploadId string) error {
	s.data.Delete(uploadId)
	return nil
}

// 便捷方法（内部使用）
func saveProgress(ctx context.Context, progress *MultipartProgress) error {
	return GetProgressStore().Save(ctx, progress.UploadId, progress)
}

func loadProgress(ctx context.Context, uploadId string) (*MultipartProgress, error) {
	return GetProgressStore().Load(ctx, uploadId)
}

func deleteProgress(ctx context.Context, uploadId string) error {
	return GetProgressStore().Delete(ctx, uploadId)
}
