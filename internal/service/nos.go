package service

import (
	"context"
	"io"
	"mime/multipart"

	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/commondto"
	"iTi-FrameGo/internal/model/model/systemdto"
)

type (
	INos interface {
		UploadObjects(ctx context.Context, files []*multipart.FileHeader, in *commondto.NosObjectUploadInp) (*commondto.NosObjectUploadModel, error)
		PreflightObjectUpload(ctx context.Context, in *commondto.NosObjectPreflightInp) (*commondto.NosObjectPreflightModel, error)
		OverwriteObject(ctx context.Context, objectId string, content *multipart.FileHeader) (*commondto.NosObjectUploadItem, error)
		InitiateMultipart(ctx context.Context, in *commondto.NosMultipartInitiateInp) (*commondto.NosMultipartInitiateModel, error)
		UploadSessionContent(ctx context.Context, uploadId string, content *multipart.FileHeader) (*commondto.NosMultipartCompleteModel, error)
		UploadSessionContentStream(ctx context.Context, uploadId string, reader io.Reader, size int64, contentType string) (*commondto.NosMultipartCompleteModel, error)
		UploadMultipartPart(ctx context.Context, in *commondto.NosMultipartUploadPartInp, content *multipart.FileHeader) (*commondto.NosMultipartUploadPartModel, error)
		UploadMultipartPartStream(ctx context.Context, in *commondto.NosMultipartUploadPartInp, reader io.Reader, size int64) (*commondto.NosMultipartUploadPartModel, error)
		GetMultipartProgress(ctx context.Context, uploadId string) (any, error)
		CompleteMultipart(ctx context.Context, in *commondto.NosMultipartCompleteInp) (*commondto.NosMultipartCompleteModel, error)
		AbortMultipart(ctx context.Context, uploadId string) error
		GetObjectContent(ctx context.Context, objectId string, versionNo int) ([]byte, *entity.NosObject, *entity.NosBlob, error)
		GetObjectURL(ctx context.Context, in *commondto.NosObjectURLInp) (*commondto.NosObjectURLModel, error)
		GetObjectThumbnail(ctx context.Context, objectId string, versionNo, width, height, quality int) ([]byte, string, *entity.NosObject, *entity.NosBlob, error)
		AccessShare(ctx context.Context, shareCode, password string) (*commondto.NosShareAccessModel, error)
	}

	ISysNos interface {
		Rename(ctx context.Context, in *systemdto.NosObjectRenameInp) error
		Delete(ctx context.Context, in *systemdto.NosObjectDeleteInp) error
		UpdateVirtualPath(ctx context.Context, in *systemdto.NosObjectVirtualPathInp) error
		UpdateTags(ctx context.Context, in *systemdto.NosObjectTagsInp) error
		VersionList(ctx context.Context, in *systemdto.NosRevisionQueryInp) (*systemdto.NosRevisionListModel, error)
		RestoreVersion(ctx context.Context, in *systemdto.NosRevisionRestoreInp) error
		CreateShare(ctx context.Context, in *systemdto.NosShareCreateInp) (*systemdto.NosShareModel, error)
		RevokeShare(ctx context.Context, in *systemdto.NosShareRevokeInp) error
		CreateMigrationTask(ctx context.Context, in *systemdto.NosMigrationTaskCreateInp) (*systemdto.NosMigrationTaskModel, error)
		GetMigrationTask(ctx context.Context, in *systemdto.NosMigrationTaskDetailInp) (*systemdto.NosMigrationTaskDetailModel, error)
		RetryMigrationTask(ctx context.Context, in *systemdto.NosMigrationTaskActionInp) error
		CancelMigrationTask(ctx context.Context, in *systemdto.NosMigrationTaskActionInp) error
	}
)

var (
	localNos    INos
	localSysNos ISysNos
)

func Nos() INos {
	if localNos == nil {
		panic("implement not found for interface INos, forgot register?")
	}
	return localNos
}

func RegisterNos(i INos) {
	localNos = i
}

func SysNos() ISysNos {
	if localSysNos == nil {
		panic("implement not found for interface ISysNos, forgot register?")
	}
	return localSysNos
}

func RegisterSysNos(i ISysNos) {
	localSysNos = i
}
