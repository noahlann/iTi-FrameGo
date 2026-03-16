package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

func CreateTask(ctx context.Context, in *CreateTaskInput) (*CreateTaskResult, error) {
	task, err := buildCreateTaskEntity(in, gtime.Now(), DefaultRegistry())
	if err != nil {
		return nil, err
	}

	model := dao.SysSchedulerTask.Ctx(ctx)
	if in != nil && in.TX != nil {
		model = model.TX(in.TX)
	}
	if _, err = model.Data(task).Insert(); err != nil {
		return nil, errs.Wrap(ierrs.ErrSysSchedulerCreateFailed, err)
	}
	return buildCreateTaskResult(task), nil
}

func SubmitOnce(ctx context.Context, in *SubmitOnceInput) (*SubmitResult, error) {
	createResult, err := CreateTask(ctx, buildSubmitOnceCreateInput(in, gtime.Now()))
	if err != nil {
		return nil, err
	}
	result := buildSubmitResult(createResult)
	if in == nil || !in.TriggerNow {
		return result, nil
	}
	logID, triggerErr := triggerCreatedTask(ctx, result)
	if logID != "" {
		result.LogID = logID
	}
	if triggerErr != nil {
		return result, triggerErr
	}
	return result, nil
}

func SubmitOnceInTx(ctx context.Context, db gdb.DB, in *SubmitOnceInput, fn func(ctx context.Context, tx gdb.TX) error) (*SubmitResult, error) {
	if in == nil {
		return nil, gerror.New("scheduler submit once: nil input")
	}
	if db == nil {
		db = dao.SysSchedulerTask.DB()
	}
	if fn == nil {
		fn = func(ctx context.Context, tx gdb.TX) error {
			return nil
		}
	}

	var result *SubmitResult
	err := db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := fn(ctx, tx); err != nil {
			return err
		}
		createInput := buildSubmitOnceCreateInput(in, gtime.Now())
		createInput.TX = tx
		createResult, err := CreateTask(ctx, createInput)
		if err != nil {
			return err
		}
		result = buildSubmitResult(createResult)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if !in.TriggerNow {
		return result, nil
	}
	logID, triggerErr := triggerCreatedTask(ctx, result)
	if logID != "" {
		result.LogID = logID
	}
	if triggerErr != nil {
		return result, triggerErr
	}
	return result, nil
}

func buildCreateTaskEntity(in *CreateTaskInput, now *gtime.Time, registry *HandlerRegistry) (*entity.SysSchedulerTask, error) {
	if in == nil {
		return nil, gerror.New("scheduler create task: nil input")
	}
	if now == nil {
		now = gtime.Now()
	}
	if registry == nil {
		registry = DefaultRegistry()
	}
	if strings.TrimSpace(in.TaskKey) == "" {
		return nil, errs.New(ierrs.ErrSysSchedulerHandlerNotFound, "")
	}
	if !registry.Exists(in.TaskKey) {
		return nil, errs.New(gcode.WithCode(ierrs.ErrSysSchedulerHandlerNotFound, in.TaskKey))
	}

	meta, _ := registry.GetMeta(in.TaskKey)
	createdBy := strings.TrimSpace(in.CreatedBy)
	if createdBy == "" {
		createdBy = "system"
	}
	updatedBy := strings.TrimSpace(in.UpdatedBy)
	if updatedBy == "" {
		updatedBy = createdBy
	}
	name := strings.TrimSpace(in.Name)
	if name == "" && meta != nil && meta.Name != "" {
		name = meta.Name
	}
	if name == "" {
		name = in.TaskKey
	}
	description := strings.TrimSpace(in.Description)
	if description == "" && meta != nil {
		description = meta.Description
	}
	groupName := strings.TrimSpace(in.GroupName)
	if groupName == "" {
		groupName = "default"
	}
	timezone := normalizeTimezone(strings.TrimSpace(in.Timezone))
	timeoutSeconds := in.TimeoutSeconds
	if timeoutSeconds <= 0 {
		timeoutSeconds = 300
	}
	retryInterval := in.RetryInterval
	if retryInterval <= 0 {
		retryInterval = 10
	}
	concurrency := strings.TrimSpace(in.ConcurrencyPolicy)
	if concurrency == "" {
		concurrency = consts.ConcurrencyPolicyForbid
	}
	status := in.Status
	if status == 0 {
		status = consts.SchedulerTaskEnabled
	}
	taskCode := strings.TrimSpace(in.TaskCode)
	if taskCode == "" {
		taskCode = fmt.Sprintf("%s:%s", in.TaskKey, guid.S())
	}

	task := &entity.SysSchedulerTask{
		Id:                guid.S(),
		Name:              name,
		TaskKey:           in.TaskKey,
		TaskCode:          taskCode,
		GroupName:         groupName,
		ScheduleType:      in.ScheduleType,
		CronExpr:          in.CronExpr,
		IntervalSeconds:   in.IntervalSeconds,
		Timezone:          timezone,
		Params:            EncodeParams(in.Params),
		TimeoutSeconds:    timeoutSeconds,
		RetryCount:        in.RetryCount,
		RetryInterval:     retryInterval,
		ConcurrencyPolicy: concurrency,
		Status:            status,
		Running:           consts.SchedulerRunningNo,
		NextFireAt:        in.NextFireAt,
		Description:       description,
		DependsOn:         encodeDependsOn(in.DependsOn),
		CreatedBy:         createdBy,
		UpdatedBy:         updatedBy,
	}
	if err := ValidateTask(task); err != nil {
		return nil, err
	}
	if task.ScheduleType != consts.ScheduleTypeOnce && task.Status == consts.SchedulerTaskEnabled {
		nextFireAt, err := NextFireForTask(task, now.Time)
		if err != nil {
			return nil, err
		}
		task.NextFireAt = nextFireAt
	}
	return task, nil
}

func buildSubmitOnceCreateInput(in *SubmitOnceInput, now *gtime.Time) *CreateTaskInput {
	if now == nil {
		now = gtime.Now()
	}
	if in == nil {
		return &CreateTaskInput{
			ScheduleType: consts.ScheduleTypeOnce,
			NextFireAt:   now,
		}
	}
	nextFireAt := in.NextFireAt
	if nextFireAt == nil {
		nextFireAt = now
	}
	return &CreateTaskInput{
		Name:              in.Name,
		TaskKey:           in.TaskKey,
		TaskCode:          in.TaskCode,
		GroupName:         in.GroupName,
		ScheduleType:      consts.ScheduleTypeOnce,
		Params:            in.Params,
		TimeoutSeconds:    in.TimeoutSeconds,
		RetryCount:        in.RetryCount,
		RetryInterval:     in.RetryInterval,
		ConcurrencyPolicy: in.ConcurrencyPolicy,
		Status:            in.Status,
		NextFireAt:        nextFireAt,
		DependsOn:         in.DependsOn,
		Description:       in.Description,
		CreatedBy:         in.CreatedBy,
		UpdatedBy:         in.UpdatedBy,
	}
}

func buildCreateTaskResult(task *entity.SysSchedulerTask) *CreateTaskResult {
	if task == nil {
		return nil
	}
	return &CreateTaskResult{
		TaskID:   task.Id,
		TaskCode: task.TaskCode,
		TaskKey:  task.TaskKey,
		Name:     task.Name,
	}
}

func buildSubmitResult(result *CreateTaskResult) *SubmitResult {
	if result == nil {
		return nil
	}
	return &SubmitResult{
		TaskID:   result.TaskID,
		TaskCode: result.TaskCode,
		TaskKey:  result.TaskKey,
		Name:     result.Name,
	}
}

func triggerCreatedTask(ctx context.Context, result *SubmitResult) (string, error) {
	if result == nil {
		return "", gerror.New("scheduler trigger task: nil result")
	}
	scheduler := GetDefault()
	if scheduler == nil {
		return "", errs.New(ierrs.ErrSysSchedulerConfigLoadFailed)
	}
	return scheduler.Trigger(ctx, &entity.SysSchedulerTask{Id: result.TaskID, TaskKey: result.TaskKey})
}

func EncodeParams(params g.Map) string {
	if len(params) == 0 {
		return ""
	}
	bytes, err := json.Marshal(params)
	if err != nil {
		return gconv.String(params)
	}
	return string(bytes)
}

func encodeDependsOn(dependsOn []string) string {
	if len(dependsOn) == 0 {
		return ""
	}
	filtered := make([]string, 0, len(dependsOn))
	for _, item := range dependsOn {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		filtered = append(filtered, item)
	}
	return strings.Join(filtered, ",")
}
