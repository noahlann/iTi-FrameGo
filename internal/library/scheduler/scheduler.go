package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	iconfig "iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/utility/errs"
	"iTi-FrameGo/utility/util"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/grpool"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/os/gtimer"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

type Scheduler struct {
	registry  *HandlerRegistry
	pool      *grpool.Pool
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	running   atomic.Bool
	scanEntry *gtimer.Entry
	config    *model.SchedulerConfig
}

var (
	defaultScheduler *Scheduler
	defaultOnce      sync.Once
)

func defaultConfig() *model.SchedulerConfig {
	return &model.SchedulerConfig{
		Enabled:          true,
		ScanInterval:     5,
		WorkerPoolSize:   20,
		MisfireThreshold: 300,
		LogRetentionDays: 30,
	}
}

func Init(ctx context.Context) {
	defaultOnce.Do(func() {
		conf, err := iconfig.GetScheduler(ctx)
		if err != nil {
			conf = defaultConfig()
			if gerror.Code(err).Code() != gcode.CodeNotFound.Code() {
				g.Log("cron").Warningf(ctx, "load scheduler config failed, use defaults: %+v", err)
			}
		}
		normalizeConfig(conf)
		defaultScheduler = New(ctx, conf, DefaultRegistry())
		defaultScheduler.recoverStaleState(ctx)
		defaultScheduler.syncBuiltinTasks(ctx)
		defaultScheduler.registerShutdownHook()
		defaultScheduler.Start(ctx)
	})
}

func New(ctx context.Context, conf *model.SchedulerConfig, registry *HandlerRegistry) *Scheduler {
	if conf == nil {
		conf = defaultConfig()
	}
	normalizeConfig(conf)
	if registry == nil {
		registry = DefaultRegistry()
	}
	parent := context.Background()
	if ctx != nil {
		parent = ctx
	}
	baseCtx, cancel := context.WithCancel(parent)
	return &Scheduler{
		registry: registry,
		pool:     grpool.New(conf.WorkerPoolSize),
		ctx:      baseCtx,
		cancel:   cancel,
		config:   conf,
	}
}

func normalizeConfig(conf *model.SchedulerConfig) {
	if conf.ScanInterval <= 0 {
		conf.ScanInterval = 5
	}
	if conf.WorkerPoolSize <= 0 {
		conf.WorkerPoolSize = 20
	}
	if conf.MisfireThreshold <= 0 {
		conf.MisfireThreshold = 300
	}
	if conf.LogRetentionDays <= 0 {
		conf.LogRetentionDays = 30
	}
}

func GetDefault() *Scheduler {
	return defaultScheduler
}

func (s *Scheduler) Registry() *HandlerRegistry {
	if s == nil {
		return DefaultRegistry()
	}
	return s.registry
}

func (s *Scheduler) Config() *model.SchedulerConfig {
	if s == nil {
		return nil
	}
	return s.config
}

// IsRunning 返回 scheduler 是否正在运行。
func (s *Scheduler) IsRunning() bool {
	if s == nil {
		return false
	}
	return s.running.Load()
}

func (s *Scheduler) Start(ctx context.Context) {
	if s == nil || !s.config.Enabled {
		g.Log("cron").Info(ctx, "scheduler disabled, skip start")
		return
	}
	if !s.running.CompareAndSwap(false, true) {
		return
	}
	s.scanEntry = gtimer.AddSingleton(s.ctx, time.Duration(s.config.ScanInterval)*time.Second, func(ctx context.Context) {
		s.scan(ctx)
	})
	g.Log("cron").Infof(ctx, "scheduler started, scanInterval=%ds, workerPoolSize=%d", s.config.ScanInterval, s.config.WorkerPoolSize)
}

func (s *Scheduler) Stop(ctx context.Context) {
	if s == nil {
		return
	}
	if !s.running.CompareAndSwap(true, false) {
		return
	}
	// 1. 停止扫描，不再产生新任务
	if s.scanEntry != nil {
		s.scanEntry.Close()
	}
	// 2. cancel context，通知执行中的 handler 停止
	if s.cancel != nil {
		s.cancel()
	}
	// 3. 先等待所有已 dispatch 的任务完成（或超时）
	waitCh := make(chan struct{})
	go func() {
		defer close(waitCh)
		s.wg.Wait()
	}()
	select {
	case <-waitCh:
	case <-ctx.Done():
		g.Log("cron").Warning(ctx, "scheduler stop canceled by context")
	}
	// 4. 所有任务结束后再关闭 pool
	if s.pool != nil && !s.pool.IsClosed() {
		s.pool.Close()
	}
}

func (s *Scheduler) registerShutdownHook() {
	util.Event().Register(consts.EventServerClose, func(ctx context.Context, args ...any) {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		s.Stop(shutdownCtx)
	})
}

func ValidateTask(task *entity.SysSchedulerTask) error {
	if task == nil {
		return errs.New(ierrs.ErrSysSchedulerNotFound)
	}
	if task.TaskKey == "" {
		return errs.New(ierrs.ErrSysSchedulerHandlerNotFound, "")
	}
	switch task.ScheduleType {
	case consts.ScheduleTypeCron:
		if task.CronExpr == "" {
			return errs.New(gcode.WithCode(ierrs.ErrSysSchedulerInvalidCronExpr, task.CronExpr))
		}
		if _, err := NextFireTimeInTZ(task.CronExpr, time.Now(), normalizeTimezone(task.Timezone)); err != nil {
			return errs.Wrap(gcode.WithCode(ierrs.ErrSysSchedulerInvalidCronExpr, task.CronExpr), err)
		}
	case consts.ScheduleTypeInterval:
		if task.IntervalSeconds <= 0 {
			return errs.New(ierrs.ErrSysSchedulerInvalidInterval)
		}
	case consts.ScheduleTypeOnce:
		if task.NextFireAt == nil {
			return errs.New(ierrs.ErrSysSchedulerOnceFireRequired)
		}
	default:
		return errs.New(gcode.WithCode(ierrs.ErrSysSchedulerInvalidScheduleType, task.ScheduleType))
	}
	return nil
}

func NextFireForTask(task *entity.SysSchedulerTask, after time.Time) (*gtime.Time, error) {
	if task == nil {
		return nil, errs.New(ierrs.ErrSysSchedulerNotFound)
	}
	switch task.ScheduleType {
	case consts.ScheduleTypeCron:
		next, err := NextFireTimeInTZ(task.CronExpr, after, normalizeTimezone(task.Timezone))
		if err != nil {
			return nil, errs.Wrap(gcode.WithCode(ierrs.ErrSysSchedulerInvalidCronExpr, task.CronExpr), err)
		}
		return gtime.New(next), nil
	case consts.ScheduleTypeInterval:
		if task.IntervalSeconds <= 0 {
			return nil, errs.New(ierrs.ErrSysSchedulerInvalidInterval)
		}
		return gtime.New(after.Add(time.Duration(task.IntervalSeconds) * time.Second)), nil
	case consts.ScheduleTypeOnce:
		return nil, nil
	default:
		return nil, errs.New(gcode.WithCode(ierrs.ErrSysSchedulerInvalidScheduleType, task.ScheduleType))
	}
}

func normalizeTimezone(tz string) string {
	if tz == "" {
		return "Asia/Shanghai"
	}
	return tz
}

func (s *Scheduler) Trigger(ctx context.Context, task *entity.SysSchedulerTask) (string, error) {
	if s == nil {
		return "", errs.New(ierrs.ErrSysSchedulerTriggerFailed)
	}
	if task == nil {
		return "", errs.New(ierrs.ErrSysSchedulerNotFound)
	}
	if !s.registry.Exists(task.TaskKey) {
		return "", errs.New(gcode.WithCode(ierrs.ErrSysSchedulerHandlerNotFound, task.TaskKey))
	}

	cols := dao.SysSchedulerTask.Columns()
	logCols := dao.SysSchedulerLog.Columns()
	now := gtime.Now()
	logID := guid.S()
	claimedTask := &entity.SysSchedulerTask{}

	err := dao.SysSchedulerTask.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := tx.Model(dao.SysSchedulerTask.Table()).Where(cols.Id, task.Id).LockUpdate().Scan(&claimedTask); err != nil {
			return errs.Wrap(ierrs.ErrSysSchedulerDetailQueryFailed, err)
		}
		if claimedTask == nil || claimedTask.Id == "" {
			return errs.New(ierrs.ErrSysSchedulerNotFound)
		}
		if claimedTask.ConcurrencyPolicy == consts.ConcurrencyPolicyForbid && claimedTask.Running == consts.SchedulerRunningYes {
			return errs.New(gcode.WithCode(ierrs.ErrSysSchedulerTaskRunning, claimedTask.Name))
		}
		logData := g.Map{
			logCols.Id:           logID,
			logCols.TaskId:       claimedTask.Id,
			logCols.TaskKey:      claimedTask.TaskKey,
			logCols.TaskName:     claimedTask.Name,
			logCols.FireAt:       now,
			logCols.StartAt:      now,
			logCols.Status:       consts.SchedulerLogStatusRunning,
			logCols.TriggerType:  consts.SchedulerTriggerManual,
			logCols.Params:       claimedTask.Params,
			logCols.RetryAttempt: 0,
		}
		if _, err := tx.Model(dao.SysSchedulerLog.Table()).Data(logData).Insert(); err != nil {
			return errs.Wrap(ierrs.ErrSysSchedulerTriggerFailed, err)
		}
		if _, err := tx.Model(dao.SysSchedulerTask.Table()).Where(cols.Id, claimedTask.Id).Data(g.Map{cols.Running: consts.SchedulerRunningYes}).Update(); err != nil {
			return errs.Wrap(ierrs.ErrSysSchedulerStatusUpdateFailed, err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	request := s.buildExecuteRequest(claimedTask, logID, consts.SchedulerTriggerManual, now, 0)
	if err = s.dispatch(ctx, claimedTask, request); err != nil {
		return "", err
	}
	return logID, nil
}

func (s *Scheduler) scan(ctx context.Context) {
	if s == nil || s.ctx.Err() != nil {
		return
	}
	var tasks []*entity.SysSchedulerTask
	cols := dao.SysSchedulerTask.Columns()
	now := gtime.Now()
	err := dao.SysSchedulerTask.Ctx(ctx).
		Where(cols.Status, consts.SchedulerTaskEnabled).
		WhereNotNull(cols.NextFireAt).
		WhereLTE(cols.NextFireAt, now).
		OrderAsc(cols.NextFireAt).
		Limit(max(100, s.config.WorkerPoolSize*4)).
		Scan(&tasks)
	if err != nil {
		g.Log("cron").Errorf(ctx, "scheduler query due tasks failed: %+v", err)
		return
	}
	for _, task := range tasks {
		if err = s.claimAndDispatch(ctx, task.Id, now); err != nil {
			g.Log("cron").Warningf(ctx, "scheduler claim task failed, id=%s, err=%+v", task.Id, err)
		}
	}
}

func (s *Scheduler) claimAndDispatch(ctx context.Context, taskID string, now *gtime.Time) error {
	cols := dao.SysSchedulerTask.Columns()
	logCols := dao.SysSchedulerLog.Columns()
	var claimedTask *entity.SysSchedulerTask
	var request *ExecuteRequest

	err := dao.SysSchedulerTask.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var task entity.SysSchedulerTask
		if err := tx.Model(dao.SysSchedulerTask.Table()).Where(cols.Id, taskID).LockUpdate().Scan(&task); err != nil {
			return errs.Wrap(ierrs.ErrSysSchedulerDetailQueryFailed, err)
		}
		if task.Id == "" || task.Status != consts.SchedulerTaskEnabled || task.NextFireAt == nil || task.NextFireAt.After(now) {
			return nil
		}
		claimedTask = &task

		if s.isMisfire(&task, now) {
			return s.writeSkipLogTx(ctx, tx, &task, now, "misfire skipped")
		}
		if task.ConcurrencyPolicy == consts.ConcurrencyPolicyForbid && task.Running == consts.SchedulerRunningYes {
			return s.writeSkipLogTx(ctx, tx, &task, now, "task already running, skipped")
		}

		logID := guid.S()
		nextFireAt, err := s.nextAfterClaim(&task)
		if err != nil {
			return err
		}
		logData := g.Map{
			logCols.Id:           logID,
			logCols.TaskId:       task.Id,
			logCols.TaskKey:      task.TaskKey,
			logCols.TaskName:     task.Name,
			logCols.FireAt:       task.NextFireAt,
			logCols.StartAt:      now,
			logCols.Status:       consts.SchedulerLogStatusRunning,
			logCols.TriggerType:  consts.SchedulerTriggerAuto,
			logCols.Params:       task.Params,
			logCols.RetryAttempt: task.CurrentRetry,
		}
		if _, err = tx.Model(dao.SysSchedulerLog.Table()).Data(logData).Insert(); err != nil {
			return errs.Wrap(ierrs.ErrSysSchedulerTriggerFailed, err)
		}

		taskUpdate := g.Map{
			cols.Running:      consts.SchedulerRunningYes,
			cols.LastFireAt:   task.NextFireAt,
			cols.NextFireAt:   nextFireAt,
			cols.CurrentRetry: task.CurrentRetry,
		}
		if _, err = tx.Model(dao.SysSchedulerTask.Table()).Where(cols.Id, task.Id).Data(taskUpdate).Update(); err != nil {
			return errs.Wrap(ierrs.ErrSysSchedulerStatusUpdateFailed, err)
		}
		request = s.buildExecuteRequest(&task, logID, consts.SchedulerTriggerAuto, task.NextFireAt, task.CurrentRetry)
		return nil
	})
	if err != nil {
		return err
	}
	if claimedTask == nil || request == nil {
		return nil
	}
	return s.dispatch(ctx, claimedTask, request)
}
func (s *Scheduler) nextAfterClaim(task *entity.SysSchedulerTask) (*gtime.Time, error) {
	if task.ScheduleType == consts.ScheduleTypeOnce {
		return nil, nil
	}
	base := gtime.Now().Time
	if task.NextFireAt != nil {
		base = task.NextFireAt.Time
	}
	return NextFireForTask(task, base)
}

func (s *Scheduler) isMisfire(task *entity.SysSchedulerTask, now *gtime.Time) bool {
	if task == nil || task.NextFireAt == nil {
		return false
	}
	return now.Sub(task.NextFireAt) > time.Duration(s.config.MisfireThreshold)*time.Second
}

func (s *Scheduler) writeSkipLogTx(ctx context.Context, tx gdb.TX, task *entity.SysSchedulerTask, now *gtime.Time, message string) error {
	cols := dao.SysSchedulerTask.Columns()
	logCols := dao.SysSchedulerLog.Columns()
	logData := g.Map{
		logCols.Id:           guid.S(),
		logCols.TaskId:       task.Id,
		logCols.TaskKey:      task.TaskKey,
		logCols.TaskName:     task.Name,
		logCols.FireAt:       task.NextFireAt,
		logCols.StartAt:      now,
		logCols.EndAt:        now,
		logCols.DurationMs:   0,
		logCols.Status:       consts.SchedulerLogStatusSkipped,
		logCols.TriggerType:  consts.SchedulerTriggerAuto,
		logCols.Params:       task.Params,
		logCols.ErrorMsg:     message,
		logCols.RetryAttempt: task.CurrentRetry,
	}
	if _, err := tx.Model(dao.SysSchedulerLog.Table()).Data(logData).Insert(); err != nil {
		return errs.Wrap(ierrs.ErrSysSchedulerTriggerFailed, err)
	}
	update := g.Map{cols.CurrentRetry: 0}
	if task.ScheduleType == consts.ScheduleTypeOnce {
		update[cols.Status] = consts.SchedulerTaskDisabled
		update[cols.NextFireAt] = nil
	} else {
		nextFireAt, err := NextFireForTask(task, now.Time)
		if err != nil {
			return err
		}
		update[cols.NextFireAt] = nextFireAt
	}
	if _, err := tx.Model(dao.SysSchedulerTask.Table()).Where(cols.Id, task.Id).Data(update).Update(); err != nil {
		return errs.Wrap(ierrs.ErrSysSchedulerStatusUpdateFailed, err)
	}
	return nil
}

func (s *Scheduler) buildExecuteRequest(task *entity.SysSchedulerTask, logID string, triggerType string, fireAt *gtime.Time, retryAttempt int) *ExecuteRequest {
	timeout := time.Duration(task.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 300 * time.Second
	}
	return &ExecuteRequest{
		TaskID:       task.Id,
		TaskKey:      task.TaskKey,
		TaskName:     task.Name,
		Params:       task.Params,
		Timeout:      timeout,
		TriggerType:  triggerType,
		FireAt:       fireAt,
		LogID:        logID,
		RetryAttempt: retryAttempt,
	}
}

func (s *Scheduler) dispatch(ctx context.Context, task *entity.SysSchedulerTask, request *ExecuteRequest) error {
	if request == nil {
		return nil
	}
	s.wg.Add(1)
	err := s.pool.Add(s.ctx, func(poolCtx context.Context) {
		defer s.wg.Done()
		s.execute(poolCtx, task, request)
	})
	if err != nil {
		s.wg.Done()
		s.markDispatchFailure(ctx, task, request, err)
		return errs.Wrap(ierrs.ErrSysSchedulerTriggerFailed, err)
	}
	return nil
}

func (s *Scheduler) markDispatchFailure(ctx context.Context, task *entity.SysSchedulerTask, request *ExecuteRequest, dispatchErr error) {
	logCols := dao.SysSchedulerLog.Columns()
	_, _ = dao.SysSchedulerLog.Ctx(ctx).Where(logCols.Id, request.LogID).Data(g.Map{
		logCols.Status:     consts.SchedulerLogStatusFailed,
		logCols.EndAt:      gtime.Now(),
		logCols.ErrorMsg:   dispatchErr.Error(),
		logCols.DurationMs: 0,
	}).Update()
	_, _ = dao.SysSchedulerTask.Ctx(ctx).Where(dao.SysSchedulerTask.Columns().Id, task.Id).Data(g.Map{
		dao.SysSchedulerTask.Columns().Running:      consts.SchedulerRunningNo,
		dao.SysSchedulerTask.Columns().CurrentRetry: 0,
	}).Update()
}

func (s *Scheduler) execute(ctx context.Context, task *entity.SysSchedulerTask, request *ExecuteRequest) {
	start := time.Now()
	handler, ok := s.registry.Get(request.TaskKey)
	if !ok {
		s.finishTask(ctx, task, request, consts.SchedulerLogStatusFailed, nil, errs.New(gcode.WithCode(ierrs.ErrSysSchedulerHandlerNotFound, request.TaskKey)), start)
		return
	}

	params := g.Map{}
	if request.Params != "" {
		_ = json.Unmarshal([]byte(request.Params), &params)
	}
	taskCtx := &TaskContext{
		TaskID:      request.TaskID,
		TaskKey:     request.TaskKey,
		Params:      params,
		FireAt:      request.FireAt,
		TriggerType: request.TriggerType,
		LogID:       request.LogID,
	}
	taskCtx.setProgressFn(func(progressCtx context.Context, percent int, message string) {
		s.updateProgress(progressCtx, request.LogID, percent, message)
	})

	execCtx, cancel := context.WithTimeout(ctx, request.Timeout)
	defer cancel()

	var execErr error
	func() {
		defer func() {
			if recoverErr := recover(); recoverErr != nil {
				execErr = gerror.Newf("scheduler panic: %v", recoverErr)
			}
		}()
		execErr = handler(execCtx, taskCtx)
	}()

	status := consts.SchedulerLogStatusSuccess
	if execErr != nil {
		status = consts.SchedulerLogStatusFailed
	}
	if errors.Is(execCtx.Err(), context.DeadlineExceeded) {
		status = consts.SchedulerLogStatusTimeout
		if execErr == nil {
			execErr = execCtx.Err()
		}
	}
	s.finishTask(ctx, task, request, status, taskCtx.Result(), execErr, start)
}

func (s *Scheduler) finishTask(ctx context.Context, task *entity.SysSchedulerTask, request *ExecuteRequest, status int, result any, execErr error, start time.Time) {
	logCols := dao.SysSchedulerLog.Columns()
	resultText := ""
	if result != nil {
		bytes, _ := json.Marshal(result)
		resultText = string(bytes)
	}
	errorText := ""
	if execErr != nil {
		errorText = execErr.Error()
	}
	now := gtime.Now()
	durationMs := time.Since(start).Milliseconds()
	_, updateErr := dao.SysSchedulerLog.Ctx(ctx).Where(logCols.Id, request.LogID).Data(g.Map{
		logCols.Status:     status,
		logCols.EndAt:      now,
		logCols.DurationMs: durationMs,
		logCols.Result:     resultText,
		logCols.ErrorMsg:   errorText,
	}).Update()
	if updateErr != nil {
		g.Log("cron").Errorf(ctx, "scheduler update log failed, logId=%s, err=%+v", request.LogID, updateErr)
	}
	if err := s.afterExecute(ctx, task, request, status); err != nil {
		g.Log("cron").Errorf(ctx, "scheduler update task after execute failed, taskId=%s, err=%+v", task.Id, err)
	}
}

func (s *Scheduler) afterExecute(ctx context.Context, task *entity.SysSchedulerTask, request *ExecuteRequest, status int) error {
	cols := dao.SysSchedulerTask.Columns()
	update := g.Map{}

	if request.TriggerType == consts.SchedulerTriggerManual {
		if task.ScheduleType == consts.ScheduleTypeOnce {
			update[cols.CurrentRetry] = 0
			update[cols.Status] = consts.SchedulerTaskDisabled
			update[cols.NextFireAt] = nil
			if _, err := dao.SysSchedulerTask.Ctx(ctx).Where(cols.Id, task.Id).Data(update).Update(); err != nil {
				return errs.Wrap(ierrs.ErrSysSchedulerStatusUpdateFailed, err)
			}
		}
		return s.refreshRunning(ctx, task.Id)
	}

	if status == consts.SchedulerLogStatusSuccess {
		update[cols.CurrentRetry] = 0
		if task.ScheduleType == consts.ScheduleTypeOnce {
			update[cols.Status] = consts.SchedulerTaskDisabled
			update[cols.NextFireAt] = nil
		}
	} else {
		shouldRetry := request.TriggerType == consts.SchedulerTriggerAuto && request.RetryAttempt < task.RetryCount
		if shouldRetry {
			update[cols.CurrentRetry] = request.RetryAttempt + 1
			update[cols.NextFireAt] = gtime.Now().Add(time.Duration(task.RetryInterval) * time.Second)
		} else {
			update[cols.CurrentRetry] = 0
			if task.ScheduleType == consts.ScheduleTypeOnce {
				update[cols.Status] = consts.SchedulerTaskDisabled
				update[cols.NextFireAt] = nil
			}
		}
	}
	if len(update) > 0 {
		if _, err := dao.SysSchedulerTask.Ctx(ctx).Where(cols.Id, task.Id).Data(update).Update(); err != nil {
			return errs.Wrap(ierrs.ErrSysSchedulerStatusUpdateFailed, err)
		}
	}
	if err := s.refreshRunning(ctx, task.Id); err != nil {
		return err
	}
	// 任务成功后异步触发下游依赖任务
	if status == consts.SchedulerLogStatusSuccess {
		go s.triggerDependents(ctx, task.TaskKey)
	}
	return nil
}

func (s *Scheduler) refreshRunning(ctx context.Context, taskID string) error {
	logCols := dao.SysSchedulerLog.Columns()
	count, err := dao.SysSchedulerLog.Ctx(ctx).
		Where(logCols.TaskId, taskID).
		Where(logCols.Status, consts.SchedulerLogStatusRunning).
		Count()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysSchedulerLogListQueryFailed, err)
	}
	running := consts.SchedulerRunningNo
	if count > 0 {
		running = consts.SchedulerRunningYes
	}
	_, err = dao.SysSchedulerTask.Ctx(ctx).Where(dao.SysSchedulerTask.Columns().Id, taskID).Data(g.Map{
		dao.SysSchedulerTask.Columns().Running: running,
	}).Update()
	return errs.Wrap(ierrs.ErrSysSchedulerStatusUpdateFailed, err)
}

// updateProgress 将 handler 上报的进度写入执行日志。
func (s *Scheduler) updateProgress(ctx context.Context, logID string, percent int, message string) {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	logCols := dao.SysSchedulerLog.Columns()
	_, err := dao.SysSchedulerLog.Ctx(ctx).Where(logCols.Id, logID).Data(g.Map{
		logCols.Progress:        percent,
		logCols.ProgressMessage: message,
	}).Update()
	if err != nil {
		g.Log("cron").Warningf(ctx, "scheduler update progress failed, logId=%s, err=%+v", logID, err)
	}
}

// triggerDependents 任务成功后，查找以该 task_key 为前置依赖的下游任务，
// 检查其所有依赖是否都在最近一轮中成功，如果是则触发执行。
func (s *Scheduler) triggerDependents(ctx context.Context, taskKey string) {
	if s == nil || s.ctx.Err() != nil {
		return
	}
	taskCols := dao.SysSchedulerTask.Columns()
	var candidates []*entity.SysSchedulerTask
	err := dao.SysSchedulerTask.Ctx(ctx).
		Where(taskCols.Status, consts.SchedulerTaskEnabled).
		WhereLike(taskCols.DependsOn, "%"+taskKey+"%").
		Scan(&candidates)
	if err != nil {
		g.Log("cron").Warningf(ctx, "scheduler query dependents of %s failed: %+v", taskKey, err)
		return
	}
	for _, candidate := range candidates {
		deps := parseDependsOn(candidate.DependsOn)
		if len(deps) == 0 {
			continue
		}
		if !s.allDepsSucceeded(ctx, deps) {
			continue
		}
		if _, err := s.Trigger(ctx, candidate); err != nil {
			g.Log("cron").Warningf(ctx, "scheduler trigger dependent %s failed: %+v", candidate.TaskKey, err)
		}
	}
}

// allDepsSucceeded 检查所有依赖 task_key 的最近一次执行日志是否为成功状态。
func (s *Scheduler) allDepsSucceeded(ctx context.Context, deps []string) bool {
	logCols := dao.SysSchedulerLog.Columns()
	for _, depKey := range deps {
		var lastLog *entity.SysSchedulerLog
		err := dao.SysSchedulerLog.Ctx(ctx).
			Where(logCols.TaskKey, depKey).
			OrderDesc(logCols.CreatedAt).
			Limit(1).
			Scan(&lastLog)
		if err != nil || lastLog == nil || lastLog.Status != consts.SchedulerLogStatusSuccess {
			return false
		}
	}
	return true
}

// parseDependsOn 解析逗号分隔的依赖 task_key 列表。
func parseDependsOn(raw string) []string {
	if raw == "" {
		return nil
	}
	var deps []string
	for _, s := range strings.Split(raw, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			deps = append(deps, s)
		}
	}
	return deps
}

func (s *Scheduler) recoverStaleState(ctx context.Context) {
	if s == nil {
		return
	}
	now := gtime.Now()
	logCols := dao.SysSchedulerLog.Columns()
	taskCols := dao.SysSchedulerTask.Columns()
	_, _ = dao.SysSchedulerLog.Ctx(ctx).Where(logCols.Status, consts.SchedulerLogStatusRunning).Data(g.Map{
		logCols.Status:     consts.SchedulerLogStatusFailed,
		logCols.EndAt:      now,
		logCols.ErrorMsg:   "scheduler restarted before completion",
		logCols.DurationMs: 0,
	}).Update()

	var onceTasks []*entity.SysSchedulerTask
	_ = dao.SysSchedulerTask.Ctx(ctx).
		Where(taskCols.Running, consts.SchedulerRunningYes).
		Where(taskCols.ScheduleType, consts.ScheduleTypeOnce).
		WhereNull(taskCols.NextFireAt).
		Scan(&onceTasks)
	for _, task := range onceTasks {
		_, _ = dao.SysSchedulerTask.Ctx(ctx).Where(taskCols.Id, task.Id).Data(g.Map{taskCols.NextFireAt: now}).Update()
	}
	_, _ = dao.SysSchedulerTask.Ctx(ctx).Where(taskCols.Running, consts.SchedulerRunningYes).Data(g.Map{taskCols.Running: consts.SchedulerRunningNo}).Update()
}

// syncBuiltinTasks 遍历 registry 中所有带 DefaultSchedule 的 handler，
// 如果 DB 中不存在对应 task_key 的记录，则自动创建一条内置任务（is_builtin=1）。
// 已存在的记录不会被覆盖，保留管理员通过 API 做的修改。
func (s *Scheduler) syncBuiltinTasks(ctx context.Context) {
	if s == nil || s.registry == nil {
		return
	}
	defaults := s.registry.DefaultSchedules()
	if len(defaults) == 0 {
		return
	}
	taskCols := dao.SysSchedulerTask.Columns()
	for key, ds := range defaults {
		meta, _ := s.registry.GetMeta(key)
		count, err := dao.SysSchedulerTask.Ctx(ctx).Where(taskCols.TaskKey, key).Count()
		if err != nil {
			g.Log("cron").Warningf(ctx, "syncBuiltinTasks: query task_key=%s failed: %+v", key, err)
			continue
		}
		if count > 0 {
			continue
		}
		task := s.buildBuiltinTask(key, ds, meta)
		if err = ValidateTask(task); err != nil {
			g.Log("cron").Warningf(ctx, "syncBuiltinTasks: validate task_key=%s failed: %+v", key, err)
			continue
		}
		if task.ScheduleType != consts.ScheduleTypeOnce && task.Status == consts.SchedulerTaskEnabled {
			nextFire, nfErr := NextFireForTask(task, gtime.Now().Time)
			if nfErr != nil {
				g.Log("cron").Warningf(ctx, "syncBuiltinTasks: calc next_fire_at for task_key=%s failed: %+v", key, nfErr)
				continue
			}
			task.NextFireAt = nextFire
		}
		if _, err = dao.SysSchedulerTask.Ctx(ctx).Data(task).Insert(); err != nil {
			g.Log("cron").Warningf(ctx, "syncBuiltinTasks: insert task_key=%s failed: %+v", key, err)
			continue
		}
		g.Log("cron").Infof(ctx, "syncBuiltinTasks: auto-created builtin task [%s] %s", key, task.Name)
	}
}

func (s *Scheduler) buildBuiltinTask(key string, ds *DefaultSchedule, meta *HandlerMeta) *entity.SysSchedulerTask {
	name := key
	desc := ""
	if meta != nil {
		if meta.Name != "" {
			name = meta.Name
		}
		desc = meta.Description
	}
	groupName := ds.GroupName
	if groupName == "" {
		groupName = "system"
	}
	tz := ds.Timezone
	if tz == "" {
		tz = "Asia/Shanghai"
	}
	timeout := ds.TimeoutSeconds
	if timeout <= 0 {
		timeout = 300
	}
	retryInterval := ds.RetryInterval
	if retryInterval <= 0 {
		retryInterval = 10
	}
	concurrency := ds.ConcurrencyPolicy
	if concurrency == "" {
		concurrency = consts.ConcurrencyPolicyForbid
	}
	status := ds.Status
	if status == 0 {
		status = consts.SchedulerTaskEnabled
	}
	return &entity.SysSchedulerTask{
		Id:                guid.S(),
		Name:              name,
		TaskKey:           key,
		TaskCode:          key,
		GroupName:         groupName,
		ScheduleType:      ds.ScheduleType,
		CronExpr:          ds.CronExpr,
		IntervalSeconds:   ds.IntervalSeconds,
		Timezone:          tz,
		Params:            ds.Params,
		TimeoutSeconds:    timeout,
		RetryCount:        ds.RetryCount,
		RetryInterval:     retryInterval,
		ConcurrencyPolicy: concurrency,
		Status:            status,
		Running:           consts.SchedulerRunningNo,
		Description:       desc,
		DependsOn:         strings.Join(ds.DependsOn, ","),
		IsBuiltin:         1,
		CreatedBy:         "system",
		UpdatedBy:         "system",
	}
}

func DescribeError(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprintf("%+v", err)
}

func DecodeParams(params string) g.Map {
	result := g.Map{}
	if params == "" {
		return result
	}
	_ = json.Unmarshal([]byte(params), &result)
	return result
}

func EncodeResult(result any) string {
	if result == nil {
		return ""
	}
	bytes, err := json.Marshal(result)
	if err != nil {
		return gconv.String(result)
	}
	return string(bytes)
}
