package nos

import (
	"context"
	"fmt"
	"strings"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	utilcrypto "iTi-FrameGo/utility/crypto"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysNos struct{}

func init() {
	service.RegisterSysNos(NewSysNos())
}

func NewSysNos() *sSysNos {
	return &sSysNos{}
}

func (s *sSysNos) Rename(ctx context.Context, in *systemdto.NosObjectRenameInp) error {
	if in == nil || in.ObjectId == "" || strings.TrimSpace(in.Name) == "" {
		return gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	obj, err := New().getActiveObjectByID(ctx, in.ObjectId)
	if err != nil {
		return err
	}
	newName := strings.TrimSpace(in.Name)
	slotKey := buildSlotKey(obj.OwnerId, obj.VirtualPath, newName, obj.Ext)
	other, err := New().findActiveObjectBySlot(ctx, slotKey)
	if err != nil {
		return err
	}
	if other != nil && other.Id != obj.Id {
		return errs.New(ierrs.ErrNosParameterInvalid, "nos object slot already exists")
	}
	_, err = dao.NosObject.Ctx(ctx).
		Where(dao.NosObject.Columns().Id, obj.Id).
		Data(g.Map{
			dao.NosObject.Columns().Name:      newName,
			dao.NosObject.Columns().SlotKey:   slotKey,
			dao.NosObject.Columns().UpdatedBy: New().actorIDWithFallback(ctx, obj.OwnerId),
			dao.NosObject.Columns().UpdatedAt: gtime.Now(),
		}).Update()
	return errs.Wrap(ierrs.ErrDB, err)
}

func (s *sSysNos) Delete(ctx context.Context, in *systemdto.NosObjectDeleteInp) error {
	if in == nil || in.ObjectId == "" {
		return gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	obj, err := New().getObjectByIDUnscoped(ctx, in.ObjectId)
	if err != nil {
		return err
	}
	if obj.DeletedAt != nil || obj.DeleteToken != "0" {
		return nil
	}
	actorID := New().actorIDWithFallback(ctx, obj.OwnerId)
	nextVersion := obj.CurrentVersionNo + 1
	revisionID := guid.S()
	deleteToken := guid.S()
	err = dao.NosObject.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := gtime.Now()
		if _, err := dao.NosObjectRevision.Ctx(ctx).TX(tx).Data(do.NosObjectRevision{
			Id:               revisionID,
			ObjectId:         obj.Id,
			VersionNo:        nextVersion,
			BlobId:           nil,
			OpType:           "delete",
			SnapshotName:     obj.Name,
			SnapshotExt:      obj.Ext,
			SnapshotKind:     obj.Kind,
			SnapshotSize:     obj.CurrentSize,
			SnapshotMimeType: obj.CurrentMimeType,
			CreatedBy:        actorID,
			CreatedAt:        now,
			Remark:           "soft delete",
		}).Insert(); err != nil {
			return errs.Wrap(ierrs.ErrDB, err)
		}
		_, err := dao.NosObject.Ctx(ctx).TX(tx).
			Where(dao.NosObject.Columns().Id, obj.Id).
			Data(g.Map{
				dao.NosObject.Columns().CurrentRevisionId: revisionID,
				dao.NosObject.Columns().CurrentVersionNo:  nextVersion,
				dao.NosObject.Columns().CurrentBlobId:     "",
				dao.NosObject.Columns().CurrentSize:       0,
				dao.NosObject.Columns().CurrentMimeType:   "",
				dao.NosObject.Columns().DeleteToken:       deleteToken,
				dao.NosObject.Columns().DeletedAt:         now,
				dao.NosObject.Columns().UpdatedBy:         actorID,
				dao.NosObject.Columns().UpdatedAt:         now,
			}).Update()
		return errs.Wrap(ierrs.ErrDB, err)
	})
	return err
}

func (s *sSysNos) UpdateVirtualPath(ctx context.Context, in *systemdto.NosObjectVirtualPathInp) error {
	if in == nil || in.ObjectId == "" {
		return gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	obj, err := New().getActiveObjectByID(ctx, in.ObjectId)
	if err != nil {
		return err
	}
	virtualPath, err := New().normalizeVirtualPath(ctx, in.VirtualPath)
	if err != nil {
		return err
	}
	slotKey := buildSlotKey(obj.OwnerId, virtualPath, obj.Name, obj.Ext)
	other, err := New().findActiveObjectBySlot(ctx, slotKey)
	if err != nil {
		return err
	}
	if other != nil && other.Id != obj.Id {
		return errs.New(ierrs.ErrNosParameterInvalid, "nos object slot already exists")
	}
	_, err = dao.NosObject.Ctx(ctx).
		Where(dao.NosObject.Columns().Id, obj.Id).
		Data(g.Map{
			dao.NosObject.Columns().VirtualPath: virtualPath,
			dao.NosObject.Columns().SlotKey:     slotKey,
			dao.NosObject.Columns().UpdatedBy:   New().actorIDWithFallback(ctx, obj.OwnerId),
			dao.NosObject.Columns().UpdatedAt:   gtime.Now(),
		}).Update()
	return errs.Wrap(ierrs.ErrDB, err)
}

func (s *sSysNos) UpdateTags(ctx context.Context, in *systemdto.NosObjectTagsInp) error {
	if in == nil || in.ObjectId == "" {
		return gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	obj, err := New().getObjectByIDUnscoped(ctx, in.ObjectId)
	if err != nil {
		return err
	}
	_, err = dao.NosObject.Ctx(ctx).
		Where(dao.NosObject.Columns().Id, obj.Id).
		Data(g.Map{
			dao.NosObject.Columns().Tags:      normalizeTags(in.Tags),
			dao.NosObject.Columns().UpdatedBy: New().actorIDWithFallback(ctx, obj.OwnerId),
			dao.NosObject.Columns().UpdatedAt: gtime.Now(),
		}).Update()
	return errs.Wrap(ierrs.ErrDB, err)
}

func (s *sSysNos) VersionList(ctx context.Context, in *systemdto.NosRevisionQueryInp) (*systemdto.NosRevisionListModel, error) {
	if in == nil || in.ObjectId == "" {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	obj, err := New().getObjectByIDUnscoped(ctx, in.ObjectId)
	if err != nil {
		return nil, err
	}
	var revisions []*entity.NosObjectRevision
	err = dao.NosObjectRevision.Ctx(ctx).
		Where(dao.NosObjectRevision.Columns().ObjectId, obj.Id).
		OrderDesc(dao.NosObjectRevision.Columns().VersionNo).
		Scan(&revisions)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	list := make([]*systemdto.NosRevisionItem, 0, len(revisions))
	for _, revision := range revisions {
		list = append(list, &systemdto.NosRevisionItem{
			Id:               revision.Id,
			ObjectId:         revision.ObjectId,
			VersionNo:        revision.VersionNo,
			BlobId:           revision.BlobId,
			OpType:           revision.OpType,
			SourceRevisionId: revision.SourceRevisionId,
			SnapshotName:     revision.SnapshotName,
			SnapshotExt:      revision.SnapshotExt,
			SnapshotKind:     revision.SnapshotKind,
			SnapshotSize:     revision.SnapshotSize,
			SnapshotMimeType: revision.SnapshotMimeType,
			CreatedBy:        revision.CreatedBy,
			CreatedAt:        revision.CreatedAt,
			Remark:           revision.Remark,
			IsCurrent:        revision.Id == obj.CurrentRevisionId,
		})
	}
	return &systemdto.NosRevisionListModel{CurrentVersionNo: obj.CurrentVersionNo, List: list}, nil
}

func (s *sSysNos) RestoreVersion(ctx context.Context, in *systemdto.NosRevisionRestoreInp) error {
	if in == nil || in.ObjectId == "" || in.VersionNo <= 0 {
		return gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	obj, err := New().getObjectByIDUnscoped(ctx, in.ObjectId)
	if err != nil {
		return err
	}
	var revision *entity.NosObjectRevision
	err = dao.NosObjectRevision.Ctx(ctx).
		Where(dao.NosObjectRevision.Columns().ObjectId, obj.Id).
		Where(dao.NosObjectRevision.Columns().VersionNo, in.VersionNo).
		Scan(&revision)
	if err != nil {
		return errs.Wrap(ierrs.ErrDB, err)
	}
	if revision == nil || revision.BlobId == "" {
		return gerror.NewCode(ierrs.ErrNosVersionNotFound)
	}
	if other, err := New().findActiveObjectBySlot(ctx, obj.SlotKey); err != nil {
		return err
	} else if other != nil && other.Id != obj.Id {
		return errs.New(ierrs.ErrNosParameterInvalid, "nos object slot already exists")
	}
	actorID := New().actorIDWithFallback(ctx, obj.OwnerId)
	newVersion := obj.CurrentVersionNo + 1
	newRevisionID := guid.S()
	err = dao.NosObject.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		now := gtime.Now()
		if _, err := dao.NosObjectRevision.Ctx(ctx).TX(tx).Data(do.NosObjectRevision{
			Id:               newRevisionID,
			ObjectId:         obj.Id,
			VersionNo:        newVersion,
			BlobId:           revision.BlobId,
			OpType:           "restore",
			SourceRevisionId: revision.Id,
			SnapshotName:     revision.SnapshotName,
			SnapshotExt:      revision.SnapshotExt,
			SnapshotKind:     revision.SnapshotKind,
			SnapshotSize:     revision.SnapshotSize,
			SnapshotMimeType: revision.SnapshotMimeType,
			CreatedBy:        actorID,
			CreatedAt:        now,
			Remark:           fmt.Sprintf("restore from version %d", revision.VersionNo),
		}).Insert(); err != nil {
			return errs.Wrap(ierrs.ErrDB, err)
		}
		_, err := dao.NosObject.Ctx(ctx).TX(tx).
			Where(dao.NosObject.Columns().Id, obj.Id).
			Data(g.Map{
				dao.NosObject.Columns().Kind:              revision.SnapshotKind,
				dao.NosObject.Columns().CurrentRevisionId: newRevisionID,
				dao.NosObject.Columns().CurrentVersionNo:  newVersion,
				dao.NosObject.Columns().CurrentBlobId:     revision.BlobId,
				dao.NosObject.Columns().CurrentSize:       revision.SnapshotSize,
				dao.NosObject.Columns().CurrentMimeType:   revision.SnapshotMimeType,
				dao.NosObject.Columns().DeleteToken:       "0",
				dao.NosObject.Columns().DeletedAt:         nil,
				dao.NosObject.Columns().UpdatedBy:         actorID,
				dao.NosObject.Columns().UpdatedAt:         now,
			}).Update()
		return errs.Wrap(ierrs.ErrDB, err)
	})
	return err
}

func (s *sSysNos) CreateShare(ctx context.Context, in *systemdto.NosShareCreateInp) (*systemdto.NosShareModel, error) {
	if in == nil || len(in.ObjectIds) == 0 {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	for _, objectID := range in.ObjectIds {
		if _, err := New().getActiveObjectByID(ctx, objectID); err != nil {
			return nil, err
		}
	}
	shareCode, err := s.genShareCode(ctx)
	if err != nil {
		return nil, err
	}
	passwordHash := ""
	if in.Password != "" {
		passwordHash, err = utilcrypto.HashPassword(in.Password)
		if err != nil {
			return nil, errs.Wrap(ierrs.ErrNosParameterInvalid, err)
		}
	}
	var expiresAt *gtime.Time
	if !in.Permanent && strings.TrimSpace(in.ExpiresAt) != "" {
		expiresAt = gtime.New(strings.TrimSpace(in.ExpiresAt))
	}
	share := &entity.NosShare{
		Id:            guid.S(),
		ShareCode:     shareCode,
		ShareType:     in.ShareType,
		PasswordHash:  passwordHash,
		ExpiresAt:     expiresAt,
		Permanent:     gconv.Int(in.Permanent),
		MaxAccess:     in.MaxAccess,
		CurrentAccess: 0,
		AllowDownload: gconv.Int(in.AllowDownload),
		Status:        consts.NosShareStatusActive,
		CreatedBy:     New().actorID(ctx),
		UpdatedBy:     New().actorID(ctx),
		CreatedAt:     gtime.Now(),
		UpdatedAt:     gtime.Now(),
	}
	err = dao.NosShare.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.NosShare.Ctx(ctx).TX(tx).Data(do.NosShare{
			Id:            share.Id,
			ShareCode:     share.ShareCode,
			ShareType:     share.ShareType,
			PasswordHash:  share.PasswordHash,
			ExpiresAt:     share.ExpiresAt,
			Permanent:     share.Permanent,
			MaxAccess:     share.MaxAccess,
			CurrentAccess: share.CurrentAccess,
			AllowDownload: share.AllowDownload,
			Status:        share.Status,
			CreatedBy:     share.CreatedBy,
			UpdatedBy:     share.UpdatedBy,
			CreatedAt:     share.CreatedAt,
			UpdatedAt:     share.UpdatedAt,
		}).Insert(); err != nil {
			return errs.Wrap(ierrs.ErrDB, err)
		}
		for _, objectID := range in.ObjectIds {
			if _, err := dao.NosShareItem.Ctx(ctx).TX(tx).Data(do.NosShareItem{Id: guid.S(), ShareId: share.Id, ObjectId: objectID, CreatedAt: gtime.Now()}).Insert(); err != nil {
				return errs.Wrap(ierrs.ErrDB, err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &systemdto.NosShareModel{Id: share.Id, ShareCode: share.ShareCode, ShareType: share.ShareType, HasPassword: share.PasswordHash != "", AllowDownload: share.AllowDownload == 1, ExpiresAt: share.ExpiresAt, Permanent: share.Permanent == 1, Status: share.Status}, nil
}

func (s *sSysNos) RevokeShare(ctx context.Context, in *systemdto.NosShareRevokeInp) error {
	if in == nil || in.ShareId == "" {
		return gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	_, err := dao.NosShare.Ctx(ctx).Where(dao.NosShare.Columns().Id, in.ShareId).Data(g.Map{dao.NosShare.Columns().Status: consts.NosShareStatusDisabled, dao.NosShare.Columns().UpdatedBy: New().actorID(ctx), dao.NosShare.Columns().UpdatedAt: gtime.Now()}).Update()
	return errs.Wrap(ierrs.ErrDB, err)
}

func (s *sSysNos) CreateMigrationTask(ctx context.Context, in *systemdto.NosMigrationTaskCreateInp) (*systemdto.NosMigrationTaskModel, error) {
	if in == nil || in.SourceDriver == "" || in.TargetDriver == "" || len(in.Items) == 0 {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	if in.SourceDriver == in.TargetDriver {
		return nil, errs.New(ierrs.ErrNosParameterInvalid, "source and target driver must differ")
	}
	taskID := guid.S()
	actorID := New().actorID(ctx)
	items := make([]*entity.NosStorageMigrationItem, 0, len(in.Items))
	for _, item := range in.Items {
		obj, err := New().getObjectByIDUnscoped(ctx, item.ObjectId)
		if err != nil {
			return nil, err
		}
		var revision *entity.NosObjectRevision
		if item.RevisionId != "" {
			err = dao.NosObjectRevision.Ctx(ctx).Where(dao.NosObjectRevision.Columns().Id, item.RevisionId).Where(dao.NosObjectRevision.Columns().ObjectId, obj.Id).Scan(&revision)
		} else {
			err = dao.NosObjectRevision.Ctx(ctx).Where(dao.NosObjectRevision.Columns().Id, obj.CurrentRevisionId).Scan(&revision)
		}
		if err != nil {
			return nil, errs.Wrap(ierrs.ErrDB, err)
		}
		if revision == nil || revision.BlobId == "" {
			return nil, gerror.NewCode(ierrs.ErrNosVersionNotFound)
		}
		items = append(items, &entity.NosStorageMigrationItem{Id: guid.S(), TaskId: taskID, ObjectId: obj.Id, RevisionId: revision.Id, BlobId: revision.BlobId, Status: consts.NosTaskStatusPending, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now()})
	}
	task := &entity.NosStorageMigrationTask{Id: taskID, SourceDriver: in.SourceDriver, TargetDriver: in.TargetDriver, Status: consts.NosTaskStatusPending, TotalCount: len(items), SuccessCount: 0, FailCount: 0, CreatedBy: actorID, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now()}
	_, err := submitMigrationSchedulerTaskInTx(ctx, taskID, task.SourceDriver, task.TargetDriver, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.NosStorageMigrationTask.Ctx(ctx).TX(tx).Data(do.NosStorageMigrationTask{Id: task.Id, SourceDriver: task.SourceDriver, TargetDriver: task.TargetDriver, Status: task.Status, TotalCount: task.TotalCount, SuccessCount: task.SuccessCount, FailCount: task.FailCount, CreatedBy: task.CreatedBy, CreatedAt: task.CreatedAt, UpdatedAt: task.UpdatedAt}).Insert(); err != nil {
			return errs.Wrap(ierrs.ErrDB, err)
		}
		for _, item := range items {
			if _, err := dao.NosStorageMigrationItem.Ctx(ctx).TX(tx).Data(do.NosStorageMigrationItem{Id: item.Id, TaskId: item.TaskId, ObjectId: item.ObjectId, RevisionId: item.RevisionId, BlobId: item.BlobId, Status: item.Status, ErrorMsg: item.ErrorMsg, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}).Insert(); err != nil {
				return errs.Wrap(ierrs.ErrDB, err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &systemdto.NosMigrationTaskModel{Id: task.Id, SourceDriver: task.SourceDriver, TargetDriver: task.TargetDriver, Status: task.Status, TotalCount: task.TotalCount, SuccessCount: task.SuccessCount, FailCount: task.FailCount, CreatedBy: task.CreatedBy, CreatedAt: task.CreatedAt, UpdatedAt: task.UpdatedAt}, nil
}

func (s *sSysNos) GetMigrationTask(ctx context.Context, in *systemdto.NosMigrationTaskDetailInp) (*systemdto.NosMigrationTaskDetailModel, error) {
	if in == nil || in.TaskId == "" {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	var task *entity.NosStorageMigrationTask
	if err := dao.NosStorageMigrationTask.Ctx(ctx).Where(dao.NosStorageMigrationTask.Columns().Id, in.TaskId).Scan(&task); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if task == nil {
		return nil, gerror.NewCode(ierrs.ErrNosTaskNotFound)
	}
	var itemEntities []*entity.NosStorageMigrationItem
	if err := dao.NosStorageMigrationItem.Ctx(ctx).Where(dao.NosStorageMigrationItem.Columns().TaskId, task.Id).OrderAsc(dao.NosStorageMigrationItem.Columns().CreatedAt).Scan(&itemEntities); err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	items := make([]*systemdto.NosMigrationTaskItem, 0, len(itemEntities))
	for _, item := range itemEntities {
		items = append(items, &systemdto.NosMigrationTaskItem{Id: item.Id, TaskId: item.TaskId, ObjectId: item.ObjectId, RevisionId: item.RevisionId, BlobId: item.BlobId, Status: item.Status, ErrorMsg: item.ErrorMsg, UpdatedAt: item.UpdatedAt})
	}
	return &systemdto.NosMigrationTaskDetailModel{NosMigrationTaskModel: &systemdto.NosMigrationTaskModel{Id: task.Id, SourceDriver: task.SourceDriver, TargetDriver: task.TargetDriver, Status: task.Status, TotalCount: task.TotalCount, SuccessCount: task.SuccessCount, FailCount: task.FailCount, CreatedBy: task.CreatedBy, CreatedAt: task.CreatedAt, UpdatedAt: task.UpdatedAt}, Items: items}, nil
}

func (s *sSysNos) RetryMigrationTask(ctx context.Context, in *systemdto.NosMigrationTaskActionInp) error {
	if in == nil || in.TaskId == "" {
		return gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	var task *entity.NosStorageMigrationTask
	if err := dao.NosStorageMigrationTask.Ctx(ctx).Where(dao.NosStorageMigrationTask.Columns().Id, in.TaskId).Scan(&task); err != nil {
		return errs.Wrap(ierrs.ErrDB, err)
	}
	if task == nil {
		return gerror.NewCode(ierrs.ErrNosTaskNotFound)
	}
	_, err := dao.NosStorageMigrationTask.Ctx(ctx).Where(dao.NosStorageMigrationTask.Columns().Id, in.TaskId).Data(g.Map{dao.NosStorageMigrationTask.Columns().Status: consts.NosTaskStatusPending, dao.NosStorageMigrationTask.Columns().UpdatedAt: gtime.Now()}).Update()
	if err != nil {
		return errs.Wrap(ierrs.ErrDB, err)
	}
	_, err = dao.NosStorageMigrationItem.Ctx(ctx).Where(dao.NosStorageMigrationItem.Columns().TaskId, in.TaskId).WhereIn(dao.NosStorageMigrationItem.Columns().Status, []string{consts.NosTaskStatusFailed, consts.NosTaskStatusCanceled}).Data(g.Map{dao.NosStorageMigrationItem.Columns().Status: consts.NosTaskStatusPending, dao.NosStorageMigrationItem.Columns().ErrorMsg: "", dao.NosStorageMigrationItem.Columns().UpdatedAt: gtime.Now()}).Update()
	if err != nil {
		return errs.Wrap(ierrs.ErrDB, err)
	}
	_, err = submitMigrationSchedulerTask(ctx, task.Id, task.SourceDriver, task.TargetDriver)
	return err
}

func (s *sSysNos) CancelMigrationTask(ctx context.Context, in *systemdto.NosMigrationTaskActionInp) error {
	if in == nil || in.TaskId == "" {
		return gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	_, err := dao.NosStorageMigrationTask.Ctx(ctx).Where(dao.NosStorageMigrationTask.Columns().Id, in.TaskId).Data(g.Map{dao.NosStorageMigrationTask.Columns().Status: consts.NosTaskStatusCanceled, dao.NosStorageMigrationTask.Columns().UpdatedAt: gtime.Now()}).Update()
	return errs.Wrap(ierrs.ErrDB, err)
}

func (s *sSysNos) genShareCode(ctx context.Context) (string, error) {
	for i := 0; i < 10; i++ {
		code := strings.ToLower(guid.S())[:8]
		var count int
		if count, _ = dao.NosShare.Ctx(ctx).Where(dao.NosShare.Columns().ShareCode, code).Count(); count == 0 {
			return code, nil
		}
	}
	return "", errs.New(ierrs.ErrNosParameterInvalid, "failed to allocate share code")
}
