package nos

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/storager"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/commondto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/crypto"
	"iTi-FrameGo/utility/errs"
	uhttp "iTi-FrameGo/utility/http"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

type sNos struct {
	sessions  *uploadSessionManager
	hashLocks *hashCommitLocker
	verifier  *blobVerifier
}

const nosAuthorizedShareSessionKey = "nos.authorized.shares"

type resolvedObjectResource struct {
	Object   *entity.NosObject
	Revision *entity.NosObjectRevision
	Blob     *entity.NosBlob
	Storage  *entity.NosBlobStorage
}

type reusableMultipartSession struct {
	session      *nosUploadSession
	progress     *storager.UploadProgress
	directUpload *storager.DirectMultipartUpload
}

type preparedUpload struct {
	Filename       string
	Name           string
	Ext            string
	Size           int64
	Kind           string
	MimeType       string
	Sha256         string
	TempPath       string
	Blob           *entity.NosBlob
	Storage        *entity.NosBlobStorage
	Driver         string
	DuplicatedBlob bool
}

func init() {
	service.RegisterNos(New())
}

func New() *sNos {
	service := &sNos{
		sessions:  newUploadSessionManager(24 * time.Hour),
		hashLocks: &hashCommitLocker{},
	}
	service.verifier = newBlobVerifier(service, 2, 128)
	return service
}

func (s *sNos) UploadObjects(ctx context.Context, files []*multipart.FileHeader, in *commondto.NosObjectUploadInp) (*commondto.NosObjectUploadModel, error) {
	if len(files) == 0 {
		return nil, gerror.NewCode(ierrs.ErrNosFileRequired)
	}
	if in == nil {
		in = &commondto.NosObjectUploadInp{}
	}
	driverName, err := s.resolveUploadDriver(ctx, in.Driver)
	if err != nil {
		return nil, err
	}
	ownerID, err := s.resolveOwnerID(ctx)
	if err != nil {
		return nil, err
	}
	virtualPath, err := s.normalizeVirtualPath(ctx, in.VirtualPath)
	if err != nil {
		return nil, err
	}
	result := &commondto.NosObjectUploadModel{Items: make([]*commondto.NosObjectUploadItem, 0, len(files))}
	for _, content := range files {
		prepared, prepErr := s.prepareUploadFromFileHeader(ctx, content, driverName)
		if prepErr != nil {
			return nil, prepErr
		}
		item, applyErr := s.createOrOverwriteBySlot(ctx, ownerID, virtualPath, prepared, in)
		prepared.cleanup()
		if applyErr != nil {
			return nil, applyErr
		}
		result.Items = append(result.Items, item)
	}
	return result, nil
}

func (s *sNos) PreflightObjectUpload(ctx context.Context, in *commondto.NosObjectPreflightInp) (*commondto.NosObjectPreflightModel, error) {
	if in == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	fileSha256, err := normalizeSha256(in.Sha256)
	if err != nil {
		return nil, err
	}
	if _, err = s.resolveUploadDriver(ctx, in.Driver); err != nil {
		return nil, err
	}
	ownerID, err := s.resolveOwnerID(ctx)
	if err != nil {
		return nil, err
	}
	virtualPath, err := s.normalizeVirtualPath(ctx, in.VirtualPath)
	if err != nil {
		return nil, err
	}
	name, ext := splitFilename(in.Filename)
	if in.TargetObjectId != "" {
		obj, objErr := s.getActiveObjectByID(ctx, in.TargetObjectId)
		if objErr != nil {
			return nil, objErr
		}
		name = obj.Name
		ext = obj.Ext
		virtualPath = obj.VirtualPath
		ownerID = obj.OwnerId
	}
	if fileSha256 != "" {
		blob, storage, findErr := s.findBlobBySha256(ctx, fileSha256)
		if findErr != nil {
			return nil, findErr
		}
		if blob != nil && storage != nil && blob.Size == in.Size {
			item, instantErr := s.applyInstantUploadByBlob(ctx, ownerID, virtualPath, name, ext, in.TargetObjectId, in.Tags, in.Visibility, blob, storage)
			if instantErr != nil {
				return nil, instantErr
			}
			return &commondto.NosObjectPreflightModel{
				InstantUpload: true,
				File:          item,
			}, nil
		}
	}
	return &commondto.NosObjectPreflightModel{InstantUpload: false}, nil
}

func (s *sNos) OverwriteObject(ctx context.Context, objectId string, content *multipart.FileHeader) (*commondto.NosObjectUploadItem, error) {
	if objectId == "" || content == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	driverName, err := s.resolveUploadDriver(ctx, "")
	if err != nil {
		return nil, err
	}
	prepared, err := s.prepareUploadFromFileHeader(ctx, content, driverName)
	if err != nil {
		return nil, err
	}
	defer prepared.cleanup()
	return s.overwriteObjectWithPrepared(ctx, objectId, prepared)
}

func (s *sNos) InitiateMultipart(ctx context.Context, in *commondto.NosMultipartInitiateInp) (*commondto.NosMultipartInitiateModel, error) {
	if in == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	fileSha256, err := normalizeSha256(in.Sha256)
	if err != nil {
		return nil, err
	}
	driverName, err := s.resolveUploadDriver(ctx, in.Driver)
	if err != nil {
		return nil, err
	}
	ownerID, err := s.resolveOwnerID(ctx)
	if err != nil {
		return nil, err
	}
	virtualPath, err := s.normalizeVirtualPath(ctx, in.VirtualPath)
	if err != nil {
		return nil, err
	}
	operation := "create"
	name, ext := splitFilename(in.Filename)
	if in.TargetObjectId != "" {
		operation = "overwrite"
		obj, objErr := s.getActiveObjectByID(ctx, in.TargetObjectId)
		if objErr != nil {
			return nil, objErr
		}
		name = obj.Name
		ext = obj.Ext
		virtualPath = obj.VirtualPath
		ownerID = obj.OwnerId
	}
	if fileSha256 != "" {
		blob, storage, findErr := s.findBlobBySha256(ctx, fileSha256)
		if findErr != nil {
			return nil, findErr
		}
		if blob != nil && storage != nil {
			item, instantErr := s.instantUploadByBlob(ctx, ownerID, virtualPath, name, ext, in, blob, storage)
			if instantErr != nil {
				return nil, instantErr
			}
			return &commondto.NosMultipartInitiateModel{
				Status:         uploadSessionStateCompleted,
				Mode:           storager.UploadModeInstant,
				Provider:       driverName,
				ChunkSize:      in.Size,
				TotalParts:     1,
				UploadedParts:  []int{},
				UploadedChunks: []int{},
				InstantUpload:  true,
				File:           item,
			}, nil
		}
	}

	manager := storager.GetManager()
	decision, err := manager.ResolveUploadSessionDecision(driverName, in.Size, in.TransportMode)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageOperationFailed, err)
	}
	if decision.Mode == storager.UploadModeDirectMultipart && fileSha256 == "" {
		return nil, errs.New(ierrs.ErrNosParameterInvalid, "sha256 is required for direct multipart uploads")
	}
	if fileSha256 != "" {
		reusable, resumeErr := s.findReusableUploadSession(
			ctx,
			ownerID,
			operation,
			in.TransportMode,
			virtualPath,
			name,
			ext,
			driverName,
			in.TargetObjectId,
			fileSha256,
			in.Size,
			decision,
		)
		if resumeErr != nil {
			return nil, resumeErr
		}
		if reusable != nil {
			return s.buildReusableInitiateResponse(reusable), nil
		}
	}

	objectKey := buildPhysicalObjectKey(ext)
	createdBy := token.UserId(ctx)
	if createdBy == "" {
		createdBy = ownerID
	}
	session := &nosUploadSession{
		UploadId:       guid.S(),
		Operation:      operation,
		UploadMode:     decision.Mode,
		RelayTransport: decision.RelayTransport,
		TargetObjectId: gconv.String(in.TargetObjectId),
		OwnerId:        ownerID,
		VirtualPath:    virtualPath,
		Tags:           normalizeTags(in.Tags),
		Visibility:     normalizeVisibility(in.Visibility),
		Name:           name,
		Ext:            ext,
		Driver:         driverName,
		Provider:       decision.Provider,
		Sha256:         fileSha256,
		ObjectKey:      objectKey,
		Filename:       in.Filename,
		FileSize:       in.Size,
		ChunkSize:      decision.ChunkSize,
		TotalParts:     decision.TotalParts,
		Status:         uploadSessionStateInitiated,
		CreatedBy:      createdBy,
	}

	response := &commondto.NosMultipartInitiateModel{
		UploadId:       session.UploadId,
		ObjectKey:      objectKey,
		Status:         uploadSessionStateInitiated,
		Mode:           decision.Mode,
		Provider:       decision.Provider,
		RelayTransport: decision.RelayTransport,
		ChunkSize:      decision.ChunkSize,
		TotalParts:     decision.TotalParts,
		UploadedParts:  []int{},
		UploadedChunks: []int{},
		HashRequired:   decision.HashRequired,
		Headers:        map[string]string{},
		Credential:     map[string]any{},
		UploadUrls:     []string{},
	}

	switch decision.Mode {
	case storager.UploadModeRelaySingle:
		session.ObjectKey = objectKey

	case storager.UploadModeRelayChunked:
		managed, managedErr := manager.InitiateManagedMultipartUpload(
			ctx,
			objectKey,
			decision.TotalParts,
			driverName,
			storager.WithObjectKey(objectKey),
			storager.WithSize(in.Size),
			storager.WithContentType(storager.GetFileMimeType(ext)),
		)
		if managedErr != nil {
			return nil, errs.Wrap(ierrs.ErrNosStorageOperationFailed, managedErr)
		}
		session.ObjectKey = managed.ObjectKey
		session.DriverUploadId = managed.UploadId
		session.ExecutionPlan = managed.ExecutionPlan

	case storager.UploadModeDirectMultipart:
		driver, driverErr := getStorageDriver(driverName)
		if driverErr != nil {
			return nil, driverErr
		}
		directDriver, ok := driver.(storager.DirectMultipartDriver)
		if !ok {
			return nil, errs.New(ierrs.ErrNosStorageOperationFailed, "driver does not support direct multipart")
		}
		directUpload, directErr := directDriver.CreateDirectMultipartUpload(
			ctx,
			objectKey,
			decision.ChunkSize,
			decision.TotalParts,
			storager.WithObjectKey(objectKey),
			storager.WithSize(in.Size),
			storager.WithContentType(storager.GetFileMimeType(ext)),
		)
		if directErr != nil {
			return nil, errs.Wrap(ierrs.ErrNosStorageOperationFailed, directErr)
		}
		session.ObjectKey = directUpload.ObjectKey
		session.DriverUploadId = directUpload.UploadId
		session.ProviderUploadId = directUpload.ProviderUpload
		response.UploadUrls = directUpload.UploadURLs
		response.Headers = directUpload.Headers
		response.Credential = directUpload.Credential
		if len(directUpload.UploadedParts) > 0 {
			response.UploadedParts = progressPartNumbersFromResults(directUpload.UploadedParts)
			response.UploadedChunks = chunkIndexesFromResults(directUpload.UploadedParts)
		}

	default:
		return nil, errs.New(ierrs.ErrNosStorageOperationFailed, "unsupported upload mode")
	}

	s.sessions.save(session)
	response.ObjectKey = session.ObjectKey
	return response, nil
}

func (s *sNos) UploadSessionContent(ctx context.Context, uploadId string, content *multipart.FileHeader) (*commondto.NosMultipartCompleteModel, error) {
	if uploadId == "" || content == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	source, err := content.Open()
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	defer source.Close()
	return s.uploadSessionContentFromReader(ctx, uploadId, source, content.Size, content.Header.Get("Content-Type"))
}

func (s *sNos) UploadSessionContentStream(ctx context.Context, uploadId string, reader io.Reader, size int64, contentType string) (*commondto.NosMultipartCompleteModel, error) {
	if uploadId == "" || reader == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	if size <= 0 {
		return nil, errs.New(ierrs.ErrNosParameterInvalid, "stream upload size is required")
	}
	return s.uploadSessionContentFromReader(ctx, uploadId, reader, size, contentType)
}

func (s *sNos) uploadSessionContentFromReader(ctx context.Context, uploadId string, reader io.Reader, size int64, contentType string) (*commondto.NosMultipartCompleteModel, error) {
	session, err := s.getUploadSession(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	if session.UploadMode != storager.UploadModeRelaySingle {
		return nil, errs.New(ierrs.ErrNosParameterInvalid, "upload session does not accept single relay content")
	}
	session, err = s.beginRelaySingleSessionUpload(uploadId)
	if err != nil {
		return nil, err
	}
	driver, err := getStorageDriver(session.Driver)
	if err != nil {
		_, _ = s.failUploadSession(uploadId)
		return nil, err
	}
	if contentType == "" || contentType == "application/octet-stream" {
		contentType = storager.GetFileMimeType(session.Ext)
	}
	hasher := sha256.New()
	counter := &byteCounter{}
	teeReader := io.TeeReader(reader, io.MultiWriter(hasher, counter))
	storageKey, err := driver.PutObject(
		ctx,
		teeReader,
		storager.WithObjectKey(session.ObjectKey),
		storager.WithSize(size),
		storager.WithContentType(contentType),
	)
	if err != nil {
		_, _ = s.failUploadSession(uploadId)
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	actualSha256 := hex.EncodeToString(hasher.Sum(nil))
	actualSize := counter.Size()
	if session.Sha256 != "" && !strings.EqualFold(session.Sha256, actualSha256) {
		_, _ = s.failUploadSession(uploadId)
		_ = s.deletePhysicalObject(ctx, session.Driver, storageKey)
		return nil, gerror.NewCode(ierrs.ErrNosHashMismatch)
	}
	blob, storage, duplicatedBlob, err := s.ensureVerifiedBlobFromKnownHash(
		ctx,
		session.Driver,
		storageKey,
		session.Filename,
		actualSize,
		actualSha256,
		buildStorageMeta(session.UploadMode, session.ProviderUploadId, "", 1, asyncVerifyStateVerified),
	)
	if err != nil {
		_, _ = s.failUploadSession(uploadId)
		return nil, err
	}
	var item *commondto.NosObjectUploadItem
	if session.Operation == "overwrite" && session.TargetObjectId != "" {
		item, err = s.overwriteObjectWithBlob(ctx, session.TargetObjectId, blob, storage, duplicatedBlob)
	} else {
		item, err = s.createOrOverwriteBySession(ctx, session, blob, storage, duplicatedBlob)
	}
	if err != nil {
		_, _ = s.failUploadSession(uploadId)
		return nil, err
	}
	session, _ = s.finishUploadSession(uploadId)
	_, _ = s.sessions.update(uploadId, func(runtime *nosUploadSession) {
		runtime.Sha256 = actualSha256
		runtime.FileSize = actualSize
	})
	return &commondto.NosMultipartCompleteModel{
		UploadId:     uploadId,
		ObjectId:     item.ObjectId,
		VersionNo:    item.VersionNo,
		BlobId:       item.BlobId,
		ObjectKey:    item.StorageKey,
		Sha256:       blob.Sha256,
		HashVerified: blob.HashVerified == 1,
		Noop:         item.Noop,
	}, nil
}

func (s *sNos) UploadMultipartPart(ctx context.Context, in *commondto.NosMultipartUploadPartInp, content *multipart.FileHeader) (*commondto.NosMultipartUploadPartModel, error) {
	if in == nil || in.UploadId == "" || in.PartNumber <= 0 || content == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	source, err := content.Open()
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	defer source.Close()
	return s.uploadMultipartPartFromReader(ctx, in, source)
}

func (s *sNos) UploadMultipartPartStream(ctx context.Context, in *commondto.NosMultipartUploadPartInp, reader io.Reader, size int64) (*commondto.NosMultipartUploadPartModel, error) {
	if in == nil || in.UploadId == "" || in.PartNumber <= 0 || reader == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	if size > 0 {
		in.Size = size
	}
	if in.Size <= 0 {
		return nil, errs.New(ierrs.ErrNosParameterInvalid, "stream upload part size is required")
	}
	return s.uploadMultipartPartFromReader(ctx, in, reader)
}

func (s *sNos) uploadMultipartPartFromReader(ctx context.Context, in *commondto.NosMultipartUploadPartInp, reader io.Reader) (*commondto.NosMultipartUploadPartModel, error) {
	partSha256, err := normalizeSha256(in.Sha256)
	if err != nil {
		return nil, err
	}
	session, err := s.getUploadSession(ctx, in.UploadId)
	if err != nil {
		return nil, err
	}
	if session.UploadMode != storager.UploadModeRelayChunked {
		return nil, errs.New(ierrs.ErrNosParameterInvalid, "upload session does not accept relay chunk uploads")
	}
	if _, err = s.touchRelayChunkUploadSession(in.UploadId); err != nil {
		return nil, err
	}
	spoolStartedAt := time.Now()
	tempPath, actualSize, actualSha256, err := s.spoolReaderToTempFile(reader, true)
	if err != nil {
		return nil, err
	}
	spoolDuration := time.Since(spoolStartedAt)
	defer func() {
		_ = os.Remove(tempPath)
	}()
	if actualSize <= 0 {
		return nil, gerror.NewCode(ierrs.ErrNosFileRequired)
	}
	if partSha256 != "" && !strings.EqualFold(actualSha256, partSha256) {
		return nil, gerror.NewCode(ierrs.ErrNosHashMismatch)
	}
	size := in.Size
	if size <= 0 {
		size = actualSize
	}
	manager := storager.GetManager()
	uploadStartedAt := time.Now()
	status, err := s.uploadManagedPartFromTempFile(ctx, manager, session.DriverUploadId, in.PartNumber, tempPath, size, actualSha256)
	uploadDuration := time.Since(uploadStartedAt)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	if status == nil {
		return nil, errs.New(ierrs.ErrNosStorageUploadFailed, "multipart upload returned empty status")
	}
	g.Log().Debugf(
		ctx,
		"nos multipart upload part sessionId=%s driverUploadId=%s part=%d size=%d spoolMs=%d uploadMs=%d progress=%.2f allUploaded=%t waitParts=%v",
		in.UploadId,
		session.DriverUploadId,
		in.PartNumber,
		size,
		spoolDuration.Milliseconds(),
		uploadDuration.Milliseconds(),
		status.Progress,
		status.AllUploaded,
		status.WaitParts,
	)
	return &commondto.NosMultipartUploadPartModel{
		UploadId:    in.UploadId,
		PartNumber:  status.Part.PartNumber,
		ETag:        status.Part.ETag,
		Progress:    status.Progress,
		AllUploaded: status.AllUploaded,
	}, nil
}

func (s *sNos) spoolMultipartPart(content *multipart.FileHeader, calculateHash bool) (string, int64, string, error) {
	src, err := content.Open()
	if err != nil {
		return "", 0, "", errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	defer src.Close()
	return s.spoolReaderToTempFile(src, calculateHash)
}

func (s *sNos) spoolReaderToTempFile(src io.Reader, calculateHash bool) (string, int64, string, error) {
	tmpFile, err := os.CreateTemp("", "nos-part-*")
	if err != nil {
		return "", 0, "", errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	defer tmpFile.Close()

	var (
		written int64
		shaHex  string
	)
	if calculateHash {
		hasher := sha256.New()
		written, err = io.Copy(io.MultiWriter(tmpFile, hasher), src)
		if err == nil {
			shaHex = hex.EncodeToString(hasher.Sum(nil))
		}
	} else {
		written, err = io.Copy(tmpFile, src)
	}
	if err != nil {
		_ = os.Remove(tmpFile.Name())
		return "", 0, "", errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	return tmpFile.Name(), written, shaHex, nil
}

func (s *sNos) uploadManagedPartFromTempFile(
	ctx context.Context,
	manager *storager.Manager,
	uploadId string,
	partNumber int,
	tempPath string,
	size int64,
	fingerprint string,
) (*storager.UploadPartStatus, error) {
	file, err := os.Open(tempPath)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	defer file.Close()
	return manager.UploadManagedPart(ctx, uploadId, partNumber, file, size, fingerprint)
}

func (s *sNos) GetMultipartProgress(ctx context.Context, uploadId string) (any, error) {
	session, err := s.getUploadSession(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	if session.UploadMode == storager.UploadModeDirectMultipart {
		driver, driverErr := getStorageDriver(session.Driver)
		if driverErr != nil {
			return nil, driverErr
		}
		parts, listErr := driver.ListParts(ctx, session.DriverUploadId)
		if listErr != nil {
			return nil, errs.Wrap(ierrs.ErrNosStorageOperationFailed, listErr)
		}
		return g.Map{
			"mode":           session.UploadMode,
			"uploadId":       session.UploadId,
			"driverUploadId": session.DriverUploadId,
			"totalParts":     session.TotalParts,
			"uploadedParts":  parts,
		}, nil
	}
	manager := storager.GetManager()
	progress, err := manager.GetManagedUploadProgress(ctx, session.DriverUploadId)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageOperationFailed, err)
	}
	return progress, nil
}

func (s *sNos) CompleteMultipart(ctx context.Context, in *commondto.NosMultipartCompleteInp) (*commondto.NosMultipartCompleteModel, error) {
	if in == nil || in.UploadId == "" {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	completedStartedAt := time.Now()
	session, err := s.getUploadSession(ctx, in.UploadId)
	if err != nil {
		return nil, err
	}
	if session.UploadMode == storager.UploadModeRelaySingle {
		return nil, errs.New(ierrs.ErrNosParameterInvalid, "relay single uploads complete on content upload")
	}
	session, previousStatus, err := s.beginCompleteUploadSession(in.UploadId)
	if err != nil {
		return nil, err
	}
	manager := storager.GetManager()
	progress, _ := manager.GetManagedUploadProgress(ctx, session.DriverUploadId)
	uploadedParts := 0
	waitParts := []int{}
	if progress != nil {
		uploadedParts = len(progress.UploadedParts)
		waitParts = append(waitParts, progress.WaitParts...)
	}
	g.Log().Infof(
		ctx,
		"nos multipart complete start uploadId=%s driver=%s totalParts=%d uploadedParts=%d waitParts=%v",
		in.UploadId,
		session.Driver,
		session.TotalParts,
		uploadedParts,
		waitParts,
	)
	var objectKey string
	storageMeta := buildStorageMeta(session.UploadMode, session.ProviderUploadId, "", session.TotalParts, asyncVerifyStateVerified)
	var (
		blob           *entity.NosBlob
		storage        *entity.NosBlobStorage
		duplicatedBlob bool
		providerDone   bool
	)
	if session.UploadMode == storager.UploadModeRelayChunked {
		objectKey, err = manager.CompleteManagedMultipartUpload(ctx, session.DriverUploadId)
		if err != nil {
			_, _ = s.rollbackUploadSession(in.UploadId, uploadSessionStateCompleting, previousStatus)
			g.Log().Errorf(
				ctx,
				"nos multipart complete failed uploadId=%s driver=%s totalParts=%d uploadedParts=%d waitParts=%v completeMs=%d error=%v",
				in.UploadId,
				session.Driver,
				session.TotalParts,
				uploadedParts,
				waitParts,
				time.Since(completedStartedAt).Milliseconds(),
				err,
			)
			return nil, errs.Wrap(ierrs.ErrNosStorageMergeFailed, err)
		}
		providerDone = true
		blob, storage, duplicatedBlob, err = s.ensureBlobFromStoredObject(ctx, session.Driver, objectKey, session.Filename, storageMeta)
		if err != nil {
			_, _ = s.failUploadSession(in.UploadId)
			return nil, err
		}
		if session.Sha256 != "" && !strings.EqualFold(session.Sha256, blob.Sha256) {
			_, _ = s.failUploadSession(in.UploadId)
			g.Log().Errorf(
				ctx,
				"nos multipart complete hash mismatch uploadId=%s driver=%s expectedSha256=%s actualSha256=%s totalParts=%d completeMs=%d",
				in.UploadId,
				session.Driver,
				session.Sha256,
				blob.Sha256,
				session.TotalParts,
				time.Since(completedStartedAt).Milliseconds(),
			)
			return nil, gerror.NewCode(ierrs.ErrNosHashMismatch)
		}
	} else {
		driver, driverErr := getStorageDriver(session.Driver)
		if driverErr != nil {
			_, _ = s.rollbackUploadSession(in.UploadId, uploadSessionStateCompleting, previousStatus)
			return nil, driverErr
		}
		completeParts, partErr := s.resolveDirectCompleteParts(ctx, session, in.Parts)
		if partErr != nil {
			_, _ = s.rollbackUploadSession(in.UploadId, uploadSessionStateCompleting, previousStatus)
			return nil, partErr
		}
		objectKey, err = driver.CompleteMultipartUpload(ctx, session.DriverUploadId, completeParts)
		if err != nil {
			_, _ = s.rollbackUploadSession(in.UploadId, uploadSessionStateCompleting, previousStatus)
			return nil, errs.Wrap(ierrs.ErrNosStorageMergeFailed, err)
		}
		providerDone = true
		storageMeta = buildStorageMeta(session.UploadMode, session.ProviderUploadId, "", session.TotalParts, asyncVerifyStatePending)
		blob, storage, duplicatedBlob, err = s.ensurePendingBlobFromKnownHash(ctx, session.Driver, objectKey, session.Filename, session.FileSize, session.Sha256, storageMeta)
		if err != nil {
			if providerDone {
				_, _ = s.failUploadSession(in.UploadId)
			} else {
				_, _ = s.rollbackUploadSession(in.UploadId, uploadSessionStateCompleting, previousStatus)
			}
			return nil, err
		}
	}
	var item *commondto.NosObjectUploadItem
	if session.Operation == "overwrite" && session.TargetObjectId != "" {
		item, err = s.overwriteObjectWithBlob(ctx, session.TargetObjectId, blob, storage, duplicatedBlob)
	} else {
		item, err = s.createOrOverwriteBySession(ctx, session, blob, storage, duplicatedBlob)
	}
	if err != nil {
		if providerDone {
			_, _ = s.failUploadSession(in.UploadId)
		} else {
			_, _ = s.rollbackUploadSession(in.UploadId, uploadSessionStateCompleting, previousStatus)
		}
		return nil, err
	}
	if completedSession, finishErr := s.finishUploadSession(in.UploadId); finishErr == nil && completedSession != nil {
		session = completedSession
	}
	if session != nil {
		_, _ = s.sessions.update(in.UploadId, func(runtime *nosUploadSession) {
			runtime.Sha256 = blob.Sha256
		})
	}
	if session != nil && storage != nil && blob.HashVerified == 0 &&
		(session.ExecutionPlan.EnqueueAsyncVerify || session.UploadMode == storager.UploadModeDirectMultipart) {
		s.verifier.enqueue(blobVerifyJob{
			BlobID:         blob.Id,
			StorageID:      storage.Id,
			Driver:         storage.Driver,
			StorageKey:     storage.StorageKey,
			ExpectedSha256: blob.Sha256,
		})
	}
	g.Log().Infof(
		ctx,
		"nos multipart complete success uploadId=%s driver=%s totalParts=%d uploadedParts=%d completeMs=%d objectId=%s objectKey=%s sha256=%s",
		in.UploadId,
		session.Driver,
		session.TotalParts,
		uploadedParts,
		time.Since(completedStartedAt).Milliseconds(),
		item.ObjectId,
		item.StorageKey,
		blob.Sha256,
	)
	return &commondto.NosMultipartCompleteModel{
		UploadId:     in.UploadId,
		ObjectId:     item.ObjectId,
		VersionNo:    item.VersionNo,
		BlobId:       item.BlobId,
		ObjectKey:    item.StorageKey,
		Sha256:       blob.Sha256,
		HashVerified: blob.HashVerified == 1,
		Noop:         item.Noop,
	}, nil
}

func (s *sNos) AbortMultipart(ctx context.Context, uploadId string) error {
	if uploadId == "" {
		return gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	session, err := s.getUploadSession(ctx, uploadId)
	if err != nil {
		return err
	}
	session, previousStatus, err := s.beginAbortUploadSession(uploadId)
	if err != nil {
		return err
	}
	manager := storager.GetManager()
	switch session.UploadMode {
	case storager.UploadModeRelayChunked:
		err = manager.AbortManagedMultipartUpload(ctx, session.DriverUploadId)
		if err != nil {
			_, _ = s.rollbackUploadSession(uploadId, uploadSessionStateAborting, previousStatus)
			return errs.Wrap(ierrs.ErrNosStorageOperationFailed, err)
		}
	case storager.UploadModeDirectMultipart:
		driver, driverErr := getStorageDriver(session.Driver)
		if driverErr != nil {
			_, _ = s.rollbackUploadSession(uploadId, uploadSessionStateAborting, previousStatus)
			return driverErr
		}
		if err = driver.AbortMultipartUpload(ctx, session.DriverUploadId); err != nil {
			_, _ = s.rollbackUploadSession(uploadId, uploadSessionStateAborting, previousStatus)
			return errs.Wrap(ierrs.ErrNosStorageOperationFailed, err)
		}
	}
	_, _ = s.finishAbortedUploadSession(uploadId)
	return nil
}

func (s *sNos) GetObjectContent(ctx context.Context, objectId string, versionNo int) ([]byte, *entity.NosObject, *entity.NosBlob, error) {
	resource, err := s.resolveReadableBinaryResource(ctx, objectId, versionNo)
	if err != nil {
		return nil, nil, nil, err
	}
	content, err := s.getBlobContent(ctx, resource.Blob.Id)
	if err != nil {
		return nil, nil, nil, err
	}
	return content, resource.Object, resource.Blob, nil
}

func (s *sNos) GetObjectURL(ctx context.Context, in *commondto.NosObjectURLInp) (*commondto.NosObjectURLModel, error) {
	if in == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	resource, err := s.resolveReadableResource(ctx, in.ObjectId, in.VersionNo)
	if err != nil {
		return nil, err
	}
	driver, err := getStorageDriver(resource.Storage.Driver)
	if err != nil {
		return nil, err
	}
	accessType := normalizeObjectURLAccessType(in.AccessType, resource.Object.Visibility)
	url, err := driver.GetObjectURL(ctx, resource.Storage.StorageKey,
		storager.WithAccessType(accessType),
		storager.WithExpireSeconds(in.ExpireSeconds),
	)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageOperationFailed, err)
	}
	resolvedVersion := resource.Revision.VersionNo
	if in.VersionNo == 0 {
		resolvedVersion = resource.Object.CurrentVersionNo
	}

	baseAddr := strings.TrimRight(uhttp.GetAddr(ctx), "/")
	filename := buildFilename(resource.Object.Name, resource.Object.Ext)
	previewURL := s.buildAbsoluteObjectActionURL(baseAddr, resource.Object.Id, "preview", resolvedVersion, nil)
	downloadURL := s.buildAbsoluteObjectActionURL(baseAddr, resource.Object.Id, "download", resolvedVersion, map[string]string{"filename": filename})
	thumbnailURL := s.buildAbsoluteObjectActionURL(baseAddr, resource.Object.Id, "thumbnail", resolvedVersion, nil)
	if accessType == "private" {
		previewURL = url
		downloadURL = url
		thumbnailURL = url
	}

	return &commondto.NosObjectURLModel{
		ObjectId:     resource.Object.Id,
		VersionNo:    resolvedVersion,
		URL:          url,
		PreviewURL:   previewURL,
		DownloadURL:  downloadURL,
		ThumbnailURL: thumbnailURL,
	}, nil
}

func (s *sNos) GetObjectThumbnail(ctx context.Context, objectId string, versionNo, width, height, quality int) ([]byte, string, *entity.NosObject, *entity.NosBlob, error) {
	resource, err := s.resolveReadableBinaryResource(ctx, objectId, versionNo)
	if err != nil {
		return nil, "", nil, nil, err
	}
	if !s.isSupportedThumbnailType(resource.Blob.Kind) {
		return nil, "", nil, nil, gerror.NewCode(ierrs.ErrNosThumbnailUnsupported)
	}
	content, err := s.getBlobContent(ctx, resource.Blob.Id)
	if err != nil {
		return nil, "", nil, nil, err
	}
	if resource.Blob.Kind == storager.KindVideo {
		thumb, mimeType, thumbErr := s.extractVideoFrame(content, width, height, quality)
		return thumb, mimeType, resource.Object, resource.Blob, thumbErr
	}
	thumb, mimeType, thumbErr := s.resizeImage(content, resource.Blob.Ext, width, height, quality)
	return thumb, mimeType, resource.Object, resource.Blob, thumbErr
}

func (s *sNos) AccessShare(ctx context.Context, shareCode, password string) (*commondto.NosShareAccessModel, error) {
	if shareCode == "" {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	shareCols := dao.NosShare.Columns()
	var share *entity.NosShare
	if err := dao.NosShare.Ctx(ctx).
		Where(shareCols.ShareCode, shareCode).
		Where(shareCols.Status, consts.NosShareStatusActive).
		Scan(&share); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if share == nil {
		return nil, gerror.NewCode(ierrs.ErrNosShareNotFound)
	}
	if share.ExpiresAt != nil && share.ExpiresAt.Before(gtime.Now()) {
		return nil, gerror.NewCode(ierrs.ErrNosShareExpired)
	}
	if share.MaxAccess > 0 && share.CurrentAccess >= share.MaxAccess {
		return nil, gerror.NewCode(ierrs.ErrNosShareAccessLimit)
	}
	if share.PasswordHash != "" {
		ok, err := crypto.VerifyPassword(password, share.PasswordHash)
		if err != nil {
			return nil, errs.Wrap(ierrs.ErrNosParameterInvalid, err)
		}
		if !ok {
			return nil, gerror.NewCode(ierrs.ErrNosSharePasswordInvalid)
		}
	}
	var items []*entity.NosShareItem
	if err := dao.NosShareItem.Ctx(ctx).Where(dao.NosShareItem.Columns().ShareId, share.Id).Scan(&items); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	objects := make([]*commondto.NosObjectLite, 0, len(items))
	for _, item := range items {
		obj, err := s.getActiveObjectByID(ctx, item.ObjectId)
		if err != nil || obj == nil {
			continue
		}
		filename := buildFilename(obj.Name, obj.Ext)
		base := fmt.Sprintf("/nos/objects/%s", obj.Id)
		download := ""
		if share.AllowDownload == 1 {
			download = base + "/download"
		}
		objects = append(objects, &commondto.NosObjectLite{
			ObjectId:       obj.Id,
			Name:           obj.Name,
			Ext:            obj.Ext,
			Filename:       filename,
			MimeType:       obj.CurrentMimeType,
			FileSize:       obj.CurrentSize,
			CurrentVersion: obj.CurrentVersionNo,
			Preview:        base + "/preview",
			Download:       download,
			Thumbnail:      base + "/thumbnail",
		})
	}
	s.authorizeShareSession(ctx, share.Id)
	_, _ = dao.NosShare.Ctx(ctx).Where(shareCols.Id, share.Id).Data(g.Map{shareCols.CurrentAccess: share.CurrentAccess + 1, shareCols.UpdatedAt: gtime.Now()}).Update()
	return &commondto.NosShareAccessModel{ShareCode: share.ShareCode, Objects: objects}, nil
}

func (s *sNos) prepareUploadFromFileHeader(ctx context.Context, file *multipart.FileHeader, desiredDriver string) (*preparedUpload, error) {
	if file == nil {
		return nil, gerror.NewCode(ierrs.ErrNosFileRequired)
	}
	src, err := file.Open()
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	defer src.Close()
	filename := filepath.Base(file.Filename)
	name, ext := splitFilename(filename)
	mimeType := storager.GetFileMimeType(ext)
	objectKey := buildPhysicalObjectKey(ext)
	hasher := sha256.New()
	teeReader := io.TeeReader(src, hasher)
	size := file.Size
	if size <= 0 {
		size = -1
	}
	driver, err := getStorageDriver(desiredDriver)
	if err != nil {
		return nil, err
	}
	storageKey, err := driver.PutObject(ctx, teeReader,
		storager.WithObjectKey(objectKey),
		storager.WithSize(size),
		storager.WithContentType(mimeType),
	)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	shaValue := hex.EncodeToString(hasher.Sum(nil))
	if size < 0 {
		size = file.Size
	}
	prepared := &preparedUpload{
		Filename: filename,
		Name:     name,
		Ext:      ext,
		Size:     size,
		Kind:     storager.GetFileKind(ext),
		MimeType: mimeType,
		Sha256:   shaValue,
	}
	blob, storage, duplicatedBlob, err := s.ensureVerifiedBlobFromKnownHash(
		ctx,
		desiredDriver,
		storageKey,
		filename,
		size,
		shaValue,
		buildStorageMeta(storager.UploadModeSinglePut, "", "", 1, asyncVerifyStateVerified),
	)
	if err != nil {
		_ = s.deletePhysicalObject(ctx, desiredDriver, storageKey)
		return nil, err
	}
	prepared.Blob = blob
	prepared.Storage = storage
	prepared.Driver = storage.Driver
	prepared.DuplicatedBlob = duplicatedBlob
	return prepared, nil
}

func (s *sNos) ensureBlobForPreparedUpload(ctx context.Context, prepared *preparedUpload, desiredDriver string) error {
	blob, storage, err := s.findBlobBySha256(ctx, prepared.Sha256)
	if err != nil {
		return err
	}
	if blob != nil && storage != nil {
		prepared.Blob = blob
		prepared.Storage = storage
		prepared.Driver = storage.Driver
		prepared.DuplicatedBlob = true
		return nil
	}
	newStorage, err := s.uploadTempFileToDriver(ctx, prepared.TempPath, desiredDriver, prepared.Ext, prepared.MimeType, prepared.Size)
	if err != nil {
		return err
	}
	if blob != nil {
		newStorage.BlobId = blob.Id
		if err = s.insertBlobStorage(ctx, newStorage); err != nil {
			return err
		}
		prepared.Blob = blob
		prepared.Storage = newStorage
		prepared.Driver = newStorage.Driver
		prepared.DuplicatedBlob = true
		return nil
	}
	blob = &entity.NosBlob{
		Id:           guid.S(),
		Sha256:       prepared.Sha256,
		HashVerified: 1,
		Size:         prepared.Size,
		Ext:          prepared.Ext,
		Kind:         prepared.Kind,
		MimeType:     prepared.MimeType,
		Status:       consts.StatusEnabled,
		CreatedBy:    s.actorID(ctx),
	}
	newStorage.BlobId = blob.Id
	newStorage.VerifiedAt = gtime.Now()
	err = dao.NosBlob.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.NosBlob.Ctx(ctx).TX(tx).Data(do.NosBlob{
			Id:           blob.Id,
			Sha256:       blob.Sha256,
			HashVerified: blob.HashVerified,
			Size:         blob.Size,
			Ext:          blob.Ext,
			Kind:         blob.Kind,
			MimeType:     blob.MimeType,
			Status:       blob.Status,
			CreatedBy:    blob.CreatedBy,
		}).Insert(); err != nil {
			return err
		}
		return s.insertBlobStorageTx(ctx, tx, newStorage)
	})
	if err != nil {
		// 并发下可能已经被其他请求插入，清理刚写入的物理对象并回退复用。
		_ = s.deletePhysicalObject(ctx, newStorage.Driver, newStorage.StorageKey)
		blob, storage, findErr := s.findBlobBySha256(ctx, prepared.Sha256)
		if findErr != nil {
			return findErr
		}
		if blob != nil && storage != nil {
			prepared.Blob = blob
			prepared.Storage = storage
			prepared.Driver = storage.Driver
			prepared.DuplicatedBlob = true
			return nil
		}
		return errs.Wrap(ierrs.ErrDB, err)
	}
	prepared.Blob = blob
	prepared.Storage = newStorage
	prepared.Driver = newStorage.Driver
	return nil
}

func (s *sNos) ensureBlobFromStoredObject(ctx context.Context, driverName, objectKey, filename string, storageMeta *gjson.Json) (*entity.NosBlob, *entity.NosBlobStorage, bool, error) {
	shaValue, size, err := s.computeSha256FromObject(ctx, driverName, objectKey)
	if err != nil {
		return nil, nil, false, err
	}
	return s.ensureVerifiedBlobFromKnownHash(ctx, driverName, objectKey, filename, size, shaValue, storageMeta)
}

func (s *sNos) ensureVerifiedBlobFromKnownHash(ctx context.Context, driverName, objectKey, filename string, size int64, shaValue string, storageMeta *gjson.Json) (*entity.NosBlob, *entity.NosBlobStorage, bool, error) {
	if shaValue == "" {
		return nil, nil, false, gerror.NewCode(ierrs.ErrNosHashMismatch)
	}
	unlock := s.hashLocks.lock(shaValue)
	defer unlock()

	blob, storage, err := s.findBlobBySha256(ctx, shaValue)
	if err != nil {
		return nil, nil, false, err
	}
	if blob != nil && storage != nil {
		_ = s.deletePhysicalObject(ctx, driverName, objectKey)
		return blob, storage, true, nil
	}

	_, ext := splitFilename(filename)
	newBlob := &entity.NosBlob{
		Id:           guid.S(),
		Sha256:       shaValue,
		HashVerified: 1,
		Size:         size,
		Ext:          ext,
		Kind:         storager.GetFileKind(ext),
		MimeType:     storager.GetFileMimeType(ext),
		Status:       consts.StatusEnabled,
		CreatedBy:    s.actorID(ctx),
		CreatedAt:    gtime.Now(),
	}
	newStorage := s.newBlobStorageEntity(ctx, driverName, objectKey)
	newStorage.BlobId = newBlob.Id
	newStorage.StorageMeta = storageMeta
	newStorage.VerifiedAt = gtime.Now()

	err = dao.NosBlob.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.NosBlob.Ctx(ctx).TX(tx).Data(do.NosBlob{
			Id:           newBlob.Id,
			Sha256:       newBlob.Sha256,
			HashVerified: newBlob.HashVerified,
			Size:         newBlob.Size,
			Ext:          newBlob.Ext,
			Kind:         newBlob.Kind,
			MimeType:     newBlob.MimeType,
			Status:       newBlob.Status,
			CreatedBy:    newBlob.CreatedBy,
		}).Insert(); err != nil {
			return err
		}
		return s.insertBlobStorageTx(ctx, tx, newStorage)
	})
	if err != nil {
		otherBlob, otherStorage, findErr := s.findBlobBySha256(ctx, shaValue)
		if findErr == nil && otherBlob != nil && otherStorage != nil {
			_ = s.deletePhysicalObject(ctx, driverName, objectKey)
			return otherBlob, otherStorage, true, nil
		}
		return nil, nil, false, errs.Wrap(ierrs.ErrDB, err)
	}
	return newBlob, newStorage, false, nil
}

func (s *sNos) ensurePendingBlobFromKnownHash(ctx context.Context, driverName, objectKey, filename string, size int64, shaValue string, storageMeta *gjson.Json) (*entity.NosBlob, *entity.NosBlobStorage, bool, error) {
	if shaValue == "" {
		return nil, nil, false, errs.New(ierrs.ErrNosParameterInvalid, "sha256 is required")
	}
	unlock := s.hashLocks.lock(shaValue)
	defer unlock()

	blob, storage, err := s.findBlobBySha256(ctx, shaValue)
	if err != nil {
		return nil, nil, false, err
	}
	if blob != nil && storage != nil {
		_ = s.deletePhysicalObject(ctx, driverName, objectKey)
		return blob, storage, true, nil
	}

	_, ext := splitFilename(filename)
	pendingBlob := &entity.NosBlob{
		Id:           guid.S(),
		Sha256:       shaValue,
		HashVerified: 0,
		Size:         size,
		Ext:          ext,
		Kind:         storager.GetFileKind(ext),
		MimeType:     storager.GetFileMimeType(ext),
		Status:       consts.StatusEnabled,
		CreatedBy:    s.actorID(ctx),
		CreatedAt:    gtime.Now(),
	}
	pendingStorage := s.newBlobStorageEntity(ctx, driverName, objectKey)
	pendingStorage.BlobId = pendingBlob.Id
	pendingStorage.StorageMeta = storageMeta
	pendingStorage.VerifiedAt = nil

	err = dao.NosBlob.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.NosBlob.Ctx(ctx).TX(tx).Data(do.NosBlob{
			Id:           pendingBlob.Id,
			Sha256:       pendingBlob.Sha256,
			HashVerified: pendingBlob.HashVerified,
			Size:         pendingBlob.Size,
			Ext:          pendingBlob.Ext,
			Kind:         pendingBlob.Kind,
			MimeType:     pendingBlob.MimeType,
			Status:       pendingBlob.Status,
			CreatedBy:    pendingBlob.CreatedBy,
		}).Insert(); err != nil {
			return err
		}
		return s.insertBlobStorageTx(ctx, tx, pendingStorage)
	})
	if err != nil {
		verifiedBlob, verifiedStorage, findErr := s.findBlobBySha256(ctx, shaValue)
		if findErr == nil && verifiedBlob != nil && verifiedStorage != nil {
			_ = s.deletePhysicalObject(ctx, driverName, objectKey)
			return verifiedBlob, verifiedStorage, true, nil
		}
		return nil, nil, false, errs.Wrap(ierrs.ErrDB, err)
	}
	return pendingBlob, pendingStorage, false, nil
}

func (s *sNos) createOrOverwriteBySession(ctx context.Context, session *nosUploadSession, blob *entity.NosBlob, storage *entity.NosBlobStorage, duplicatedBlob bool) (*commondto.NosObjectUploadItem, error) {
	input := &commondto.NosObjectUploadInp{
		VirtualPath: session.VirtualPath,
		Tags:        jsonString(session.Tags),
		Visibility:  session.Visibility,
	}
	prepared := &preparedUpload{
		Filename:       buildFilename(session.Name, session.Ext),
		Name:           session.Name,
		Ext:            session.Ext,
		Size:           blob.Size,
		Kind:           blob.Kind,
		MimeType:       blob.MimeType,
		Sha256:         blob.Sha256,
		Blob:           blob,
		Storage:        storage,
		Driver:         storage.Driver,
		DuplicatedBlob: duplicatedBlob,
	}
	return s.createOrOverwriteBySlot(ctx, session.OwnerId, session.VirtualPath, prepared, input)
}

func (s *sNos) createOrOverwriteBySlot(ctx context.Context, ownerID, virtualPath string, prepared *preparedUpload, in *commondto.NosObjectUploadInp) (*commondto.NosObjectUploadItem, error) {
	cfg, err := config.GetNos(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosParameterInvalid, err)
	}
	name := prepared.Name
	slotKey := buildSlotKey(ownerID, virtualPath, name, prepared.Ext)
	obj, err := s.findActiveObjectBySlot(ctx, slotKey)
	if err != nil {
		return nil, err
	}
	if obj == nil {
		return s.createObjectWithPrepared(ctx, ownerID, virtualPath, name, prepared, in)
	}
	switch strings.ToLower(cfg.UploadConflictPolicy) {
	case "rename":
		newName, renameErr := s.allocateRenamedObjectName(ctx, ownerID, virtualPath, name, prepared.Ext)
		if renameErr != nil {
			return nil, renameErr
		}
		return s.createObjectWithPrepared(ctx, ownerID, virtualPath, newName, prepared, in)
	case "reject":
		return nil, errs.New(ierrs.ErrNosParameterInvalid, "nos object slot already exists")
	default:
		return s.applyBlobToObject(ctx, obj, prepared.Blob, prepared.Storage, prepared.DuplicatedBlob || duplicatedBlob(prepared.Blob, obj), true)
	}
}

func (s *sNos) overwriteObjectWithPrepared(ctx context.Context, objectId string, prepared *preparedUpload) (*commondto.NosObjectUploadItem, error) {
	return s.overwriteObjectWithBlob(ctx, objectId, prepared.Blob, prepared.Storage, prepared.DuplicatedBlob)
}

func (s *sNos) overwriteObjectWithBlob(ctx context.Context, objectId string, blob *entity.NosBlob, storage *entity.NosBlobStorage, duplicated bool) (*commondto.NosObjectUploadItem, error) {
	obj, err := s.getActiveObjectByID(ctx, objectId)
	if err != nil {
		return nil, err
	}
	return s.applyBlobToObject(ctx, obj, blob, storage, duplicated, true)
}

func (s *sNos) createObjectWithPrepared(ctx context.Context, ownerID, virtualPath, objectName string, prepared *preparedUpload, in *commondto.NosObjectUploadInp) (*commondto.NosObjectUploadItem, error) {
	objectID := guid.S()
	revisionID := guid.S()
	actorID := s.actorIDWithFallback(ctx, ownerID)
	var object *entity.NosObject
	err := dao.NosObject.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := gtime.Now()
		objData := do.NosObject{
			Id:                objectID,
			OwnerId:           ownerID,
			Name:              objectName,
			Ext:               prepared.Ext,
			Kind:              prepared.Kind,
			VirtualPath:       virtualPath,
			SlotKey:           buildSlotKey(ownerID, virtualPath, objectName, prepared.Ext),
			Tags:              normalizeTags(in.Tags),
			Visibility:        normalizeVisibility(in.Visibility),
			CurrentRevisionId: revisionID,
			CurrentVersionNo:  1,
			CurrentBlobId:     prepared.Blob.Id,
			CurrentSize:       prepared.Blob.Size,
			CurrentMimeType:   prepared.Blob.MimeType,
			DeleteToken:       "0",
			CreatedBy:         actorID,
			UpdatedBy:         actorID,
			CreatedAt:         now,
			UpdatedAt:         now,
		}
		if _, err := dao.NosObject.Ctx(ctx).TX(tx).Data(objData).Insert(); err != nil {
			return errs.Wrap(ierrs.ErrDB, err)
		}
		revData := do.NosObjectRevision{
			Id:               revisionID,
			ObjectId:         objectID,
			VersionNo:        1,
			BlobId:           prepared.Blob.Id,
			OpType:           "create",
			SnapshotName:     objectName,
			SnapshotExt:      prepared.Ext,
			SnapshotKind:     prepared.Kind,
			SnapshotSize:     prepared.Blob.Size,
			SnapshotMimeType: prepared.Blob.MimeType,
			CreatedBy:        actorID,
			CreatedAt:        now,
			Remark:           "initial upload",
		}
		if _, err := dao.NosObjectRevision.Ctx(ctx).TX(tx).Data(revData).Insert(); err != nil {
			return errs.Wrap(ierrs.ErrDB, err)
		}
		object = &entity.NosObject{
			Id:               objectID,
			OwnerId:          ownerID,
			Name:             objectName,
			Ext:              prepared.Ext,
			Kind:             prepared.Kind,
			VirtualPath:      virtualPath,
			Visibility:       normalizeVisibility(in.Visibility),
			CurrentVersionNo: 1,
			CurrentBlobId:    prepared.Blob.Id,
			CurrentSize:      prepared.Blob.Size,
			CurrentMimeType:  prepared.Blob.MimeType,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return buildUploadItem(object, prepared.Blob, prepared.Storage, 1, !prepared.DuplicatedBlob, prepared.DuplicatedBlob, false), nil
}

func (s *sNos) applyBlobToObject(ctx context.Context, object *entity.NosObject, blob *entity.NosBlob, storage *entity.NosBlobStorage, duplicated bool, allowNoop bool) (*commondto.NosObjectUploadItem, error) {
	if object == nil || blob == nil || storage == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	nosCfg, err := config.GetNos(ctx)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosParameterInvalid, err)
	}
	if allowNoop && object.CurrentBlobId == blob.Id && strings.ToLower(nosCfg.UploadSameContentPolicy) != "revision" {
		return buildUploadItem(object, blob, storage, object.CurrentVersionNo, false, duplicated, true), nil
	}
	actorID := s.actorIDWithFallback(ctx, object.OwnerId)
	nextVersion := object.CurrentVersionNo + 1
	revisionID := guid.S()
	err = dao.NosObject.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := gtime.Now()
		if _, err := dao.NosObjectRevision.Ctx(ctx).TX(tx).Data(do.NosObjectRevision{
			Id:               revisionID,
			ObjectId:         object.Id,
			VersionNo:        nextVersion,
			BlobId:           blob.Id,
			OpType:           "overwrite",
			SnapshotName:     object.Name,
			SnapshotExt:      object.Ext,
			SnapshotKind:     blob.Kind,
			SnapshotSize:     blob.Size,
			SnapshotMimeType: blob.MimeType,
			CreatedBy:        actorID,
			CreatedAt:        now,
			Remark:           "overwrite content",
		}).Insert(); err != nil {
			return errs.Wrap(ierrs.ErrDB, err)
		}
		if _, err := dao.NosObject.Ctx(ctx).TX(tx).
			Where(dao.NosObject.Columns().Id, object.Id).
			Data(g.Map{
				dao.NosObject.Columns().Kind:              blob.Kind,
				dao.NosObject.Columns().CurrentRevisionId: revisionID,
				dao.NosObject.Columns().CurrentVersionNo:  nextVersion,
				dao.NosObject.Columns().CurrentBlobId:     blob.Id,
				dao.NosObject.Columns().CurrentSize:       blob.Size,
				dao.NosObject.Columns().CurrentMimeType:   blob.MimeType,
				dao.NosObject.Columns().UpdatedBy:         actorID,
				dao.NosObject.Columns().UpdatedAt:         now,
			}).Update(); err != nil {
			return errs.Wrap(ierrs.ErrDB, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	object.Kind = blob.Kind
	object.CurrentVersionNo = nextVersion
	object.CurrentBlobId = blob.Id
	object.CurrentSize = blob.Size
	object.CurrentMimeType = blob.MimeType
	return buildUploadItem(object, blob, storage, nextVersion, !duplicated, duplicated, false), nil
}

func (s *sNos) resolveReadableResource(ctx context.Context, objectId string, versionNo int) (*resolvedObjectResource, error) {
	resource, err := s.loadObjectResource(ctx, objectId, versionNo)
	if err != nil {
		return nil, err
	}
	if err = s.ensureDirectObjectReadAccess(ctx, resource.Object); err != nil {
		return nil, err
	}
	return resource, nil
}

func (s *sNos) resolveReadableBinaryResource(ctx context.Context, objectId string, versionNo int) (*resolvedObjectResource, error) {
	resource, err := s.loadObjectResource(ctx, objectId, versionNo)
	if err != nil {
		return nil, err
	}
	if err = s.ensureBinaryObjectReadAccess(ctx, resource.Object); err != nil {
		return nil, err
	}
	return resource, nil
}

func (s *sNos) loadObjectResource(ctx context.Context, objectId string, versionNo int) (*resolvedObjectResource, error) {
	obj, err := s.getActiveObjectByID(ctx, objectId)
	if err != nil {
		return nil, err
	}
	var revision *entity.NosObjectRevision
	revModel := dao.NosObjectRevision.Ctx(ctx)
	revCols := dao.NosObjectRevision.Columns()
	if versionNo > 0 {
		err = revModel.Where(revCols.ObjectId, objectId).Where(revCols.VersionNo, versionNo).Scan(&revision)
	} else {
		err = revModel.Where(revCols.Id, obj.CurrentRevisionId).Scan(&revision)
	}
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if revision == nil || revision.BlobId == "" {
		return nil, gerror.NewCode(ierrs.ErrNosVersionNotFound)
	}
	var blob *entity.NosBlob
	if err = dao.NosBlob.Ctx(ctx).Where(dao.NosBlob.Columns().Id, revision.BlobId).Scan(&blob); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if blob == nil {
		return nil, gerror.NewCode(ierrs.ErrNosVersionNotFound)
	}
	storage, err := s.getPreferredBlobStorage(ctx, blob.Id)
	if err != nil {
		return nil, err
	}
	return &resolvedObjectResource{Object: obj, Revision: revision, Blob: blob, Storage: storage}, nil
}

func (s *sNos) getBlobContent(ctx context.Context, blobID string) ([]byte, error) {
	storages, err := s.listActiveBlobStorages(ctx, blobID)
	if err != nil {
		return nil, err
	}
	for _, storage := range storages {
		driver, err := getStorageDriver(storage.Driver)
		if err != nil {
			continue
		}
		reader, err := driver.GetObject(ctx, storage.StorageKey)
		if err != nil {
			continue
		}
		content, readErr := io.ReadAll(reader)
		_ = reader.Close()
		if readErr == nil {
			return content, nil
		}
	}
	return nil, gerror.NewCode(ierrs.ErrNosStorageDownloadFailed)
}

func (s *sNos) computeSha256FromObject(ctx context.Context, driverName, objectKey string) (string, int64, error) {
	driver, err := getStorageDriver(driverName)
	if err != nil {
		return "", 0, err
	}
	reader, err := driver.GetObject(ctx, objectKey)
	if err != nil {
		return "", 0, errs.Wrap(ierrs.ErrNosStorageDownloadFailed, err)
	}
	defer reader.Close()
	h := sha256.New()
	size, err := io.Copy(h, reader)
	if err != nil {
		return "", 0, errs.Wrap(ierrs.ErrNosStorageDownloadFailed, err)
	}
	return hex.EncodeToString(h.Sum(nil)), size, nil
}

func (s *sNos) resolveUploadDriver(ctx context.Context, driverName string) (string, error) {
	if driverName != "" {
		if _, err := getStorageDriver(driverName); err != nil {
			return "", err
		}
		return driverName, nil
	}
	cfg, err := config.GetStorage(ctx)
	if err != nil {
		return "", errs.Wrap(ierrs.ErrNosStorageOperationFailed, err)
	}
	if cfg.Drive == "" {
		return storager.DriverLocal, nil
	}
	return cfg.Drive, nil
}

func (s *sNos) resolveOwnerID(ctx context.Context) (string, error) {
	userID := token.UserId(ctx)
	if userID != "" {
		return userID, nil
	}
	nosCfg, err := config.GetNos(ctx)
	if err != nil {
		return "", errs.Wrap(ierrs.ErrNosParameterInvalid, err)
	}
	if nosCfg.GuestOwnerId == "" {
		return "guest", nil
	}
	return nosCfg.GuestOwnerId, nil
}

func (s *sNos) normalizeVirtualPath(ctx context.Context, virtualPath string) (string, error) {
	nosCfg, err := config.GetNos(ctx)
	if err != nil {
		return "", errs.Wrap(ierrs.ErrNosParameterInvalid, err)
	}
	if !nosCfg.NormalizeVirtualPath {
		if virtualPath == "" {
			return "/", nil
		}
		return virtualPath, nil
	}
	cleaned := strings.ReplaceAll(strings.TrimSpace(virtualPath), "\\", "/")
	if cleaned == "" || cleaned == "." {
		return "/", nil
	}
	cleaned = path.Clean("/" + cleaned)
	if cleaned == "." || cleaned == "" {
		return "/", nil
	}
	return cleaned, nil
}

func (s *sNos) findActiveObjectBySlot(ctx context.Context, slotKey string) (*entity.NosObject, error) {
	var obj *entity.NosObject
	err := dao.NosObject.Ctx(ctx).
		Where(dao.NosObject.Columns().SlotKey, slotKey).
		Where(dao.NosObject.Columns().DeleteToken, "0").
		Where(dao.NosObject.Columns().DeletedAt, nil).
		Scan(&obj)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	return obj, nil
}

func (s *sNos) getActiveObjectByID(ctx context.Context, objectId string) (*entity.NosObject, error) {
	var obj *entity.NosObject
	err := dao.NosObject.Ctx(ctx).
		Where(dao.NosObject.Columns().Id, objectId).
		Where(dao.NosObject.Columns().DeleteToken, "0").
		Where(dao.NosObject.Columns().DeletedAt, nil).
		Scan(&obj)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if obj == nil {
		return nil, gerror.NewCode(ierrs.ErrNosObjectNotFound)
	}
	return obj, nil
}

func (s *sNos) getObjectByIDUnscoped(ctx context.Context, objectId string) (*entity.NosObject, error) {
	var obj *entity.NosObject
	err := dao.NosObject.Ctx(ctx).Unscoped().Where(dao.NosObject.Columns().Id, objectId).Scan(&obj)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if obj == nil {
		return nil, gerror.NewCode(ierrs.ErrNosObjectNotFound)
	}
	return obj, nil
}

func (s *sNos) findBlobBySha256(ctx context.Context, shaValue string) (*entity.NosBlob, *entity.NosBlobStorage, error) {
	var blob *entity.NosBlob
	cols := dao.NosBlob.Columns()
	if err := dao.NosBlob.Ctx(ctx).
		Where(cols.Sha256, shaValue).
		Where(cols.HashVerified, 1).
		Where(cols.Status, consts.StatusEnabled).
		OrderDesc(cols.UpdatedAt).
		Scan(&blob); err != nil {
		return nil, nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if blob == nil {
		return nil, nil, nil
	}
	storage, err := s.getPreferredBlobStorage(ctx, blob.Id)
	if err != nil && gerror.Code(err) != ierrs.ErrNosBlobNotFound {
		return nil, nil, err
	}
	return blob, storage, nil
}

func (s *sNos) getPreferredBlobStorage(ctx context.Context, blobID string) (*entity.NosBlobStorage, error) {
	storages, err := s.listActiveBlobStorages(ctx, blobID)
	if err != nil {
		return nil, err
	}
	if len(storages) == 0 {
		return nil, gerror.NewCode(ierrs.ErrNosBlobNotFound)
	}
	return storages[0], nil
}

func (s *sNos) listActiveBlobStorages(ctx context.Context, blobID string) ([]*entity.NosBlobStorage, error) {
	var storages []*entity.NosBlobStorage
	cols := dao.NosBlobStorage.Columns()
	err := dao.NosBlobStorage.Ctx(ctx).
		Where(cols.BlobId, blobID).
		Where(cols.Status, consts.StatusEnabled).
		OrderDesc(cols.IsPrimary).
		OrderDesc(cols.UpdatedAt).
		Scan(&storages)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	return storages, nil
}

func (s *sNos) uploadTempFileToDriver(ctx context.Context, tempPath, driverName, ext, mimeType string, size int64) (*entity.NosBlobStorage, error) {
	driver, err := getStorageDriver(driverName)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(tempPath)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	defer file.Close()
	objectKey := buildPhysicalObjectKey(ext)
	storageKey, err := driver.PutObject(ctx, file,
		storager.WithObjectKey(objectKey),
		storager.WithSize(size),
		storager.WithContentType(mimeType),
	)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	return s.newBlobStorageEntity(ctx, driverName, storageKey), nil
}

func (s *sNos) newBlobStorageEntity(ctx context.Context, driverName, storageKey string) *entity.NosBlobStorage {
	cfg, _ := config.GetStorage(ctx)
	bucket := ""
	switch driverName {
	case storager.DriverLocal:
		if cfg != nil {
			bucket = cfg.LocalPath
		}
	case storager.DriverOss:
		if cfg != nil {
			bucket = cfg.OssBucket
		}
	case storager.DriverCos:
		if cfg != nil {
			bucket = cfg.CosBucketURL
		}
	case storager.DriverMinio:
		if cfg != nil {
			bucket = cfg.MinioBucket
		}
	case storager.DriverQiNiu:
		if cfg != nil {
			bucket = cfg.QiNiuBucket
		}
	case storager.DriverUCloud:
		if cfg != nil {
			bucket = cfg.UCloudBucketName
		}
	}
	realPath := ""
	if driverName == storager.DriverLocal {
		serverRoot := g.Cfg().MustGetWithEnv(ctx, "server.serverRoot").String()
		realPath = filepath.Join(serverRoot, storageKey)
	}
	return &entity.NosBlobStorage{
		Id:          guid.S(),
		Driver:      driverName,
		Bucket:      bucket,
		StorageKey:  storageKey,
		RealPath:    realPath,
		StorageMeta: gjson.New("{}"),
		IsPrimary:   1,
		Status:      consts.StatusEnabled,
		CreatedAt:   gtime.Now(),
		UpdatedAt:   gtime.Now(),
	}
}

func (s *sNos) insertBlobStorage(ctx context.Context, storage *entity.NosBlobStorage) error {
	return dao.NosBlob.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		return s.insertBlobStorageTx(ctx, tx, storage)
	})
}

func (s *sNos) insertBlobStorageTx(ctx context.Context, tx gdb.TX, storage *entity.NosBlobStorage) error {
	if _, err := dao.NosBlobStorage.Ctx(ctx).TX(tx).Data(do.NosBlobStorage{
		Id:          storage.Id,
		BlobId:      storage.BlobId,
		Driver:      storage.Driver,
		Bucket:      storage.Bucket,
		StorageKey:  storage.StorageKey,
		RealPath:    storage.RealPath,
		StorageMeta: storage.StorageMeta,
		IsPrimary:   storage.IsPrimary,
		Status:      storage.Status,
		VerifiedAt:  storage.VerifiedAt,
		CreatedAt:   storage.CreatedAt,
		UpdatedAt:   storage.UpdatedAt,
	}).Insert(); err != nil {
		return errs.Wrap(ierrs.ErrDB, err)
	}
	return nil
}

func (s *sNos) deletePhysicalObject(ctx context.Context, driverName, objectKey string) error {
	driver, err := getStorageDriver(driverName)
	if err != nil {
		return err
	}
	if objectKey == "" {
		return nil
	}
	if err = driver.DeleteObject(ctx, objectKey); err != nil {
		return errs.WrapIfNoCode(ierrs.ErrNosStorageOperationFailed, err)
	}
	return nil
}

func (s *sNos) getUploadSession(ctx context.Context, uploadId string) (*nosUploadSession, error) {
	_ = ctx
	session, ok := s.sessions.get(uploadId)
	if !ok {
		return nil, gerror.NewCode(ierrs.ErrNosTaskNotFound)
	}
	return session, nil
}

func (s *sNos) recoverMultipartUploadState(ctx context.Context, uploadId string) (*nosUploadSession, error) {
	_ = ctx
	session, err := s.getUploadSession(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	return session, nil
}

func (s *sNos) applyInstantUploadByBlob(ctx context.Context, ownerID, virtualPath, name, ext, targetObjectId, tags, visibility string, blob *entity.NosBlob, storage *entity.NosBlobStorage) (*commondto.NosObjectUploadItem, error) {
	if blob == nil || storage == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	if targetObjectId != "" {
		return s.overwriteObjectWithBlob(ctx, targetObjectId, blob, storage, true)
	}
	prepared := &preparedUpload{
		Filename:       buildFilename(name, ext),
		Name:           name,
		Ext:            ext,
		Size:           blob.Size,
		Kind:           blob.Kind,
		MimeType:       blob.MimeType,
		Sha256:         blob.Sha256,
		Blob:           blob,
		Storage:        storage,
		Driver:         storage.Driver,
		DuplicatedBlob: true,
	}
	return s.createOrOverwriteBySlot(ctx, ownerID, virtualPath, prepared, &commondto.NosObjectUploadInp{
		VirtualPath: virtualPath,
		Tags:        tags,
		Visibility:  visibility,
	})
}

func (s *sNos) instantUploadByBlob(ctx context.Context, ownerID, virtualPath, name, ext string, in *commondto.NosMultipartInitiateInp, blob *entity.NosBlob, storage *entity.NosBlobStorage) (*commondto.NosObjectUploadItem, error) {
	if in == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	return s.applyInstantUploadByBlob(ctx, ownerID, virtualPath, name, ext, in.TargetObjectId, in.Tags, in.Visibility, blob, storage)
}

func (s *sNos) findReusableUploadSession(
	ctx context.Context,
	ownerID, operation, transportMode, virtualPath, name, ext, driverName, targetObjectId, shaValue string,
	fileSize int64,
	decision *storager.UploadSessionDecision,
) (*reusableMultipartSession, error) {
	if shaValue == "" {
		return nil, nil
	}
	for _, session := range s.sessions.list() {
		if session == nil ||
			session.OwnerId != ownerID ||
			session.Operation != operation ||
			session.Driver != driverName ||
			session.Sha256 != shaValue ||
			session.FileSize != fileSize {
			continue
		}
		if !isUploadSessionReusableStatus(session.Status) {
			continue
		}
		if targetObjectId != "" {
			if session.TargetObjectId != targetObjectId {
				continue
			}
		} else if session.TargetObjectId != "" || session.VirtualPath != virtualPath || session.Name != name || session.Ext != ext {
			continue
		}
		if !isReusableUploadSessionMode(session, transportMode, decision) {
			continue
		}

		if session.UploadMode == storager.UploadModeDirectMultipart {
			driver, driverErr := getStorageDriver(session.Driver)
			if driverErr != nil {
				return nil, driverErr
			}
			directDriver, ok := driver.(storager.DirectMultipartDriver)
			if !ok {
				_, _ = s.failUploadSession(session.UploadId)
				continue
			}
			directUpload, resumeErr := directDriver.ResumeDirectMultipartUpload(
				ctx,
				session.DriverUploadId,
				session.ChunkSize,
				session.TotalParts,
				storager.WithObjectKey(session.ObjectKey),
				storager.WithSize(session.FileSize),
				storager.WithContentType(storager.GetFileMimeType(session.Ext)),
			)
			if resumeErr != nil {
				g.Log().Warningf(ctx, "nos direct multipart resume failed, mark session stale uploadId=%s driver=%s err=%v", session.UploadId, session.Driver, resumeErr)
				_, _ = s.failUploadSession(session.UploadId)
				continue
			}
			_, _ = s.sessions.update(session.UploadId, func(runtime *nosUploadSession) {
				if directUpload.ProviderUpload != "" {
					runtime.ProviderUploadId = directUpload.ProviderUpload
				}
			})
			return &reusableMultipartSession{
				session:      session,
				directUpload: directUpload,
			}, nil
		}

		progress, err := storager.GetManager().GetManagedUploadProgress(ctx, session.DriverUploadId)
		if err == nil {
			return &reusableMultipartSession{
				session:  session,
				progress: progress,
			}, nil
		}
		if isMultipartStateMissing(err) {
			_, _ = s.failUploadSession(session.UploadId)
			continue
		}
		return nil, errs.Wrap(ierrs.ErrNosStorageOperationFailed, err)
	}
	return nil, nil
}

func (s *sNos) markUploadSessionStatus(ctx context.Context, uploadId, status string) (*nosUploadSession, error) {
	_ = ctx
	if uploadId == "" || status == "" {
		return nil, nil
	}
	session, ok := s.sessions.markStatus(uploadId, status)
	if !ok {
		return nil, gerror.NewCode(ierrs.ErrNosTaskNotFound)
	}
	return session, nil
}

func (s *sNos) beginRelaySingleSessionUpload(uploadId string) (*nosUploadSession, error) {
	session, previous, ok := s.sessions.compareAndSwapStatus(
		uploadId,
		[]string{uploadSessionStateInitiated},
		uploadSessionStateUploading,
	)
	if ok {
		return session, nil
	}
	if session == nil {
		return nil, gerror.NewCode(ierrs.ErrNosTaskNotFound)
	}
	return nil, s.invalidUploadSessionState(uploadId, previous, "upload relay content")
}

func (s *sNos) touchRelayChunkUploadSession(uploadId string) (*nosUploadSession, error) {
	session, previous, ok := s.sessions.compareAndSwapStatus(
		uploadId,
		[]string{uploadSessionStateInitiated},
		uploadSessionStateUploading,
	)
	if ok {
		return session, nil
	}
	if session == nil {
		return nil, gerror.NewCode(ierrs.ErrNosTaskNotFound)
	}
	if session.Status == uploadSessionStateUploading {
		return session, nil
	}
	return nil, s.invalidUploadSessionState(uploadId, previous, "upload relay chunk")
}

func (s *sNos) beginCompleteUploadSession(uploadId string) (*nosUploadSession, string, error) {
	session, previous, ok := s.sessions.compareAndSwapStatus(
		uploadId,
		[]string{uploadSessionStateInitiated, uploadSessionStateUploading},
		uploadSessionStateCompleting,
	)
	if ok {
		return session, previous, nil
	}
	if session == nil {
		return nil, "", gerror.NewCode(ierrs.ErrNosTaskNotFound)
	}
	return nil, previous, s.invalidUploadSessionState(uploadId, session.Status, "complete upload")
}

func (s *sNos) beginAbortUploadSession(uploadId string) (*nosUploadSession, string, error) {
	session, previous, ok := s.sessions.compareAndSwapStatus(
		uploadId,
		[]string{uploadSessionStateInitiated, uploadSessionStateUploading},
		uploadSessionStateAborting,
	)
	if ok {
		return session, previous, nil
	}
	if session == nil {
		return nil, "", gerror.NewCode(ierrs.ErrNosTaskNotFound)
	}
	return nil, previous, s.invalidUploadSessionState(uploadId, session.Status, "abort upload")
}

func (s *sNos) rollbackUploadSession(uploadId, currentStatus, rollbackStatus string) (*nosUploadSession, error) {
	session, _, ok := s.sessions.compareAndSwapStatus(uploadId, []string{currentStatus}, rollbackStatus)
	if ok || session != nil {
		return session, nil
	}
	return nil, gerror.NewCode(ierrs.ErrNosTaskNotFound)
}

func (s *sNos) finishUploadSession(uploadId string) (*nosUploadSession, error) {
	session, _, ok := s.sessions.compareAndSwapStatus(
		uploadId,
		[]string{uploadSessionStateUploading, uploadSessionStateCompleting},
		uploadSessionStateCompleted,
	)
	if ok {
		return session, nil
	}
	if session == nil {
		return nil, gerror.NewCode(ierrs.ErrNosTaskNotFound)
	}
	return nil, s.invalidUploadSessionState(uploadId, session.Status, "finish upload")
}

func (s *sNos) finishAbortedUploadSession(uploadId string) (*nosUploadSession, error) {
	session, _, ok := s.sessions.compareAndSwapStatus(
		uploadId,
		[]string{uploadSessionStateAborting},
		uploadSessionStateAborted,
	)
	if ok {
		return session, nil
	}
	if session == nil {
		return nil, gerror.NewCode(ierrs.ErrNosTaskNotFound)
	}
	return nil, s.invalidUploadSessionState(uploadId, session.Status, "finish abort")
}

func (s *sNos) failUploadSession(uploadId string) (*nosUploadSession, error) {
	session, _, ok := s.sessions.compareAndSwapStatus(
		uploadId,
		[]string{
			uploadSessionStateInitiated,
			uploadSessionStateUploading,
			uploadSessionStateCompleting,
			uploadSessionStateAborting,
		},
		uploadSessionStateFailed,
	)
	if ok || session != nil {
		return session, nil
	}
	return nil, gerror.NewCode(ierrs.ErrNosTaskNotFound)
}

func (s *sNos) invalidUploadSessionState(uploadId, status, action string) error {
	return errs.New(
		ierrs.ErrNosParameterInvalid,
		fmt.Sprintf("upload session %s cannot %s while status=%s", uploadId, action, status),
	)
}

func (s *sNos) buildReusableInitiateResponse(reusable *reusableMultipartSession) *commondto.NosMultipartInitiateModel {
	if reusable == nil || reusable.session == nil {
		return nil
	}
	session := reusable.session
	response := &commondto.NosMultipartInitiateModel{
		UploadId:       session.UploadId,
		ObjectKey:      session.ObjectKey,
		Status:         session.Status,
		Mode:           session.UploadMode,
		Provider:       session.Provider,
		RelayTransport: session.RelayTransport,
		ChunkSize:      session.ChunkSize,
		TotalParts:     session.TotalParts,
		UploadedParts:  []int{},
		UploadedChunks: []int{},
		HashRequired:   session.UploadMode == storager.UploadModeDirectMultipart,
		Headers:        map[string]string{},
		Credential:     map[string]any{},
		UploadUrls:     []string{},
		InstantUpload:  false,
	}
	if reusable.directUpload != nil {
		response.Provider = reusable.directUpload.Provider
		response.UploadUrls = reusable.directUpload.UploadURLs
		response.Headers = reusable.directUpload.Headers
		response.Credential = reusable.directUpload.Credential
		response.UploadedParts = progressPartNumbersFromResults(reusable.directUpload.UploadedParts)
		response.UploadedChunks = chunkIndexesFromResults(reusable.directUpload.UploadedParts)
		return response
	}
	response.UploadedParts = progressPartNumbers(reusable.progress)
	response.UploadedChunks = buildUploadedChunkIndexes(reusable.progress)
	return response
}

func isReusableUploadSessionMode(session *nosUploadSession, requestedTransport string, decision *storager.UploadSessionDecision) bool {
	if session == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(requestedTransport)) {
	case storager.UploadTransportDirect:
		return session.UploadMode == storager.UploadModeDirectMultipart
	case storager.UploadTransportRelayForm:
		return session.UploadMode == storager.UploadModeRelayChunked && session.RelayTransport == storager.RelayTransportFormData
	case storager.UploadTransportRelayStream:
		return session.UploadMode == storager.UploadModeRelayChunked && session.RelayTransport == storager.RelayTransportStream
	default:
		if session.UploadMode == storager.UploadModeDirectMultipart || session.UploadMode == storager.UploadModeRelayChunked {
			return true
		}
		if decision == nil {
			return false
		}
		return session.UploadMode == decision.Mode && session.RelayTransport == decision.RelayTransport
	}
}

func isMultipartStateMissing(err error) bool {
	return err != nil && gerror.Code(err).Code() == storager.CodeMultipartNotFound
}

func (s *sNos) allocateRenamedObjectName(ctx context.Context, ownerID, virtualPath, name, ext string) (string, error) {
	base := strings.TrimSpace(name)
	if base == "" {
		base = "file"
	}
	for i := 1; i <= 9999; i++ {
		candidate := fmt.Sprintf("%s(%d)", base, i)
		obj, err := s.findActiveObjectBySlot(ctx, buildSlotKey(ownerID, virtualPath, candidate, ext))
		if err != nil {
			return "", err
		}
		if obj == nil {
			return candidate, nil
		}
	}
	return "", errs.New(ierrs.ErrNosParameterInvalid, "unable to allocate renamed object")
}

func (p *preparedUpload) cleanup() {
	if p == nil || p.TempPath == "" {
		return
	}
	_ = os.Remove(p.TempPath)
}

func (s *sNos) actorID(ctx context.Context) string {
	userID, _ := s.resolveOwnerID(ctx)
	if tokenID := token.UserId(ctx); tokenID != "" {
		return tokenID
	}
	return userID
}

func (s *sNos) actorIDWithFallback(ctx context.Context, fallback string) string {
	if tokenID := token.UserId(ctx); tokenID != "" {
		return tokenID
	}
	if fallback != "" {
		return fallback
	}
	return s.actorID(ctx)
}

func buildSlotKey(ownerID, virtualPath, name, ext string) string {
	source := strings.Join([]string{ownerID, virtualPath, strings.TrimSpace(name), strings.ToLower(strings.TrimSpace(ext))}, "\n")
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:])
}

func buildPhysicalObjectKey(ext string) string {
	datePath := gtime.Now().Format("Ymd")
	fileName := guid.S()
	if ext != "" {
		return fmt.Sprintf("nos/blob/%s/%s.%s", datePath, fileName, ext)
	}
	return fmt.Sprintf("nos/blob/%s/%s", datePath, fileName)
}

func splitFilename(filename string) (string, string) {
	base := filepath.Base(strings.TrimSpace(filename))
	extWithDot := filepath.Ext(base)
	ext := strings.ToLower(strings.TrimPrefix(extWithDot, "."))
	name := strings.TrimSuffix(base, extWithDot)
	if name == "" {
		name = base
	}
	return name, ext
}

func buildFilename(name, ext string) string {
	if ext == "" {
		return name
	}
	return name + "." + ext
}

func (s *sNos) buildAbsoluteObjectActionURL(baseAddr, objectId, action string, versionNo int, extraQuery map[string]string) string {
	objectPath := fmt.Sprintf("/nos/objects/%s/%s", objectId, action)
	values := url.Values{}
	if versionNo > 0 {
		values.Set("versionNo", gconv.String(versionNo))
	}
	for key, value := range extraQuery {
		if value == "" {
			continue
		}
		values.Set(key, value)
	}
	query := values.Encode()
	if query == "" {
		return fmt.Sprintf("%s%s", baseAddr, objectPath)
	}
	return fmt.Sprintf("%s%s?%s", baseAddr, objectPath, query)
}

func normalizeVisibility(visibility string) string {
	switch visibility {
	case consts.NosVisibilityInside, consts.NosVisibilityPublic:
		return visibility
	default:
		return consts.NosVisibilityPrivate
	}
}

func normalizeTags(tags string) *gjson.Json {
	if strings.TrimSpace(tags) == "" {
		return gjson.New("[]")
	}
	j := gjson.New(tags)
	if j == nil || j.IsNil() {
		return gjson.New("[]")
	}
	return j
}

func duplicatedBlob(blob *entity.NosBlob, object *entity.NosObject) bool {
	if blob == nil {
		return false
	}
	if object != nil {
		return object.CurrentBlobId == blob.Id
	}
	return false
}

func buildUploadItem(object *entity.NosObject, blob *entity.NosBlob, storage *entity.NosBlobStorage, versionNo int, uploaded, duplicated, noop bool) *commondto.NosObjectUploadItem {
	item := &commondto.NosObjectUploadItem{Noop: noop, Uploaded: uploaded, DuplicatedBlob: duplicated}
	if object != nil {
		item.ObjectId = object.Id
		item.Filename = buildFilename(object.Name, object.Ext)
	}
	if blob != nil {
		item.BlobId = blob.Id
		item.FileSize = blob.Size
		item.MimeType = blob.MimeType
		item.Sha256 = blob.Sha256
		item.HashVerified = blob.HashVerified == 1
	}
	if storage != nil {
		item.Driver = storage.Driver
		item.StorageKey = storage.StorageKey
	}
	item.VersionNo = versionNo
	return item
}

func (s *sNos) ensureDirectObjectReadAccess(ctx context.Context, object *entity.NosObject) error {
	if object == nil {
		return gerror.NewCode(ierrs.ErrNosObjectNotFound)
	}
	user := token.GetFullUser(ctx)
	if user != nil {
		if user.Id == object.OwnerId || hasSuperAdminRole(user.RoleCodes) {
			return nil
		}
	}
	switch normalizeVisibility(object.Visibility) {
	case consts.NosVisibilityPublic:
		return nil
	case consts.NosVisibilityInside:
		if user != nil {
			return nil
		}
	}
	return gerror.NewCode(ierrs.ErrNosAccessDenied)
}

func (s *sNos) ensureBinaryObjectReadAccess(ctx context.Context, object *entity.NosObject) error {
	err := s.ensureDirectObjectReadAccess(ctx, object)
	if err == nil {
		return nil
	}
	if gerror.Code(err).Code() != ierrs.ErrNosAccessDenied.Code() {
		return err
	}
	allowed, shareErr := s.hasAuthorizedShareReadAccess(ctx, object.Id, s.currentObjectReadAction(ctx) == "download")
	if shareErr != nil {
		return shareErr
	}
	if allowed {
		return nil
	}
	return err
}

func (s *sNos) currentObjectReadAction(ctx context.Context) string {
	req := ghttp.RequestFromCtx(ctx)
	if req == nil || req.URL == nil {
		return ""
	}
	switch {
	case strings.HasSuffix(req.URL.Path, "/download"):
		return "download"
	case strings.HasSuffix(req.URL.Path, "/thumbnail"):
		return "thumbnail"
	case strings.HasSuffix(req.URL.Path, "/preview"):
		return "preview"
	default:
		return ""
	}
}

func (s *sNos) authorizeShareSession(ctx context.Context, shareID string) {
	if shareID == "" {
		return
	}
	req := ghttp.RequestFromCtx(ctx)
	if req == nil || req.Session == nil {
		return
	}
	shareIDs := req.Session.MustGet(nosAuthorizedShareSessionKey).Strings()
	for _, existing := range shareIDs {
		if existing == shareID {
			return
		}
	}
	shareIDs = append(shareIDs, shareID)
	req.Session.MustSet(nosAuthorizedShareSessionKey, shareIDs)
}

func (s *sNos) hasAuthorizedShareReadAccess(ctx context.Context, objectId string, requireDownload bool) (bool, error) {
	if objectId == "" {
		return false, nil
	}
	req := ghttp.RequestFromCtx(ctx)
	if req == nil || req.Session == nil {
		return false, nil
	}
	shareIDs := req.Session.MustGet(nosAuthorizedShareSessionKey).Strings()
	if len(shareIDs) == 0 {
		return false, nil
	}
	shareCols := dao.NosShare.Columns()
	itemCols := dao.NosShareItem.Columns()
	now := gtime.Now()
	for _, shareID := range shareIDs {
		if strings.TrimSpace(shareID) == "" {
			continue
		}
		var share *entity.NosShare
		if err := dao.NosShare.Ctx(ctx).
			Where(shareCols.Id, shareID).
			Where(shareCols.Status, consts.NosShareStatusActive).
			Scan(&share); err != nil {
			return false, errs.Wrap(ierrs.ErrDB, err)
		}
		if share == nil {
			continue
		}
		if share.ExpiresAt != nil && share.ExpiresAt.Before(now) {
			continue
		}
		if requireDownload && share.AllowDownload != 1 {
			continue
		}
		count, err := dao.NosShareItem.Ctx(ctx).
			Where(itemCols.ShareId, shareID).
			Where(itemCols.ObjectId, objectId).
			Count()
		if err != nil {
			return false, errs.Wrap(ierrs.ErrDB, err)
		}
		if count > 0 {
			return true, nil
		}
	}
	return false, nil
}

func hasSuperAdminRole(roleCodes []string) bool {
	for _, roleCode := range roleCodes {
		if roleCode == consts.SuperAdminRoleCode {
			return true
		}
	}
	return false
}

func normalizeSha256(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return "", nil
	}
	if len(normalized) != 64 {
		return "", errs.New(ierrs.ErrNosParameterInvalid, "invalid sha256")
	}
	if _, err := hex.DecodeString(normalized); err != nil {
		return "", errs.New(ierrs.ErrNosParameterInvalid, "invalid sha256")
	}
	return normalized, nil
}

func resolveMultipartChunkSize(chunkSize, fileSize int64, totalParts int) int64 {
	if chunkSize > 0 {
		return chunkSize
	}
	if fileSize <= 0 {
		return 0
	}
	if totalParts <= 1 {
		return fileSize
	}
	partCount := int64(totalParts)
	resolved := fileSize / partCount
	if fileSize%partCount != 0 {
		resolved++
	}
	if resolved <= 0 {
		return fileSize
	}
	return resolved
}

func normalizeObjectURLAccessType(accessType, visibility string) string {
	if strings.EqualFold(strings.TrimSpace(accessType), "private") {
		return "private"
	}
	if normalizeVisibility(visibility) == consts.NosVisibilityPublic {
		return "public"
	}
	return "private"
}

func buildUploadedChunkIndexes(progress *storager.UploadProgress) []int {
	if progress == nil || len(progress.UploadedParts) == 0 {
		return []int{}
	}
	indexes := make([]int, 0, len(progress.UploadedParts))
	seen := make(map[int]struct{}, len(progress.UploadedParts))
	for _, part := range progress.UploadedParts {
		index := part.PartNumber - 1
		if index < 0 {
			continue
		}
		if _, ok := seen[index]; ok {
			continue
		}
		seen[index] = struct{}{}
		indexes = append(indexes, index)
	}
	sort.Ints(indexes)
	return indexes
}

func progressPartNumbers(progress *storager.UploadProgress) []int {
	if progress == nil || len(progress.UploadedParts) == 0 {
		return []int{}
	}
	return progressPartNumbersFromResults(progress.UploadedParts)
}

func progressPartNumbersFromResults(parts []storager.UploadPartResult) []int {
	if len(parts) == 0 {
		return []int{}
	}
	numbers := make([]int, 0, len(parts))
	seen := make(map[int]struct{}, len(parts))
	for _, part := range parts {
		if part.PartNumber <= 0 {
			continue
		}
		if _, ok := seen[part.PartNumber]; ok {
			continue
		}
		seen[part.PartNumber] = struct{}{}
		numbers = append(numbers, part.PartNumber)
	}
	sort.Ints(numbers)
	return numbers
}

func chunkIndexesFromResults(parts []storager.UploadPartResult) []int {
	if len(parts) == 0 {
		return []int{}
	}
	indexes := make([]int, 0, len(parts))
	seen := make(map[int]struct{}, len(parts))
	for _, part := range parts {
		if part.PartNumber <= 0 {
			continue
		}
		index := part.PartNumber - 1
		if _, ok := seen[index]; ok {
			continue
		}
		seen[index] = struct{}{}
		indexes = append(indexes, index)
	}
	sort.Ints(indexes)
	return indexes
}

func (s *sNos) resolveDirectCompleteParts(ctx context.Context, session *nosUploadSession, requested []*commondto.NosMultipartCompletePart) ([]storager.CompletePart, error) {
	if session == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	driver, err := getStorageDriver(session.Driver)
	if err != nil {
		return nil, err
	}
	collected := make(map[int]string, session.TotalParts)
	listedParts, listErr := driver.ListParts(ctx, session.DriverUploadId)
	if listErr == nil {
		for _, part := range listedParts {
			if part.PartNumber <= 0 || part.ETag == "" {
				continue
			}
			collected[part.PartNumber] = part.ETag
		}
	}
	for _, part := range requested {
		if part == nil || part.PartNumber <= 0 || strings.TrimSpace(part.ETag) == "" {
			continue
		}
		collected[part.PartNumber] = strings.TrimSpace(part.ETag)
	}
	if session.TotalParts <= 0 {
		session.TotalParts = len(collected)
	}
	completeParts := make([]storager.CompletePart, 0, len(collected))
	for partNumber := 1; partNumber <= session.TotalParts; partNumber++ {
		etag := collected[partNumber]
		if etag == "" {
			return nil, errs.New(ierrs.ErrNosParameterInvalid, fmt.Sprintf("missing multipart etag for part %d", partNumber))
		}
		completeParts = append(completeParts, storager.CompletePart{
			PartNumber: partNumber,
			ETag:       etag,
		})
	}
	return completeParts, nil
}

type byteCounter struct {
	size int64
}

func (c *byteCounter) Write(p []byte) (int, error) {
	c.size += int64(len(p))
	return len(p), nil
}

func (c *byteCounter) Size() int64 {
	return c.size
}

func jsonString(data *gjson.Json) string {
	if data == nil || data.IsNil() {
		return ""
	}
	return data.MustToJsonString()
}

func (s *sNos) isSupportedThumbnailType(kind string) bool {
	return kind == storager.KindImg || kind == storager.KindVideo
}

func getStorageDriver(name string) (storager.StorageDriver, error) {
	driver := storager.GetManager().Get(name)
	if driver == nil {
		return nil, errs.New(ierrs.ErrNosDriverNotFound, name)
	}
	return driver, nil
}
