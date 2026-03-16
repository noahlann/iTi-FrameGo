package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	libscheduler "iTi-FrameGo/internal/library/scheduler"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysScheduler struct{}

func NewSysScheduler() *sSysScheduler {
	return &sSysScheduler{}
}

func init() {
	service.RegisterSysScheduler(NewSysScheduler())
}

func (s *sSysScheduler) ListOrPage(ctx context.Context, in *systemdto.SchedulerTaskQueryInp) (*systemdto.SchedulerTaskListModel, int, error) {
	mod := dao.SysSchedulerTask.Ctx(ctx)
	cols := dao.SysSchedulerTask.Columns()
	var (
		list  []*entity.SysSchedulerTask
		total int
		err   error
	)

	if in != nil {
		if in.Name != "" {
			mod = mod.WhereLike(cols.Name, "%"+in.Name+"%")
		}
		if in.TaskKey != "" {
			mod = mod.WhereLike(cols.TaskKey, "%"+in.TaskKey+"%")
		}
		if in.GroupName != "" {
			mod = mod.Where(cols.GroupName, in.GroupName)
		}
		if in.ScheduleType != "" {
			mod = mod.Where(cols.ScheduleType, in.ScheduleType)
		}
		if in.Status != nil {
			mod = mod.Where(cols.Status, *in.Status)
		}
	}
	mod = mod.OrderAsc(cols.GroupName).OrderAsc(cols.Name).OrderAsc(cols.CreatedAt)
	if in != nil && in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &total, false)
	} else {
		err = mod.Scan(&list)
		total = len(list)
	}
	if err != nil {
		return nil, 0, errs.Wrap(ierrs.ErrSysSchedulerListQueryFailed, err)
	}
	return &systemdto.SchedulerTaskListModel{List: list}, total, nil
}

func (s *sSysScheduler) Detail(ctx context.Context, in *systemdto.SchedulerTaskDetailInp) (*systemdto.SchedulerTaskDetailModel, error) {
	var item *entity.SysSchedulerTask
	if err := dao.SysSchedulerTask.Ctx(ctx).Where(dao.SysSchedulerTask.Columns().Id, in.Id).Scan(&item); err != nil {
		return nil, errs.Wrap(ierrs.ErrSysSchedulerDetailQueryFailed, err)
	}
	if item == nil {
		return nil, errs.New(ierrs.ErrSysSchedulerNotFound)
	}
	return &systemdto.SchedulerTaskDetailModel{SysSchedulerTask: item}, nil
}

func (s *sSysScheduler) Create(ctx context.Context, in *systemdto.SchedulerTaskCreateInp) error {
	if !libscheduler.DefaultRegistry().Exists(in.TaskKey) {
		return errs.New(gcode.WithCode(ierrs.ErrSysSchedulerHandlerNotFound, in.TaskKey))
	}
	if exists, err := dao.SysSchedulerTask.Ctx(ctx).Where(dao.SysSchedulerTask.Columns().TaskKey, in.TaskKey).Count(); err != nil {
		return errs.Wrap(ierrs.ErrSysSchedulerDetailQueryFailed, err)
	} else if exists > 0 {
		return errs.New(gcode.WithCode(ierrs.ErrSysSchedulerTaskKeyExists, in.TaskKey))
	}
	item, err := s.buildTaskForCreate(in)
	if err != nil {
		return err
	}
	item.Id = guid.S()
	item.CreatedBy = token.UserId(ctx)
	item.UpdatedBy = token.UserId(ctx)
	if _, err = dao.SysSchedulerTask.Ctx(ctx).Data(item).Insert(); err != nil {
		return errs.Wrap(ierrs.ErrSysSchedulerCreateFailed, err)
	}
	service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{Module: consts.SchedulerAuditModule, Action: "创建任务", TargetType: "scheduler_task", TargetId: item.Id, NewValue: item})
	return nil
}

func (s *sSysScheduler) Update(ctx context.Context, in *systemdto.SchedulerTaskUpdateInp) error {
	cols := dao.SysSchedulerTask.Columns()
	var oldItem *entity.SysSchedulerTask
	if err := dao.SysSchedulerTask.Ctx(ctx).Where(cols.Id, in.Id).Scan(&oldItem); err != nil {
		return errs.Wrap(ierrs.ErrSysSchedulerDetailQueryFailed, err)
	}
	if oldItem == nil {
		return errs.New(ierrs.ErrSysSchedulerNotFound)
	}
	if !libscheduler.DefaultRegistry().Exists(in.TaskKey) {
		return errs.New(gcode.WithCode(ierrs.ErrSysSchedulerHandlerNotFound, in.TaskKey))
	}
	count, err := dao.SysSchedulerTask.Ctx(ctx).Where(cols.TaskKey, in.TaskKey).WhereNot(cols.Id, in.Id).Count()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysSchedulerDetailQueryFailed, err)
	}
	if count > 0 {
		return errs.New(gcode.WithCode(ierrs.ErrSysSchedulerTaskKeyExists, in.TaskKey))
	}
	item, err := s.buildTaskForUpdate(oldItem, in)
	if err != nil {
		return err
	}
	item.UpdatedBy = token.UserId(ctx)
	if _, err = dao.SysSchedulerTask.Ctx(ctx).Where(cols.Id, in.Id).Data(item).Update(); err != nil {
		return errs.Wrap(ierrs.ErrSysSchedulerUpdateFailed, err)
	}
	service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{Module: consts.SchedulerAuditModule, Action: "更新任务", TargetType: "scheduler_task", TargetId: in.Id, OldValue: oldItem, NewValue: item})
	return nil
}

func (s *sSysScheduler) Delete(ctx context.Context, in *systemdto.SchedulerTaskActionInp) error {
	cols := dao.SysSchedulerTask.Columns()
	var list []*entity.SysSchedulerTask
	if err := dao.SysSchedulerTask.Ctx(ctx).WhereIn(cols.Id, in.Ids).Scan(&list); err != nil {
		return errs.Wrap(ierrs.ErrSysSchedulerDetailQueryFailed, err)
	}
	for _, item := range list {
		if item.IsBuiltin == 1 {
			return errs.New(gcode.WithCode(ierrs.ErrSysSchedulerBuiltinProtected, item.Name))
		}
	}
	if _, err := dao.SysSchedulerTask.Ctx(ctx).WhereIn(cols.Id, in.Ids).Delete(); err != nil {
		return errs.Wrap(ierrs.ErrSysSchedulerDeleteFailed, err)
	}
	for _, item := range list {
		service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{Module: consts.SchedulerAuditModule, Action: "删除任务", TargetType: "scheduler_task", TargetId: item.Id, OldValue: item})
	}
	return nil
}

func (s *sSysScheduler) Enable(ctx context.Context, in *systemdto.SchedulerTaskActionInp) error {
	return s.updateStatus(ctx, in.Ids, consts.SchedulerTaskEnabled)
}

func (s *sSysScheduler) Disable(ctx context.Context, in *systemdto.SchedulerTaskActionInp) error {
	return s.updateStatus(ctx, in.Ids, consts.SchedulerTaskDisabled)
}

func (s *sSysScheduler) Trigger(ctx context.Context, in *systemdto.SchedulerTaskTriggerInp) (*systemdto.SchedulerTriggerModel, error) {
	var item *entity.SysSchedulerTask
	if err := dao.SysSchedulerTask.Ctx(ctx).Where(dao.SysSchedulerTask.Columns().Id, in.Id).Scan(&item); err != nil {
		return nil, errs.Wrap(ierrs.ErrSysSchedulerDetailQueryFailed, err)
	}
	if item == nil {
		return nil, errs.New(ierrs.ErrSysSchedulerNotFound)
	}
	eng := libscheduler.GetDefault()
	if eng == nil {
		return nil, errs.New(ierrs.ErrSysSchedulerConfigLoadFailed)
	}
	logID, err := eng.Trigger(ctx, item)
	if err != nil {
		return nil, errs.WrapIfNoCode(ierrs.ErrSysSchedulerTriggerFailed, err)
	}
	service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{Module: consts.SchedulerAuditModule, Action: "手动触发任务", TargetType: "scheduler_task", TargetId: item.Id, NewValue: g.Map{"logId": logID}})
	return &systemdto.SchedulerTriggerModel{LogId: logID}, nil
}

func (s *sSysScheduler) LogPage(ctx context.Context, in *systemdto.SchedulerLogQueryInp) (*systemdto.SchedulerLogListModel, int, error) {
	cols := dao.SysSchedulerLog.Columns()
	mod := dao.SysSchedulerLog.Ctx(ctx).OrderDesc(cols.CreatedAt)
	var (
		list  []*entity.SysSchedulerLog
		total int
		err   error
	)
	if in.TaskId != "" {
		mod = mod.Where(cols.TaskId, in.TaskId)
	}
	if in.TaskKey != "" {
		mod = mod.WhereLike(cols.TaskKey, "%"+in.TaskKey+"%")
	}
	if in.TaskName != "" {
		mod = mod.WhereLike(cols.TaskName, "%"+in.TaskName+"%")
	}
	if in.TriggerType != "" {
		mod = mod.Where(cols.TriggerType, in.TriggerType)
	}
	if in.Status != nil {
		mod = mod.Where(cols.Status, *in.Status)
	}
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}
	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &total, false)
	} else {
		err = mod.Scan(&list)
		total = len(list)
	}
	if err != nil {
		return nil, 0, errs.Wrap(ierrs.ErrSysSchedulerLogListQueryFailed, err)
	}
	return &systemdto.SchedulerLogListModel{List: list}, total, nil
}

func (s *sSysScheduler) LogDetail(ctx context.Context, in *systemdto.SchedulerLogDetailInp) (*entity.SysSchedulerLog, error) {
	var item *entity.SysSchedulerLog
	if err := dao.SysSchedulerLog.Ctx(ctx).Where(dao.SysSchedulerLog.Columns().Id, in.Id).Scan(&item); err != nil {
		return nil, errs.Wrap(ierrs.ErrSysSchedulerLogDetailQueryFailed, err)
	}
	if item == nil {
		return nil, errs.New(ierrs.ErrSysSchedulerNotFound)
	}
	return item, nil
}

func (s *sSysScheduler) LogDelete(ctx context.Context, in *systemdto.SchedulerTaskActionInp) error {
	if _, err := dao.SysSchedulerLog.Ctx(ctx).WhereIn(dao.SysSchedulerLog.Columns().Id, in.Ids).Delete(); err != nil {
		return errs.Wrap(ierrs.ErrSysSchedulerLogDeleteFailed, err)
	}
	return nil
}

func (s *sSysScheduler) LogClean(ctx context.Context, retentionDays int) error {
	if retentionDays <= 0 {
		retentionDays = 30
	}
	_, err := dao.SysSchedulerLog.Ctx(ctx).WhereLT(dao.SysSchedulerLog.Columns().CreatedAt, gtime.Now().AddDate(0, 0, -retentionDays)).Delete()
	return errs.Wrap(ierrs.ErrSysSchedulerLogCleanFailed, err)
}

func (s *sSysScheduler) RegisteredHandlers(ctx context.Context) []*libscheduler.HandlerMeta {
	return libscheduler.DefaultRegistry().List()
}

func (s *sSysScheduler) updateStatus(ctx context.Context, ids []string, status int) error {
	cols := dao.SysSchedulerTask.Columns()
	var list []*entity.SysSchedulerTask
	if err := dao.SysSchedulerTask.Ctx(ctx).WhereIn(cols.Id, ids).Scan(&list); err != nil {
		return errs.Wrap(ierrs.ErrSysSchedulerDetailQueryFailed, err)
	}
	for _, item := range list {
		data := g.Map{cols.Status: status, cols.UpdatedBy: token.UserId(ctx), cols.CurrentRetry: 0}
		if status == consts.SchedulerTaskEnabled {
			nextFireAt, err := s.resolveNextFireAt(item)
			if err != nil {
				return err
			}
			data[cols.NextFireAt] = nextFireAt
		}
		if _, err := dao.SysSchedulerTask.Ctx(ctx).Where(cols.Id, item.Id).Data(data).Update(); err != nil {
			return errs.Wrap(ierrs.ErrSysSchedulerStatusUpdateFailed, err)
		}
		action := "禁用任务"
		if status == consts.SchedulerTaskEnabled {
			action = "启用任务"
		}
		service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{Module: consts.SchedulerAuditModule, Action: action, TargetType: "scheduler_task", TargetId: item.Id, OldValue: item, NewValue: g.Map{"status": status}})
	}
	return nil
}

func (s *sSysScheduler) buildTaskForCreate(in *systemdto.SchedulerTaskCreateInp) (*entity.SysSchedulerTask, error) {
	item := &entity.SysSchedulerTask{
		Name:              in.Name,
		TaskKey:           in.TaskKey,
		TaskCode:          in.TaskKey,
		GroupName:         in.GroupName,
		ScheduleType:      in.ScheduleType,
		CronExpr:          in.CronExpr,
		IntervalSeconds:   in.IntervalSeconds,
		Timezone:          in.Timezone,
		Params:            in.Params,
		TimeoutSeconds:    in.TimeoutSeconds,
		RetryCount:        in.RetryCount,
		RetryInterval:     in.RetryInterval,
		ConcurrencyPolicy: in.ConcurrencyPolicy,
		Status:            in.Status,
		Running:           consts.SchedulerRunningNo,
		Description:       in.Description,
		DependsOn:         in.DependsOn,
		NextFireAt:        in.NextFireAt,
	}
	if err := libscheduler.ValidateTask(item); err != nil {
		return nil, err
	}
	if item.ScheduleType != consts.ScheduleTypeOnce && item.Status == consts.SchedulerTaskEnabled {
		var err error
		item.NextFireAt, err = libscheduler.NextFireForTask(item, gtime.Now().Time)
		if err != nil {
			return nil, err
		}
	}
	return item, nil
}

func (s *sSysScheduler) buildTaskForUpdate(oldItem *entity.SysSchedulerTask, in *systemdto.SchedulerTaskUpdateInp) (*entity.SysSchedulerTask, error) {
	item := &entity.SysSchedulerTask{
		Id:                oldItem.Id,
		Name:              in.Name,
		TaskKey:           in.TaskKey,
		TaskCode:          oldItem.TaskCode,
		GroupName:         in.GroupName,
		ScheduleType:      in.ScheduleType,
		CronExpr:          in.CronExpr,
		IntervalSeconds:   in.IntervalSeconds,
		Timezone:          in.Timezone,
		Params:            in.Params,
		TimeoutSeconds:    in.TimeoutSeconds,
		RetryCount:        in.RetryCount,
		RetryInterval:     in.RetryInterval,
		CurrentRetry:      0,
		ConcurrencyPolicy: in.ConcurrencyPolicy,
		Status:            in.Status,
		Running:           oldItem.Running,
		LastFireAt:        oldItem.LastFireAt,
		Description:       in.Description,
		DependsOn:         in.DependsOn,
		IsBuiltin:         oldItem.IsBuiltin,
		CreatedBy:         oldItem.CreatedBy,
		NextFireAt:        in.NextFireAt,
	}
	if err := libscheduler.ValidateTask(item); err != nil {
		return nil, err
	}
	if item.ScheduleType != consts.ScheduleTypeOnce && item.Status == consts.SchedulerTaskEnabled {
		var err error
		item.NextFireAt, err = libscheduler.NextFireForTask(item, gtime.Now().Time)
		if err != nil {
			return nil, err
		}
	}
	return item, nil
}

func (s *sSysScheduler) resolveNextFireAt(item *entity.SysSchedulerTask) (*gtime.Time, error) {
	if item.ScheduleType == consts.ScheduleTypeOnce {
		return item.NextFireAt, nil
	}
	return libscheduler.NextFireForTask(item, gtime.Now().Time)
}
