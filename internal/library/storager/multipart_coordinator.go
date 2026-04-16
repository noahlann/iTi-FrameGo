package storager

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/errors/gerror"
)

// multipartCoordinator 管理分片上传编排策略（进度、降级、清理）
type multipartCoordinator struct {
	manager *Manager
}

func newMultipartCoordinator(m *Manager) *multipartCoordinator {
	return &multipartCoordinator{manager: m}
}

func (mc *multipartCoordinator) Initiate(ctx context.Context, objectKey string, totalParts int,
	driverName string, opts ...PutOption) (*MultipartUpload, error) {

	m := mc.manager
	if driverName == "" {
		driverName = m.defaultName
	}
	putOptions := ApplyPutOptions(opts...)
	plan, err := m.ResolveUploadExecutionPlan(driverName, putOptions.Size, UploadModeMultipart)
	if err != nil {
		return nil, err
	}

	var (
		result *MultipartUpload
		state  *multipartState
	)

	switch plan.MultipartStrategy {
	case MultipartStrategyLocalSpool:
		localDriver := m.Get(DriverLocal)
		if localDriver == nil {
			return nil, ErrDriverNotFound
		}
		result, err = localDriver.InitiateMultipartUpload(ctx, objectKey, opts...)
		if err != nil {
			return nil, err
		}
		state = newMultipartState(result.UploadId, DriverLocal, driverName, multipartModeLocalSpool, result.ObjectKey, totalParts, *plan)

	case MultipartStrategyNative:
		driver := m.Get(driverName)
		if driver == nil {
			return nil, ErrDriverNotFound
		}
		result, err = driver.InitiateMultipartUpload(ctx, objectKey, opts...)
		if err != nil {
			return nil, err
		}
		state = newMultipartState(result.UploadId, driverName, driverName, multipartModeNative, result.ObjectKey, totalParts, *plan)

	default:
		return nil, ErrInvalidConfig
	}

	result.ExecutionPlan = *plan
	if result.ProviderUpload == "" {
		result.ProviderUpload = result.UploadId
	}
	m.progressStore.save(result.UploadId, state)
	return result, nil
}

func (mc *multipartCoordinator) UploadPart(ctx context.Context, uploadId string, partNumber int,
	reader io.Reader, size int64, fingerprints ...string) (*UploadPartStatus, error) {

	m := mc.manager
	state, ok := m.progressStore.load(uploadId)
	if !ok {
		return nil, ErrMultipartNotFound
	}
	fingerprint := firstNonEmpty(fingerprints...)
	status, shouldUpload, err := state.beginPartUpload(partNumber, fingerprint, size)
	if err != nil {
		return nil, err
	}
	if !shouldUpload {
		return status, nil
	}

	driver := m.Get(state.driverName)
	if driver == nil {
		state.failPartUpload(partNumber, fingerprint, size)
		m.progressStore.save(uploadId, state)
		return nil, ErrDriverNotFound
	}
	partResult, err := driver.UploadPart(ctx, state.driverUploadId, partNumber, reader, size)
	if err != nil {
		state.failPartUpload(partNumber, fingerprint, size)
		m.progressStore.save(uploadId, state)
		return nil, err
	}
	if partResult == nil {
		state.failPartUpload(partNumber, fingerprint, size)
		m.progressStore.save(uploadId, state)
		return nil, ErrUploadFailed
	}
	if partResult.PartNumber <= 0 {
		partResult.PartNumber = partNumber
	}
	if partResult.Size <= 0 {
		partResult.Size = size
	}

	status = state.markPartUploaded(partNumber, fingerprint, *partResult)
	m.progressStore.save(uploadId, state)

	return status, nil
}

func (mc *multipartCoordinator) Complete(ctx context.Context, uploadId string) (objectKey string, err error) {
	m := mc.manager
	state, ok := m.progressStore.load(uploadId)
	if !ok {
		return "", ErrMultipartNotFound
	}
	completeParts, err := state.startComplete()
	if err != nil {
		if waitParts := state.waitParts(); len(waitParts) > 0 {
			return "", errs.New(ErrMergeFailed, fmt.Sprintf("multipart upload incomplete, missing parts: %v", waitParts))
		}
		return "", err
	}

	if state.mode == multipartModeLocalSpool && state.targetDriver != DriverLocal {
		if m.localDriver == nil {
			state.failComplete()
			return "", ErrDriverNotFound
		}

		// 首次 complete 先在本地完成分片合并；失败重试时复用本地临时文件。
		if state.spoolFilePath == "" {
			localDriver := m.Get(state.driverName)
			objectKey, err = localDriver.CompleteMultipartUpload(ctx, state.driverUploadId, completeParts)
			if err != nil {
				state.failComplete()
				m.progressStore.save(uploadId, state)
				return "", err
			}

			localFilePath := filepath.Join(m.localDriver.rootDir, objectKey)
			state.spoolFilePath = localFilePath
			GetTempFileManager().TrackTempPath(localFilePath, 24*time.Hour)
			m.progressStore.save(uploadId, state)
		} else {
			objectKey = state.objectKey
		}

		file, openErr := os.Open(state.spoolFilePath)
		if openErr != nil {
			state.failComplete()
			m.progressStore.save(uploadId, state)
			return "", openErr
		}

		info, statErr := file.Stat()
		if statErr != nil {
			_ = file.Close()
			state.failComplete()
			m.progressStore.save(uploadId, state)
			return "", statErr
		}

		targetDriver := m.Get(state.targetDriver)
		if targetDriver == nil {
			_ = file.Close()
			state.failComplete()
			m.progressStore.save(uploadId, state)
			return "", ErrDriverNotFound
		}
		_, putErr := targetDriver.PutObject(ctx, file, WithObjectKey(objectKey), WithSize(info.Size()))
		_ = file.Close()
		if putErr != nil {
			state.failComplete()
			m.progressStore.save(uploadId, state)
			return "", putErr
		}

		_ = GetTempFileManager().DeleteTempFile(state.spoolFilePath)
	} else {
		driver := m.Get(state.driverName)
		if driver == nil {
			state.failComplete()
			m.progressStore.save(uploadId, state)
			return "", ErrDriverNotFound
		}
		objectKey, err = driver.CompleteMultipartUpload(ctx, state.driverUploadId, completeParts)
		if err != nil {
			state.failComplete()
			m.progressStore.save(uploadId, state)
			return "", err
		}
	}

	state.finishComplete()
	m.progressStore.save(uploadId, state)
	return objectKey, nil
}

func (mc *multipartCoordinator) Abort(ctx context.Context, uploadId string) error {
	m := mc.manager
	state, ok := m.progressStore.load(uploadId)
	if !ok {
		return nil
	}
	shouldAbort, err := state.startAbort()
	if err != nil || !shouldAbort {
		if err == nil {
			m.progressStore.save(uploadId, state)
		}
		return err
	}

	driver := m.Get(state.driverName)
	if driver != nil {
		err = driver.AbortMultipartUpload(ctx, state.driverUploadId)
		if err != nil {
			state.failAbort()
			m.progressStore.save(uploadId, state)
			return err
		}
	}
	if state.spoolFilePath != "" {
		_ = GetTempFileManager().DeleteTempFile(state.spoolFilePath)
	}

	state.finishAbort()
	m.progressStore.save(uploadId, state)
	return nil
}

func (mc *multipartCoordinator) Progress(ctx context.Context, uploadId string) (*UploadProgress, error) {
	_ = ctx
	state, ok := mc.manager.progressStore.load(uploadId)
	if !ok {
		return nil, ErrMultipartNotFound
	}
	return state.toUploadProgress(uploadId), nil
}

func (mc *multipartCoordinator) Recover(ctx context.Context, uploadId, driverName, objectKey string, totalParts int) (*UploadProgress, error) {
	state, ok := mc.manager.progressStore.load(uploadId)
	if ok {
		return state.toUploadProgress(uploadId), nil
	}
	state, err := mc.rebuildState(ctx, uploadId, driverName, objectKey, totalParts)
	if err != nil {
		return nil, err
	}
	mc.manager.progressStore.save(uploadId, state)
	return state.toUploadProgress(uploadId), nil
}

func (mc *multipartCoordinator) rebuildState(ctx context.Context, uploadId, driverName, objectKey string, totalParts int) (*multipartState, error) {
	if uploadId == "" || driverName == "" || objectKey == "" || totalParts <= 0 {
		return nil, ErrInvalidConfig
	}
	plan, err := mc.manager.ResolveUploadExecutionPlan(driverName, 0, UploadModeMultipart)
	if err != nil {
		return nil, err
	}

	if plan.MultipartStrategy == MultipartStrategyLocalSpool && driverName != DriverLocal && mc.manager.localDriver != nil {
		parts, err := mc.manager.localDriver.ListParts(ctx, uploadId)
		if err == nil {
			state := newMultipartState(uploadId, DriverLocal, driverName, multipartModeLocalSpool, objectKey, totalParts, *plan)
			for _, part := range sortPartsByNumber(parts) {
				state.markPartUploaded(part.PartNumber, "", part)
			}
			return state, nil
		}
		if gerror.Code(err).Code() != CodeMultipartNotFound {
			return nil, err
		}
	}

	driver := mc.manager.Get(driverName)
	if driver == nil {
		return nil, ErrDriverNotFound
	}
	parts, err := driver.ListParts(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	state := newMultipartState(uploadId, driverName, driverName, multipartModeNative, objectKey, totalParts, *plan)
	for _, part := range sortPartsByNumber(parts) {
		state.markPartUploaded(part.PartNumber, "", part)
	}
	return state, nil
}

func toCompleteParts(state *multipartState) []CompletePart {
	if state == nil {
		return nil
	}
	return state.completeParts()
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
