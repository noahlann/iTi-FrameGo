package nos

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path"
	"path/filepath"
	"strings"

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

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

type sNos struct{}

type resolvedObjectResource struct {
	Object   *entity.NosObject
	Revision *entity.NosObjectRevision
	Blob     *entity.NosBlob
	Storage  *entity.NosBlobStorage
}

type preparedUpload struct {
	Filename string
	Name     string
	Ext      string
	Size     int64
	Kind     string
	MimeType string
	Sha256   string
	TempPath string
	Blob     *entity.NosBlob
	Storage  *entity.NosBlobStorage
	Driver   string
}

func init() {
	service.RegisterNos(New())
}

func New() *sNos {
	return &sNos{}
}

func (s *sNos) UploadObjects(ctx context.Context, files []*multipart.FileHeader, in *commondto.NosObjectUploadInp) (*commondto.NosObjectUploadModel, error) {
	if len(files) == 0 {
		return nil, gerror.NewCode(ierrs.ErrNosContentRequired)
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
	mode := "create"
	name, ext := splitFilename(in.Filename)
	if in.TargetObjectId != "" {
		mode = "overwrite"
		obj, objErr := s.getActiveObjectByID(ctx, in.TargetObjectId)
		if objErr != nil {
			return nil, objErr
		}
		name = obj.Name
		ext = obj.Ext
		virtualPath = obj.VirtualPath
		ownerID = obj.OwnerId
	}
	objectKey := buildPhysicalObjectKey(ext)
	managed, err := storager.GetManager().InitiateManagedMultipartUpload(ctx, objectKey, in.TotalParts, driverName,
		storager.WithObjectKey(objectKey),
		storager.WithSize(in.Size),
		storager.WithContentType(storager.GetFileMimeType(ext)),
	)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageOperationFailed, err)
	}
	createdBy := token.UserId(ctx)
	if createdBy == "" {
		createdBy = ownerID
	}
	_, err = dao.NosUploadSession.Ctx(ctx).Data(do.NosUploadSession{
		Id:             guid.S(),
		UploadId:       managed.UploadId,
		Mode:           mode,
		TargetObjectId: gconv.String(in.TargetObjectId),
		OwnerId:        ownerID,
		VirtualPath:    virtualPath,
		Name:           name,
		Ext:            ext,
		Driver:         driverName,
		ObjectKey:      managed.ObjectKey,
		Filename:       in.Filename,
		FileSize:       in.Size,
		TotalParts:     in.TotalParts,
		Status:         consts.NosTaskStatusPending,
		CreatedBy:      createdBy,
	}).Insert()
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	return &commondto.NosMultipartInitiateModel{UploadId: managed.UploadId, ObjectKey: managed.ObjectKey, Status: consts.NosTaskStatusPending}, nil
}

func (s *sNos) UploadMultipartPart(ctx context.Context, in *commondto.NosMultipartUploadPartInp, content []byte) (*commondto.NosMultipartUploadPartModel, error) {
	if in == nil || in.UploadId == "" || in.PartNumber <= 0 || len(content) == 0 {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	size := in.Size
	if size <= 0 {
		size = int64(len(content))
	}
	status, err := storager.GetManager().UploadManagedPart(ctx, in.UploadId, in.PartNumber, bytes.NewReader(content), size)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	_, _ = dao.NosUploadSession.Ctx(ctx).
		Where(dao.NosUploadSession.Columns().UploadId, in.UploadId).
		Data(do.NosUploadSession{Status: consts.NosTaskStatusRunning}).
		Update()
	return &commondto.NosMultipartUploadPartModel{
		UploadId:    in.UploadId,
		PartNumber:  status.Part.PartNumber,
		ETag:        status.Part.ETag,
		Progress:    status.Progress,
		AllUploaded: status.AllUploaded,
	}, nil
}

func (s *sNos) GetMultipartProgress(ctx context.Context, uploadId string) (any, error) {
	progress, err := storager.GetManager().GetManagedUploadProgress(ctx, uploadId)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageOperationFailed, err)
	}
	return progress, nil
}

func (s *sNos) CompleteMultipart(ctx context.Context, in *commondto.NosMultipartCompleteInp) (*commondto.NosMultipartCompleteModel, error) {
	if in == nil || in.UploadId == "" {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	session, err := s.getUploadSession(ctx, in.UploadId)
	if err != nil {
		return nil, err
	}
	objectKey, err := storager.GetManager().CompleteManagedMultipartUpload(ctx, in.UploadId)
	if err != nil {
		_, _ = dao.NosUploadSession.Ctx(ctx).Where(dao.NosUploadSession.Columns().UploadId, in.UploadId).Data(do.NosUploadSession{Status: consts.NosTaskStatusFailed}).Update()
		return nil, errs.Wrap(ierrs.ErrNosStorageMergeFailed, err)
	}
	blob, storage, duplicatedBlob, err := s.ensureBlobFromStoredObject(ctx, session.Driver, objectKey, session.Filename)
	if err != nil {
		_, _ = dao.NosUploadSession.Ctx(ctx).Where(dao.NosUploadSession.Columns().UploadId, in.UploadId).Data(do.NosUploadSession{Status: consts.NosTaskStatusFailed}).Update()
		return nil, err
	}
	var item *commondto.NosObjectUploadItem
	if session.Mode == "overwrite" && session.TargetObjectId != "" {
		item, err = s.overwriteObjectWithBlob(ctx, session.TargetObjectId, blob, storage, duplicatedBlob)
	} else {
		item, err = s.createOrOverwriteBySession(ctx, session, blob, storage, duplicatedBlob)
	}
	if err != nil {
		_, _ = dao.NosUploadSession.Ctx(ctx).Where(dao.NosUploadSession.Columns().UploadId, in.UploadId).Data(do.NosUploadSession{Status: consts.NosTaskStatusFailed}).Update()
		return nil, err
	}
	_, _ = dao.NosUploadSession.Ctx(ctx).Where(dao.NosUploadSession.Columns().UploadId, in.UploadId).Data(do.NosUploadSession{
		Sha256: sessionOrValue(blob.Sha256),
		Status: consts.NosTaskStatusSuccess,
	}).Update()
	return &commondto.NosMultipartCompleteModel{
		UploadId:  in.UploadId,
		ObjectId:  item.ObjectId,
		VersionNo: item.VersionNo,
		BlobId:    item.BlobId,
		ObjectKey: item.StorageKey,
		Noop:      item.Noop,
	}, nil
}

func (s *sNos) AbortMultipart(ctx context.Context, uploadId string) error {
	if uploadId == "" {
		return gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	if err := storager.GetManager().AbortManagedMultipartUpload(ctx, uploadId); err != nil {
		return errs.Wrap(ierrs.ErrNosStorageOperationFailed, err)
	}
	_, err := dao.NosUploadSession.Ctx(ctx).Where(dao.NosUploadSession.Columns().UploadId, uploadId).Data(do.NosUploadSession{Status: consts.NosTaskStatusCanceled}).Update()
	return errs.Wrap(ierrs.ErrDB, err)
}

func (s *sNos) GetObjectContent(ctx context.Context, objectId string, versionNo int) ([]byte, *entity.NosObject, *entity.NosBlob, error) {
	resource, err := s.resolveReadableResource(ctx, objectId, versionNo)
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
	url, err := driver.GetObjectURL(ctx, resource.Storage.StorageKey,
		storager.WithAccessType(in.AccessType),
		storager.WithExpireSeconds(in.ExpireSeconds),
	)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageOperationFailed, err)
	}
	resolvedVersion := resource.Revision.VersionNo
	if in.VersionNo == 0 {
		resolvedVersion = resource.Object.CurrentVersionNo
	}
	return &commondto.NosObjectURLModel{ObjectId: resource.Object.Id, VersionNo: resolvedVersion, URL: url}, nil
}

func (s *sNos) GetObjectThumbnail(ctx context.Context, objectId string, versionNo, width, height, quality int) ([]byte, string, *entity.NosObject, *entity.NosBlob, error) {
	resource, err := s.resolveReadableResource(ctx, objectId, versionNo)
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
	_, _ = dao.NosShare.Ctx(ctx).Where(shareCols.Id, share.Id).Data(g.Map{shareCols.CurrentAccess: share.CurrentAccess + 1, shareCols.UpdatedAt: gtime.Now()}).Update()
	return &commondto.NosShareAccessModel{ShareCode: share.ShareCode, Objects: objects}, nil
}

func (s *sNos) prepareUploadFromFileHeader(ctx context.Context, file *multipart.FileHeader, desiredDriver string) (*preparedUpload, error) {
	if file == nil {
		return nil, gerror.NewCode(ierrs.ErrNosContentRequired)
	}
	src, err := file.Open()
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	defer src.Close()
	tmpFile, err := os.CreateTemp("", "nos-upload-*")
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	defer tmpFile.Close()
	hasher := sha256.New()
	size, err := io.Copy(io.MultiWriter(tmpFile, hasher), src)
	if err != nil {
		_ = os.Remove(tmpFile.Name())
		return nil, errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
	}
	filename := filepath.Base(file.Filename)
	name, ext := splitFilename(filename)
	prepared := &preparedUpload{
		Filename: filename,
		Name:     name,
		Ext:      ext,
		Size:     size,
		Kind:     storager.GetFileKind(ext),
		MimeType: storager.GetFileMimeType(ext),
		Sha256:   hex.EncodeToString(hasher.Sum(nil)),
		TempPath: tmpFile.Name(),
	}
	if err = s.ensureBlobForPreparedUpload(ctx, prepared, desiredDriver); err != nil {
		prepared.cleanup()
		return nil, err
	}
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
		return nil
	}
	blob = &entity.NosBlob{
		Id:        guid.S(),
		Sha256:    prepared.Sha256,
		Size:      prepared.Size,
		Ext:       prepared.Ext,
		Kind:      prepared.Kind,
		MimeType:  prepared.MimeType,
		Status:    consts.StatusEnabled,
		CreatedBy: s.actorID(ctx),
	}
	newStorage.BlobId = blob.Id
	err = dao.NosBlob.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.NosBlob.Ctx(ctx).TX(tx).Data(do.NosBlob{
			Id:        blob.Id,
			Sha256:    blob.Sha256,
			Size:      blob.Size,
			Ext:       blob.Ext,
			Kind:      blob.Kind,
			MimeType:  blob.MimeType,
			Status:    blob.Status,
			CreatedBy: blob.CreatedBy,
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
			return nil
		}
		return errs.Wrap(ierrs.ErrDB, err)
	}
	prepared.Blob = blob
	prepared.Storage = newStorage
	prepared.Driver = newStorage.Driver
	return nil
}

func (s *sNos) ensureBlobFromStoredObject(ctx context.Context, driverName, objectKey, filename string) (*entity.NosBlob, *entity.NosBlobStorage, bool, error) {
	shaValue, size, err := s.computeSha256FromObject(ctx, driverName, objectKey)
	if err != nil {
		return nil, nil, false, err
	}
	name, ext := splitFilename(filename)
	blob, storage, err := s.findBlobBySha256(ctx, shaValue)
	if err != nil {
		return nil, nil, false, err
	}
	if blob != nil && storage != nil {
		_ = s.deletePhysicalObject(ctx, driverName, objectKey)
		return blob, storage, true, nil
	}
	storageEntity := s.newBlobStorageEntity(ctx, driverName, objectKey)
	if blob != nil {
		storageEntity.BlobId = blob.Id
		if err = s.insertBlobStorage(ctx, storageEntity); err != nil {
			return nil, nil, false, err
		}
		return blob, storageEntity, true, nil
	}
	blob = &entity.NosBlob{
		Id:        guid.S(),
		Sha256:    shaValue,
		Size:      size,
		Ext:       ext,
		Kind:      storager.GetFileKind(ext),
		MimeType:  storager.GetFileMimeType(ext),
		Status:    consts.StatusEnabled,
		CreatedBy: s.actorID(ctx),
		CreatedAt: gtime.Now(),
	}
	storageEntity.BlobId = blob.Id
	err = dao.NosBlob.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.NosBlob.Ctx(ctx).TX(tx).Data(do.NosBlob{
			Id:        blob.Id,
			Sha256:    blob.Sha256,
			Size:      blob.Size,
			Ext:       blob.Ext,
			Kind:      blob.Kind,
			MimeType:  blob.MimeType,
			Status:    blob.Status,
			CreatedBy: blob.CreatedBy,
		}).Insert(); err != nil {
			return err
		}
		return s.insertBlobStorageTx(ctx, tx, storageEntity)
	})
	if err != nil {
		otherBlob, otherStorage, findErr := s.findBlobBySha256(ctx, shaValue)
		if findErr == nil && otherBlob != nil && otherStorage != nil {
			_ = s.deletePhysicalObject(ctx, driverName, objectKey)
			return otherBlob, otherStorage, true, nil
		}
		return nil, nil, false, errs.Wrap(ierrs.ErrDB, err)
	}
	_ = name
	return blob, storageEntity, false, nil
}

func (s *sNos) createOrOverwriteBySession(ctx context.Context, session *entity.NosUploadSession, blob *entity.NosBlob, storage *entity.NosBlobStorage, duplicatedBlob bool) (*commondto.NosObjectUploadItem, error) {
	input := &commondto.NosObjectUploadInp{VirtualPath: session.VirtualPath, Visibility: consts.NosVisibilityPrivate}
	prepared := &preparedUpload{
		Filename: buildFilename(session.Name, session.Ext),
		Name:     session.Name,
		Ext:      session.Ext,
		Size:     blob.Size,
		Kind:     blob.Kind,
		MimeType: blob.MimeType,
		Sha256:   blob.Sha256,
		Blob:     blob,
		Storage:  storage,
		Driver:   storage.Driver,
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
		return s.applyBlobToObject(ctx, obj, prepared.Blob, prepared.Storage, duplicatedBlob(prepared.Blob, obj), true)
	}
}

func (s *sNos) overwriteObjectWithPrepared(ctx context.Context, objectId string, prepared *preparedUpload) (*commondto.NosObjectUploadItem, error) {
	return s.overwriteObjectWithBlob(ctx, objectId, prepared.Blob, prepared.Storage, duplicatedBlob(prepared.Blob, nil))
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
	return buildUploadItem(object, prepared.Blob, prepared.Storage, 1, !duplicatedBlob(prepared.Blob, nil), duplicatedBlob(prepared.Blob, nil), false), nil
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
	if err := dao.NosBlob.Ctx(ctx).Where(dao.NosBlob.Columns().Sha256, shaValue).Scan(&blob); err != nil {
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
		VerifiedAt:  gtime.Now(),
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

func (s *sNos) getUploadSession(ctx context.Context, uploadId string) (*entity.NosUploadSession, error) {
	var session *entity.NosUploadSession
	err := dao.NosUploadSession.Ctx(ctx).Where(dao.NosUploadSession.Columns().UploadId, uploadId).Scan(&session)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if session == nil {
		return nil, gerror.NewCode(ierrs.ErrNosTaskNotFound)
	}
	return session, nil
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
	return true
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
	}
	if storage != nil {
		item.Driver = storage.Driver
		item.StorageKey = storage.StorageKey
	}
	item.VersionNo = versionNo
	return item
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

func sessionOrValue(value string) any {
	if value == "" {
		return nil
	}
	return value
}
