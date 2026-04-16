package storager

import (
	"context"
	"sync"
	"time"

	"github.com/gogf/gf/v2/os/gcache"
)

type multipartLifecycleState string

const (
	multipartLifecycleInitiated  multipartLifecycleState = "initiated"
	multipartLifecycleUploading  multipartLifecycleState = "uploading"
	multipartLifecycleCompleting multipartLifecycleState = "completing"
	multipartLifecycleCompleted  multipartLifecycleState = "completed"
	multipartLifecycleAborting   multipartLifecycleState = "aborting"
	multipartLifecycleAborted    multipartLifecycleState = "aborted"
)

type multipartPartStatus string

const (
	multipartPartUploading multipartPartStatus = "uploading"
	multipartPartUploaded  multipartPartStatus = "uploaded"
)

type multipartPartState struct {
	fingerprint string
	size        int64
	status      multipartPartStatus
	result      UploadPartResult
}

// multipartState 分片上传内部状态
type multipartState struct {
	mu             sync.RWMutex
	driverUploadId string
	driverName     string
	targetDriver   string
	mode           string
	spoolFilePath  string
	objectKey      string
	totalParts     int
	plan           UploadExecutionPlan
	lifecycle      multipartLifecycleState
	parts          map[int]*multipartPartState
	createdAt      int64
	updatedAt      int64
}

func newMultipartState(driverUploadId, driverName, targetDriver, mode, objectKey string, totalParts int, plan UploadExecutionPlan) *multipartState {
	now := time.Now().Unix()
	return &multipartState{
		driverUploadId: driverUploadId,
		driverName:     driverName,
		targetDriver:   targetDriver,
		mode:           mode,
		objectKey:      objectKey,
		totalParts:     totalParts,
		plan:           plan,
		lifecycle:      multipartLifecycleInitiated,
		parts:          make(map[int]*multipartPartState, totalParts),
		createdAt:      now,
		updatedAt:      now,
	}
}

func (s *multipartState) toUploadProgress(uploadId string) *UploadProgress {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return &UploadProgress{
		UploadId:      uploadId,
		ObjectKey:     s.objectKey,
		Driver:        s.driverName,
		State:         string(s.lifecycle),
		Strategy:      s.plan.MultipartStrategy,
		TotalParts:    s.totalParts,
		UploadedParts: s.uploadedPartsLocked(),
		Progress:      s.calcProgressLocked(),
		WaitParts:     s.waitPartsLocked(),
	}
}

func (s *multipartState) statusForPart(partNumber int) (*UploadPartStatus, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	part, ok := s.parts[partNumber]
	if !ok || part.status != multipartPartUploaded {
		return nil, false
	}
	return s.uploadStatusLocked(part.result), true
}

func (s *multipartState) beginPartUpload(partNumber int, fingerprint string, size int64) (*UploadPartStatus, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.acceptsPartUploadLocked() {
		return nil, false, ErrUploadFailed
	}

	if current, ok := s.parts[partNumber]; ok {
		if !partMatches(current, fingerprint, size) {
			return nil, false, ErrUploadFailed
		}
		if current.status == multipartPartUploaded {
			return s.uploadStatusLocked(current.result), false, nil
		}
		return nil, false, ErrUploadFailed
	}

	if s.lifecycle == multipartLifecycleInitiated {
		s.lifecycle = multipartLifecycleUploading
	}
	s.parts[partNumber] = &multipartPartState{
		fingerprint: fingerprint,
		size:        size,
		status:      multipartPartUploading,
	}
	s.updatedAt = time.Now().Unix()
	return nil, true, nil
}

func (s *multipartState) failPartUpload(partNumber int, fingerprint string, size int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, ok := s.parts[partNumber]
	if !ok {
		return
	}
	if current.status != multipartPartUploading {
		return
	}
	if !partMatches(current, fingerprint, size) {
		return
	}
	delete(s.parts, partNumber)
	if len(s.parts) == 0 {
		s.lifecycle = multipartLifecycleInitiated
	}
	s.updatedAt = time.Now().Unix()
}

func (s *multipartState) markPartUploaded(partNumber int, fingerprint string, part UploadPartResult) *UploadPartStatus {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, ok := s.parts[partNumber]
	if !ok {
		current = &multipartPartState{
			fingerprint: fingerprint,
			size:        part.Size,
		}
		s.parts[partNumber] = current
	}
	current.fingerprint = chooseFingerprint(current.fingerprint, fingerprint)
	current.size = part.Size
	current.status = multipartPartUploaded
	current.result = part
	s.updatedAt = time.Now().Unix()

	return s.uploadStatusLocked(part)
}

func (s *multipartState) startComplete() ([]CompletePart, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch s.lifecycle {
	case multipartLifecycleCompleted:
		return nil, ErrUploadFailed
	case multipartLifecycleAborting, multipartLifecycleAborted:
		return nil, ErrUploadFailed
	case multipartLifecycleCompleting:
		return nil, ErrUploadFailed
	}

	if waitParts := s.waitPartsLocked(); len(waitParts) > 0 {
		return nil, ErrMergeFailed
	}
	s.lifecycle = multipartLifecycleCompleting
	s.updatedAt = time.Now().Unix()
	return s.completePartsLocked(), nil
}

func (s *multipartState) finishComplete() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lifecycle = multipartLifecycleCompleted
	s.updatedAt = time.Now().Unix()
}

func (s *multipartState) failComplete() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lifecycle == multipartLifecycleCompleting {
		if len(s.parts) == 0 {
			s.lifecycle = multipartLifecycleInitiated
		} else {
			s.lifecycle = multipartLifecycleUploading
		}
		s.updatedAt = time.Now().Unix()
	}
}

func (s *multipartState) startAbort() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch s.lifecycle {
	case multipartLifecycleAborted:
		return false, nil
	case multipartLifecycleCompleted:
		return false, nil
	case multipartLifecycleAborting:
		return false, ErrUploadFailed
	default:
		s.lifecycle = multipartLifecycleAborting
		s.updatedAt = time.Now().Unix()
		return true, nil
	}
}

func (s *multipartState) finishAbort() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lifecycle = multipartLifecycleAborted
	s.updatedAt = time.Now().Unix()
}

func (s *multipartState) failAbort() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lifecycle != multipartLifecycleAborting {
		return
	}
	if len(s.parts) == 0 {
		s.lifecycle = multipartLifecycleInitiated
	} else {
		s.lifecycle = multipartLifecycleUploading
	}
	s.updatedAt = time.Now().Unix()
}

func (s *multipartState) acceptsPartUploadLocked() bool {
	return s.lifecycle == multipartLifecycleInitiated || s.lifecycle == multipartLifecycleUploading
}

func (s *multipartState) waitParts() []int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.waitPartsLocked()
}

func (s *multipartState) waitPartsLocked() []int {
	uploaded := make(map[int]struct{}, len(s.parts))
	for partNumber, part := range s.parts {
		if part.status == multipartPartUploaded {
			uploaded[partNumber] = struct{}{}
		}
	}
	wait := make([]int, 0, s.totalParts)
	for i := 1; i <= s.totalParts; i++ {
		if _, ok := uploaded[i]; ok {
			continue
		}
		wait = append(wait, i)
	}
	return wait
}

func (s *multipartState) calcProgressLocked() float64 {
	if s.totalParts <= 0 {
		return 0
	}
	return float64(len(s.uploadedPartsLocked())) / float64(s.totalParts) * 100
}

func (s *multipartState) uploadedPartsLocked() []UploadPartResult {
	parts := make([]UploadPartResult, 0, len(s.parts))
	for _, part := range s.parts {
		if part.status != multipartPartUploaded {
			continue
		}
		parts = append(parts, part.result)
	}
	return sortPartsByNumber(parts)
}

func (s *multipartState) uploadStatusLocked(part UploadPartResult) *UploadPartStatus {
	return &UploadPartStatus{
		Part:        part,
		Progress:    s.calcProgressLocked(),
		AllUploaded: len(s.waitPartsLocked()) == 0,
		WaitParts:   s.waitPartsLocked(),
	}
}

func (s *multipartState) completeParts() []CompletePart {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.completePartsLocked()
}

func (s *multipartState) completePartsLocked() []CompletePart {
	uploadedParts := s.uploadedPartsLocked()
	parts := make([]CompletePart, 0, len(uploadedParts))
	for _, part := range uploadedParts {
		parts = append(parts, CompletePart{
			PartNumber: part.PartNumber,
			ETag:       part.ETag,
		})
	}
	return parts
}

func partMatches(current *multipartPartState, fingerprint string, size int64) bool {
	if current == nil {
		return false
	}
	if current.size > 0 && size > 0 && current.size != size {
		return false
	}
	if current.fingerprint == "" || fingerprint == "" {
		return true
	}
	return current.fingerprint == fingerprint
}

func chooseFingerprint(existing, current string) string {
	if current != "" {
		return current
	}
	return existing
}

// progressStore 基于 gcache 的分片上传进度存储
type progressStore struct {
	cache *gcache.Cache
	ttl   time.Duration
}

func newProgressStore(ttl time.Duration) *progressStore {
	return &progressStore{
		cache: gcache.New(),
		ttl:   ttl,
	}
}

func (ps *progressStore) save(uploadId string, state *multipartState) {
	ctx := context.Background()
	_ = ps.cache.Set(ctx, uploadId, state, ps.ttl)
}

func (ps *progressStore) load(uploadId string) (*multipartState, bool) {
	ctx := context.Background()
	val, err := ps.cache.Get(ctx, uploadId)
	if err != nil || val == nil {
		return nil, false
	}
	state, ok := val.Val().(*multipartState)
	return state, ok
}

func (ps *progressStore) delete(uploadId string) {
	ctx := context.Background()
	_, _ = ps.cache.Remove(ctx, uploadId)
}
