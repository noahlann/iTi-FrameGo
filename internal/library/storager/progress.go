package storager

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/os/gcache"
)

// multipartState 分片上传内部状态
type multipartState struct {
	driverUploadId string             // 驱动级上传 ID
	driverName     string             // 分片写入驱动名称
	targetDriver   string             // 完成阶段目标驱动（local_spool 模式使用）
	mode           string             // 分片模式: native/local_spool
	spoolFilePath  string             // local_spool 合并后的本地临时文件路径
	objectKey      string             // 目标对象键
	totalParts     int                // 总分片数
	uploadedParts  []UploadPartResult // 已上传分片
	createdAt      int64              // 创建时间（Unix秒）
}

// newMultipartState 创建分片上传状态
func newMultipartState(driverUploadId, driverName, targetDriver, mode, objectKey string, totalParts int) *multipartState {
	return &multipartState{
		driverUploadId: driverUploadId,
		driverName:     driverName,
		targetDriver:   targetDriver,
		mode:           mode,
		objectKey:      objectKey,
		totalParts:     totalParts,
		uploadedParts:  make([]UploadPartResult, 0),
		createdAt:      time.Now().Unix(),
	}
}

// isPartUploaded 检查分片是否已上传
func (s *multipartState) isPartUploaded(partNumber int) bool {
	for _, p := range s.uploadedParts {
		if p.PartNumber == partNumber {
			return true
		}
	}
	return false
}

// calcProgress 计算上传进度 (0-100)
func (s *multipartState) calcProgress() float64 {
	if s.totalParts <= 0 {
		return 0
	}
	return float64(len(s.uploadedParts)) / float64(s.totalParts) * 100
}

// allUploaded 是否全部分片已上传
func (s *multipartState) allUploaded() bool {
	return len(s.uploadedParts) >= s.totalParts
}

// waitParts 获取待上传分片号列表
func (s *multipartState) waitParts() []int {
	uploaded := make(map[int]bool, len(s.uploadedParts))
	for _, p := range s.uploadedParts {
		uploaded[p.PartNumber] = true
	}

	var wait []int
	for i := 1; i <= s.totalParts; i++ {
		if !uploaded[i] {
			wait = append(wait, i)
		}
	}
	return wait
}

// toUploadProgress 转换为外部进度结构
func (s *multipartState) toUploadProgress(uploadId string) *UploadProgress {
	return &UploadProgress{
		UploadId:      uploadId,
		ObjectKey:     s.objectKey,
		Driver:        s.driverName,
		TotalParts:    s.totalParts,
		UploadedParts: s.uploadedParts,
		Progress:      s.calcProgress(),
		WaitParts:     s.waitParts(),
	}
}

// progressStore 基于 gcache 的分片上传进度存储
type progressStore struct {
	cache *gcache.Cache
	ttl   time.Duration
}

// newProgressStore 创建进度存储
func newProgressStore(ttl time.Duration) *progressStore {
	return &progressStore{
		cache: gcache.New(),
		ttl:   ttl,
	}
}

// save 保存进度状态
func (ps *progressStore) save(uploadId string, state *multipartState) {
	ctx := context.Background()
	_ = ps.cache.Set(ctx, uploadId, state, ps.ttl)
}

// load 加载进度状态
func (ps *progressStore) load(uploadId string) (*multipartState, bool) {
	ctx := context.Background()
	val, err := ps.cache.Get(ctx, uploadId)
	if err != nil || val == nil {
		return nil, false
	}
	state, ok := val.Val().(*multipartState)
	return state, ok
}

// delete 删除进度状态
func (ps *progressStore) delete(uploadId string) {
	ctx := context.Background()
	_, _ = ps.cache.Remove(ctx, uploadId)
}
