package nos

import (
	"context"
	"fmt"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	libscheduler "iTi-FrameGo/internal/library/scheduler"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"

	"iTi-FrameGo/internal/library/storager"
)

const MigrationHandlerKey = "nos.migration.execute"

func init() {
	libscheduler.MustRegister(MigrationHandlerKey, executeMigration, &libscheduler.HandlerMeta{
		Key:         MigrationHandlerKey,
		Name:        "NOS Blob迁移",
		Description: "执行NOS Blob主落点迁移任务",
	})
}

func executeMigration(ctx context.Context, tc *libscheduler.TaskContext) error {
	taskID := gconv.String(tc.Params["migrationTaskId"])
	if taskID == "" {
		return fmt.Errorf("missing migrationTaskId in params")
	}
	var task *entity.NosStorageMigrationTask
	if err := dao.NosStorageMigrationTask.Ctx(ctx).Where(dao.NosStorageMigrationTask.Columns().Id, taskID).Scan(&task); err != nil {
		return errs.Wrap(ierrs.ErrDB, err)
	}
	if task == nil {
		return fmt.Errorf("migration task %s not found", taskID)
	}
	if task.Status == consts.NosTaskStatusCanceled {
		return nil
	}
	_, _ = dao.NosStorageMigrationTask.Ctx(ctx).Where(dao.NosStorageMigrationTask.Columns().Id, taskID).Data(g.Map{dao.NosStorageMigrationTask.Columns().Status: consts.NosTaskStatusRunning, dao.NosStorageMigrationTask.Columns().UpdatedAt: gtime.Now()}).Update()
	var items []*entity.NosStorageMigrationItem
	if err := dao.NosStorageMigrationItem.Ctx(ctx).
		Where(dao.NosStorageMigrationItem.Columns().TaskId, taskID).
		WhereIn(dao.NosStorageMigrationItem.Columns().Status, []string{consts.NosTaskStatusPending, consts.NosTaskStatusFailed}).
		OrderAsc(dao.NosStorageMigrationItem.Columns().CreatedAt).
		Scan(&items); err != nil {
		return errs.Wrap(ierrs.ErrDB, err)
	}
	successCount := task.SuccessCount
	failCount := task.FailCount
	for index, item := range items {
		if canceled, _ := isMigrationCanceled(ctx, taskID); canceled {
			break
		}
		if err := markMigrationItemRunning(ctx, item.Id); err != nil {
			g.Log().Warningf(ctx, "mark migration item running failed: %v", err)
		}
		if err := migrateBlob(ctx, item.BlobId, task.SourceDriver, task.TargetDriver); err != nil {
			failCount++
			_ = markMigrationItemFailed(ctx, item.Id, err.Error())
		} else {
			successCount++
			_ = markMigrationItemSuccess(ctx, item.Id)
		}
		if tc != nil && len(items) > 0 {
			percent := (index + 1) * 100 / len(items)
			tc.ReportProgress(ctx, percent, fmt.Sprintf("已完成 %d/%d", index+1, len(items)))
		}
	}
	finalStatus := consts.NosTaskStatusSuccess
	if failCount > 0 {
		finalStatus = consts.NosTaskStatusFailed
	}
	if canceled, _ := isMigrationCanceled(ctx, taskID); canceled {
		finalStatus = consts.NosTaskStatusCanceled
	}
	_, _ = dao.NosStorageMigrationTask.Ctx(ctx).
		Where(dao.NosStorageMigrationTask.Columns().Id, taskID).
		Data(g.Map{
			dao.NosStorageMigrationTask.Columns().Status:       finalStatus,
			dao.NosStorageMigrationTask.Columns().SuccessCount: successCount,
			dao.NosStorageMigrationTask.Columns().FailCount:    failCount,
			dao.NosStorageMigrationTask.Columns().UpdatedAt:    gtime.Now(),
		}).Update()
	if tc != nil {
		tc.SetResult(g.Map{"migrationTaskId": taskID, "successCount": successCount, "failCount": failCount, "status": finalStatus})
	}
	return nil
}

func migrateBlob(ctx context.Context, blobID, sourceDriverName, targetDriverName string) error {
	var blob *entity.NosBlob
	if err := dao.NosBlob.Ctx(ctx).Where(dao.NosBlob.Columns().Id, blobID).Scan(&blob); err != nil {
		return errs.Wrap(ierrs.ErrDB, err)
	}
	if blob == nil {
		return gerror.NewCode(ierrs.ErrNosBlobNotFound)
	}
	sourceStorage, err := getBlobStorageByDriver(ctx, blobID, sourceDriverName)
	if err != nil {
		return err
	}
	targetStorage, err := getBlobStorageByDriver(ctx, blobID, targetDriverName)
	if err != nil && gerror.Code(err) != ierrs.ErrNosBlobNotFound {
		return err
	}
	if targetStorage == nil {
		srcDriver, err := getStorageDriver(sourceDriverName)
		if err != nil {
			return err
		}
		targetDriver, err := getStorageDriver(targetDriverName)
		if err != nil {
			return err
		}
		reader, err := srcDriver.GetObject(ctx, sourceStorage.StorageKey)
		if err != nil {
			return errs.Wrap(ierrs.ErrNosStorageDownloadFailed, err)
		}
		defer reader.Close()
		newKey := buildPhysicalObjectKey(blob.Ext)
		storageKey, err := targetDriver.PutObject(ctx, reader,
			storager.WithObjectKey(newKey),
			storager.WithSize(blob.Size),
			storager.WithContentType(blob.MimeType),
		)
		if err != nil {
			return errs.Wrap(ierrs.ErrNosStorageUploadFailed, err)
		}
		targetStorage = New().newBlobStorageEntity(ctx, targetDriverName, storageKey)
		targetStorage.BlobId = blobID
	}
	return dao.NosBlobStorage.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.NosBlobStorage.Ctx(ctx).TX(tx).Where(dao.NosBlobStorage.Columns().BlobId, blobID).Data(g.Map{dao.NosBlobStorage.Columns().IsPrimary: 0, dao.NosBlobStorage.Columns().UpdatedAt: gtime.Now()}).Update(); err != nil {
			return errs.Wrap(ierrs.ErrDB, err)
		}
		if exists, err := dao.NosBlobStorage.Ctx(ctx).TX(tx).Where(dao.NosBlobStorage.Columns().Id, targetStorage.Id).Count(); err == nil && exists > 0 {
			_, err = dao.NosBlobStorage.Ctx(ctx).TX(tx).Where(dao.NosBlobStorage.Columns().Id, targetStorage.Id).Data(g.Map{dao.NosBlobStorage.Columns().IsPrimary: 1, dao.NosBlobStorage.Columns().Status: consts.StatusEnabled, dao.NosBlobStorage.Columns().VerifiedAt: gtime.Now(), dao.NosBlobStorage.Columns().UpdatedAt: gtime.Now()}).Update()
			return errs.Wrap(ierrs.ErrDB, err)
		}
		return New().insertBlobStorageTx(ctx, tx, targetStorage)
	})
}

func getBlobStorageByDriver(ctx context.Context, blobID, driverName string) (*entity.NosBlobStorage, error) {
	var storage *entity.NosBlobStorage
	err := dao.NosBlobStorage.Ctx(ctx).
		Where(dao.NosBlobStorage.Columns().BlobId, blobID).
		Where(dao.NosBlobStorage.Columns().Driver, driverName).
		Where(dao.NosBlobStorage.Columns().Status, consts.StatusEnabled).
		OrderDesc(dao.NosBlobStorage.Columns().IsPrimary).
		Scan(&storage)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrDB, err)
	}
	if storage == nil {
		return nil, gerror.NewCode(ierrs.ErrNosBlobNotFound)
	}
	return storage, nil
}

func markMigrationItemRunning(ctx context.Context, itemID string) error {
	_, err := dao.NosStorageMigrationItem.Ctx(ctx).Where(dao.NosStorageMigrationItem.Columns().Id, itemID).Data(g.Map{dao.NosStorageMigrationItem.Columns().Status: consts.NosTaskStatusRunning, dao.NosStorageMigrationItem.Columns().UpdatedAt: gtime.Now()}).Update()
	return errs.Wrap(ierrs.ErrDB, err)
}

func markMigrationItemSuccess(ctx context.Context, itemID string) error {
	_, err := dao.NosStorageMigrationItem.Ctx(ctx).Where(dao.NosStorageMigrationItem.Columns().Id, itemID).Data(g.Map{dao.NosStorageMigrationItem.Columns().Status: consts.NosTaskStatusSuccess, dao.NosStorageMigrationItem.Columns().ErrorMsg: "", dao.NosStorageMigrationItem.Columns().UpdatedAt: gtime.Now()}).Update()
	return errs.Wrap(ierrs.ErrDB, err)
}

func markMigrationItemFailed(ctx context.Context, itemID, message string) error {
	_, err := dao.NosStorageMigrationItem.Ctx(ctx).Where(dao.NosStorageMigrationItem.Columns().Id, itemID).Data(g.Map{dao.NosStorageMigrationItem.Columns().Status: consts.NosTaskStatusFailed, dao.NosStorageMigrationItem.Columns().ErrorMsg: message, dao.NosStorageMigrationItem.Columns().UpdatedAt: gtime.Now()}).Update()
	return errs.Wrap(ierrs.ErrDB, err)
}

func isMigrationCanceled(ctx context.Context, taskID string) (bool, error) {
	var task *entity.NosStorageMigrationTask
	if err := dao.NosStorageMigrationTask.Ctx(ctx).Where(dao.NosStorageMigrationTask.Columns().Id, taskID).Scan(&task); err != nil {
		return false, errs.Wrap(ierrs.ErrDB, err)
	}
	if task == nil {
		return false, gerror.NewCode(ierrs.ErrNosTaskNotFound)
	}
	return task.Status == consts.NosTaskStatusCanceled, nil
}

func buildMigrationSubmitInput(migrationTaskID, sourceDriver, targetDriver string) *libscheduler.SubmitOnceInput {
	return &libscheduler.SubmitOnceInput{
		Name:              fmt.Sprintf("NOS迁移: %s → %s", sourceDriver, targetDriver),
		TaskKey:           MigrationHandlerKey,
		GroupName:         "nos",
		Params:            g.Map{"migrationTaskId": migrationTaskID},
		TimeoutSeconds:    3600,
		RetryCount:        0,
		RetryInterval:     10,
		ConcurrencyPolicy: consts.ConcurrencyPolicyForbid,
		Status:            consts.SchedulerTaskEnabled,
		NextFireAt:        gtime.Now(),
		Description:       "执行NOS Blob存储迁移",
		CreatedBy:         "system",
		UpdatedBy:         "system",
		TriggerNow:        true,
	}
}

func submitMigrationSchedulerTask(ctx context.Context, migrationTaskID, sourceDriver, targetDriver string) (*libscheduler.SubmitResult, error) {
	return libscheduler.SubmitOnce(ctx, buildMigrationSubmitInput(migrationTaskID, sourceDriver, targetDriver))
}

func submitMigrationSchedulerTaskInTx(ctx context.Context, migrationTaskID, sourceDriver, targetDriver string, fn func(ctx context.Context, tx gdb.TX) error) (*libscheduler.SubmitResult, error) {
	return libscheduler.SubmitOnceInTx(ctx, dao.NosStorageMigrationTask.DB(), buildMigrationSubmitInput(migrationTaskID, sourceDriver, targetDriver), fn)
}
