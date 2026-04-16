package nos

import (
	"context"
	"sort"
	"sync"
	"time"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/storager"
	"iTi-FrameGo/internal/model/entity"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

const (
	asyncVerifyStatePending  = "pending"
	asyncVerifyStateVerified = "verified"
	asyncVerifyStateFailed   = "failed"

	uploadSessionStateInitiated  = "initiated"
	uploadSessionStateUploading  = "uploading"
	uploadSessionStateCompleting = "completing"
	uploadSessionStateCompleted  = "completed"
	uploadSessionStateAborting   = "aborting"
	uploadSessionStateAborted    = "aborted"
	uploadSessionStateFailed     = "failed"
)

type nosUploadSession struct {
	UploadId         string
	Operation        string
	UploadMode       string
	RelayTransport   string
	TargetObjectId   string
	OwnerId          string
	VirtualPath      string
	Tags             *gjson.Json
	Visibility       string
	Name             string
	Ext              string
	Driver           string
	Provider         string
	Sha256           string
	ObjectKey        string
	DriverUploadId   string
	ProviderUploadId string
	Filename         string
	FileSize         int64
	ChunkSize        int64
	TotalParts       int
	Status           string
	ExecutionPlan    storager.UploadExecutionPlan
	CreatedBy        string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (s *nosUploadSession) clone() *nosUploadSession {
	if s == nil {
		return nil
	}
	cloned := *s
	return &cloned
}

type uploadSessionManager struct {
	mu       sync.RWMutex
	sessions map[string]*nosUploadSession
	ttl      time.Duration
}

func newUploadSessionManager(ttl time.Duration) *uploadSessionManager {
	manager := &uploadSessionManager{
		sessions: make(map[string]*nosUploadSession),
		ttl:      ttl,
	}
	go manager.cleanupLoop()
	return manager
}

func (m *uploadSessionManager) save(session *nosUploadSession) *nosUploadSession {
	if m == nil || session == nil || session.UploadId == "" {
		return nil
	}
	now := time.Now()
	cloned := session.clone()
	if cloned.CreatedAt.IsZero() {
		cloned.CreatedAt = now
	}
	cloned.UpdatedAt = now

	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[cloned.UploadId] = cloned
	return cloned.clone()
}

func (m *uploadSessionManager) get(uploadId string) (*nosUploadSession, bool) {
	if m == nil || uploadId == "" {
		return nil, false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	session, ok := m.sessions[uploadId]
	if !ok {
		return nil, false
	}
	return session.clone(), true
}

func (m *uploadSessionManager) update(uploadId string, fn func(*nosUploadSession)) (*nosUploadSession, bool) {
	if m == nil || uploadId == "" {
		return nil, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	session, ok := m.sessions[uploadId]
	if !ok {
		return nil, false
	}
	if fn != nil {
		fn(session)
	}
	session.UpdatedAt = time.Now()
	return session.clone(), true
}

func (m *uploadSessionManager) markStatus(uploadId, status string) (*nosUploadSession, bool) {
	return m.update(uploadId, func(session *nosUploadSession) {
		session.Status = status
	})
}

func (m *uploadSessionManager) compareAndSwapStatus(uploadId string, allowed []string, next string) (*nosUploadSession, string, bool) {
	if m == nil || uploadId == "" || next == "" {
		return nil, "", false
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	session, ok := m.sessions[uploadId]
	if !ok {
		return nil, "", false
	}
	previous := session.Status
	if len(allowed) > 0 && !stringInSet(previous, allowed...) {
		return session.clone(), previous, false
	}
	session.Status = next
	session.UpdatedAt = time.Now()
	return session.clone(), previous, true
}

func (m *uploadSessionManager) list() []*nosUploadSession {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	items := make([]*nosUploadSession, 0, len(m.sessions))
	for _, session := range m.sessions {
		items = append(items, session.clone())
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].UpdatedAt.After(items[j].UpdatedAt)
	})
	return items
}

func (m *uploadSessionManager) cleanupLoop() {
	if m == nil || m.ttl <= 0 {
		return
	}
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		m.cleanupExpired(time.Now())
	}
}

func (m *uploadSessionManager) cleanupExpired(now time.Time) {
	if m == nil || m.ttl <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for uploadId, session := range m.sessions {
		if now.Sub(session.UpdatedAt) <= m.ttl {
			continue
		}
		delete(m.sessions, uploadId)
	}
}

type hashCommitLocker struct {
	locks sync.Map
}

func (l *hashCommitLocker) lock(key string) func() {
	if key == "" {
		return func() {}
	}
	value, _ := l.locks.LoadOrStore(key, &sync.Mutex{})
	mutex := value.(*sync.Mutex)
	mutex.Lock()
	return mutex.Unlock
}

type blobVerifyJob struct {
	BlobID         string
	StorageID      string
	Driver         string
	StorageKey     string
	ExpectedSha256 string
}

type blobVerifier struct {
	owner *sNos
	jobs  chan blobVerifyJob
}

func newBlobVerifier(owner *sNos, workers, queueSize int) *blobVerifier {
	if workers <= 0 {
		workers = 2
	}
	if queueSize <= 0 {
		queueSize = 128
	}
	verifier := &blobVerifier{
		owner: owner,
		jobs:  make(chan blobVerifyJob, queueSize),
	}
	for i := 0; i < workers; i++ {
		go verifier.worker()
	}
	time.AfterFunc(5*time.Second, func() {
		verifier.bootstrapPending(context.Background())
	})
	return verifier
}

func (v *blobVerifier) enqueue(job blobVerifyJob) {
	if v == nil || job.BlobID == "" || job.ExpectedSha256 == "" {
		return
	}
	select {
	case v.jobs <- job:
	default:
		g.Log().Warningf(context.Background(), "nos blob async verify queue full, drop job blobId=%s storageId=%s", job.BlobID, job.StorageID)
	}
}

func stringInSet(target string, candidates ...string) bool {
	for _, candidate := range candidates {
		if target == candidate {
			return true
		}
	}
	return false
}

func isUploadSessionReusableStatus(status string) bool {
	return stringInSet(status, uploadSessionStateInitiated, uploadSessionStateUploading)
}

func (v *blobVerifier) worker() {
	for job := range v.jobs {
		if err := v.owner.verifyBlobHash(context.Background(), job); err != nil {
			g.Log().Errorf(context.Background(), "nos blob async verify failed blobId=%s storageId=%s err=%v", job.BlobID, job.StorageID, err)
		}
	}
}

func (v *blobVerifier) bootstrapPending(ctx context.Context) {
	if v == nil || v.owner == nil {
		return
	}
	var blobs []*entity.NosBlob
	cols := dao.NosBlob.Columns()
	err := dao.NosBlob.Ctx(ctx).
		Where(cols.HashVerified, 0).
		Where(cols.Status, consts.StatusEnabled).
		OrderAsc(cols.CreatedAt).
		Limit(128).
		Scan(&blobs)
	if err != nil {
		g.Log().Warningf(ctx, "nos async verify bootstrap query failed: %v", err)
		return
	}
	for _, blob := range blobs {
		if blob == nil || blob.Id == "" || blob.Sha256 == "" {
			continue
		}
		storage, storageErr := v.owner.getPreferredBlobStorage(ctx, blob.Id)
		if storageErr != nil {
			continue
		}
		v.enqueue(blobVerifyJob{
			BlobID:         blob.Id,
			StorageID:      storage.Id,
			Driver:         storage.Driver,
			StorageKey:     storage.StorageKey,
			ExpectedSha256: blob.Sha256,
		})
	}
}

func buildStorageMeta(strategy, providerUploadID, providerChecksum string, partCount int, asyncState string) *gjson.Json {
	meta := map[string]any{
		"strategy":         strategy,
		"providerUploadId": providerUploadID,
		"providerChecksum": providerChecksum,
		"partCount":        partCount,
		"asyncVerifyState": asyncState,
	}
	return gjson.New(meta)
}

func updateStorageMetaAsyncState(storage *entity.NosBlobStorage, asyncState string) *gjson.Json {
	meta := map[string]any{}
	if storage != nil && storage.StorageMeta != nil {
		for key, value := range storage.StorageMeta.MapStrAny() {
			meta[key] = value
		}
	}
	meta["asyncVerifyState"] = asyncState
	return gjson.New(meta)
}

func (s *sNos) verifyBlobHash(ctx context.Context, job blobVerifyJob) error {
	if s == nil || job.BlobID == "" || job.StorageKey == "" || job.Driver == "" || job.ExpectedSha256 == "" {
		return nil
	}
	shaValue, _, err := s.computeSha256FromObject(ctx, job.Driver, job.StorageKey)
	if err != nil {
		_ = s.markBlobVerificationFailed(ctx, job.BlobID, job.StorageID)
		return err
	}
	if shaValue != job.ExpectedSha256 {
		_ = s.markBlobVerificationFailed(ctx, job.BlobID, job.StorageID)
		return gerror.NewCode(ierrs.ErrNosHashMismatch)
	}
	return s.markBlobVerificationSucceeded(ctx, job.BlobID, job.StorageID)
}

func (s *sNos) markBlobVerificationSucceeded(ctx context.Context, blobID, storageID string) error {
	now := gtime.Now()
	return dao.NosBlob.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		blobCols := dao.NosBlob.Columns()
		if _, err := dao.NosBlob.Ctx(ctx).TX(tx).
			Where(blobCols.Id, blobID).
			Data(g.Map{blobCols.HashVerified: 1, blobCols.UpdatedAt: now}).
			Update(); err != nil {
			return err
		}
		if storageID == "" {
			return nil
		}
		storage, err := s.getBlobStorageByID(ctx, storageID)
		if err != nil {
			return err
		}
		storageCols := dao.NosBlobStorage.Columns()
		_, err = dao.NosBlobStorage.Ctx(ctx).TX(tx).
			Where(storageCols.Id, storageID).
			Data(g.Map{
				storageCols.StorageMeta: updateStorageMetaAsyncState(storage, asyncVerifyStateVerified),
				storageCols.VerifiedAt:  now,
				storageCols.UpdatedAt:   now,
			}).
			Update()
		return err
	})
}

func (s *sNos) markBlobVerificationFailed(ctx context.Context, blobID, storageID string) error {
	now := gtime.Now()
	return dao.NosBlob.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		blobCols := dao.NosBlob.Columns()
		if _, err := dao.NosBlob.Ctx(ctx).TX(tx).
			Where(blobCols.Id, blobID).
			Data(g.Map{blobCols.Status: consts.StatusDisabled, blobCols.UpdatedAt: now}).
			Update(); err != nil {
			return err
		}
		if storageID == "" {
			return nil
		}
		storage, err := s.getBlobStorageByID(ctx, storageID)
		if err != nil {
			return err
		}
		storageCols := dao.NosBlobStorage.Columns()
		_, err = dao.NosBlobStorage.Ctx(ctx).TX(tx).
			Where(storageCols.Id, storageID).
			Data(g.Map{
				storageCols.Status:      consts.StatusDisabled,
				storageCols.StorageMeta: updateStorageMetaAsyncState(storage, asyncVerifyStateFailed),
				storageCols.UpdatedAt:   now,
			}).
			Update()
		return err
	})
}

func (s *sNos) getBlobStorageByID(ctx context.Context, storageID string) (*entity.NosBlobStorage, error) {
	if storageID == "" {
		return nil, nil
	}
	var storage *entity.NosBlobStorage
	err := dao.NosBlobStorage.Ctx(ctx).Where(dao.NosBlobStorage.Columns().Id, storageID).Scan(&storage)
	if err != nil {
		return nil, err
	}
	return storage, nil
}
