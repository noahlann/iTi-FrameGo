package storager

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/gogf/gf/v2/frame/g"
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
	strategy := m.resolveMultipartStrategy(driverName)

	// local 驱动始终走原生分片
	if driverName == DriverLocal {
		strategy = MultipartStrategyNative
	}

	var (
		result *MultipartUpload
		err    error
		state  *multipartState
	)

	switch strategy {
	case MultipartStrategyLocalSpool:
		localDriver := m.Get(DriverLocal)
		result, err = localDriver.InitiateMultipartUpload(ctx, objectKey, opts...)
		if err != nil {
			return nil, err
		}
		state = newMultipartState(result.UploadId, DriverLocal, driverName, multipartModeLocalSpool, result.ObjectKey, totalParts)

	case MultipartStrategyNative:
		driver := m.Get(driverName)
		result, err = driver.InitiateMultipartUpload(ctx, objectKey, opts...)
		if err != nil {
			return nil, err
		}
		state = newMultipartState(result.UploadId, driverName, driverName, multipartModeNative, result.ObjectKey, totalParts)

	default: // auto: 优先原生，失败则回退 local_spool
		driver := m.Get(driverName)
		result, err = driver.InitiateMultipartUpload(ctx, objectKey, opts...)
		if err == nil {
			state = newMultipartState(result.UploadId, driverName, driverName, multipartModeNative, result.ObjectKey, totalParts)
			break
		}

		g.Log().Warningf(ctx, "驱动 %s 原生分片初始化失败，回退 local_spool: %v", driverName, err)
		localDriver := m.Get(DriverLocal)
		result, err = localDriver.InitiateMultipartUpload(ctx, objectKey, opts...)
		if err != nil {
			return nil, err
		}
		state = newMultipartState(result.UploadId, DriverLocal, driverName, multipartModeLocalSpool, result.ObjectKey, totalParts)
	}

	m.progressStore.save(result.UploadId, state)
	return result, nil
}

func (mc *multipartCoordinator) UploadPart(ctx context.Context, uploadId string, partNumber int,
	reader io.Reader, size int64) (*UploadPartStatus, error) {

	m := mc.manager
	state, ok := m.progressStore.load(uploadId)
	if !ok {
		return nil, ErrMultipartNotFound
	}
	if state.isPartUploaded(partNumber) {
		return nil, ErrPartAlreadyUploaded
	}

	driver := m.Get(state.driverName)
	partResult, err := driver.UploadPart(ctx, state.driverUploadId, partNumber, reader, size)
	if err != nil {
		return nil, err
	}

	state.uploadedParts = append(state.uploadedParts, *partResult)
	m.progressStore.save(uploadId, state)

	return &UploadPartStatus{
		Part:        *partResult,
		Progress:    state.calcProgress(),
		AllUploaded: state.allUploaded(),
		WaitParts:   state.waitParts(),
	}, nil
}

func (mc *multipartCoordinator) Complete(ctx context.Context, uploadId string) (objectKey string, err error) {
	m := mc.manager
	state, ok := m.progressStore.load(uploadId)
	if !ok {
		return "", ErrMultipartNotFound
	}

	if state.mode == multipartModeLocalSpool && state.targetDriver != DriverLocal {
		if m.localDriver == nil {
			return "", ErrDriverNotFound
		}

		// 首次 complete 先在本地完成分片合并；失败重试时复用本地临时文件。
		if state.spoolFilePath == "" {
			localDriver := m.Get(state.driverName)
			objectKey, err = localDriver.CompleteMultipartUpload(ctx, state.driverUploadId, toCompleteParts(state))
			if err != nil {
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
			return "", openErr
		}

		info, statErr := file.Stat()
		if statErr != nil {
			_ = file.Close()
			return "", statErr
		}

		targetDriver := m.Get(state.targetDriver)
		_, putErr := targetDriver.PutObject(ctx, file, WithObjectKey(objectKey), WithSize(info.Size()))
		_ = file.Close()
		if putErr != nil {
			return "", putErr
		}

		_ = GetTempFileManager().DeleteTempFile(state.spoolFilePath)
	} else {
		driver := m.Get(state.driverName)
		objectKey, err = driver.CompleteMultipartUpload(ctx, state.driverUploadId, toCompleteParts(state))
		if err != nil {
			return "", err
		}
	}

	m.progressStore.delete(uploadId)
	return objectKey, nil
}

func (mc *multipartCoordinator) Abort(ctx context.Context, uploadId string) error {
	m := mc.manager
	state, ok := m.progressStore.load(uploadId)
	if !ok {
		return nil
	}

	driver := m.Get(state.driverName)
	err := driver.AbortMultipartUpload(ctx, state.driverUploadId)
	if err != nil {
		return err
	}
	if state.spoolFilePath != "" {
		_ = GetTempFileManager().DeleteTempFile(state.spoolFilePath)
	}

	m.progressStore.delete(uploadId)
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

func toCompleteParts(state *multipartState) []CompletePart {
	parts := make([]CompletePart, 0, len(state.uploadedParts))
	for _, p := range state.uploadedParts {
		parts = append(parts, CompletePart{
			PartNumber: p.PartNumber,
			ETag:       p.ETag,
		})
	}
	return parts
}
