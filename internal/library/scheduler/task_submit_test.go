package scheduler

import (
	"context"
	"strings"
	"testing"
	"time"

	"iTi-FrameGo/internal/consts"
	ierrs "iTi-FrameGo/internal/errors"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

func TestBuildCreateTaskEntityAppliesDefaults(t *testing.T) {
	r := NewRegistry()
	r.MustRegister("demo.task", func(ctx context.Context, tc *TaskContext) error { return nil }, &HandlerMeta{Name: "Demo", Description: "Demo Desc"})
	now := gtime.New(time.Date(2026, 3, 15, 10, 0, 0, 0, time.Local))

	task, err := buildCreateTaskEntity(&CreateTaskInput{
		TaskKey:      "demo.task",
		ScheduleType: consts.ScheduleTypeOnce,
		NextFireAt:   now,
		Params:       g.Map{"migrationTaskId": "task-1"},
		DependsOn:    []string{" upstream.one ", "", "upstream.two"},
	}, now, r)
	if err != nil {
		t.Fatal(err)
	}
	if task.Name != "Demo" {
		t.Fatalf("unexpected name: %s", task.Name)
	}
	if task.Description != "Demo Desc" {
		t.Fatalf("unexpected description: %s", task.Description)
	}
	if task.GroupName != "default" {
		t.Fatalf("unexpected group: %s", task.GroupName)
	}
	if task.TimeoutSeconds != 300 {
		t.Fatalf("unexpected timeout: %d", task.TimeoutSeconds)
	}
	if task.RetryInterval != 10 {
		t.Fatalf("unexpected retry interval: %d", task.RetryInterval)
	}
	if task.ConcurrencyPolicy != consts.ConcurrencyPolicyForbid {
		t.Fatalf("unexpected concurrency: %s", task.ConcurrencyPolicy)
	}
	if task.Status != consts.SchedulerTaskEnabled {
		t.Fatalf("unexpected status: %d", task.Status)
	}
	if task.CreatedBy != "system" || task.UpdatedBy != "system" {
		t.Fatalf("unexpected audit fields: createdBy=%s updatedBy=%s", task.CreatedBy, task.UpdatedBy)
	}
	if !strings.HasPrefix(task.TaskCode, "demo.task:") {
		t.Fatalf("unexpected taskCode: %s", task.TaskCode)
	}
	if task.Params != `{"migrationTaskId":"task-1"}` {
		t.Fatalf("unexpected params: %s", task.Params)
	}
	if task.DependsOn != "upstream.one,upstream.two" {
		t.Fatalf("unexpected dependsOn: %s", task.DependsOn)
	}
}

func TestBuildCreateTaskEntityRequiresOnceFireAt(t *testing.T) {
	r := NewRegistry()
	r.MustRegister("demo.once", func(ctx context.Context, tc *TaskContext) error { return nil }, nil)

	_, err := buildCreateTaskEntity(&CreateTaskInput{
		TaskKey:      "demo.once",
		ScheduleType: consts.ScheduleTypeOnce,
	}, gtime.Now(), r)
	if gerror.Code(err).Code() != ierrs.ErrSysSchedulerOnceFireRequired.Code() {
		t.Fatalf("unexpected error code: %+v", gerror.Code(err))
	}
}

func TestBuildCreateTaskEntityRequiresKnownHandler(t *testing.T) {
	r := NewRegistry()

	_, err := buildCreateTaskEntity(&CreateTaskInput{
		TaskKey:      "missing.task",
		ScheduleType: consts.ScheduleTypeOnce,
		NextFireAt:   gtime.Now(),
	}, gtime.Now(), r)
	if gerror.Code(err).Code() != ierrs.ErrSysSchedulerHandlerNotFound.Code() {
		t.Fatalf("unexpected error code: %+v", gerror.Code(err))
	}
}

func TestBuildCreateTaskEntityCalculatesIntervalNextFire(t *testing.T) {
	r := NewRegistry()
	r.MustRegister("demo.interval", func(ctx context.Context, tc *TaskContext) error { return nil }, nil)
	now := gtime.New(time.Date(2026, 3, 15, 10, 0, 0, 0, time.Local))

	task, err := buildCreateTaskEntity(&CreateTaskInput{
		TaskKey:         "demo.interval",
		ScheduleType:    consts.ScheduleTypeInterval,
		IntervalSeconds: 30,
	}, now, r)
	if err != nil {
		t.Fatal(err)
	}
	if task.NextFireAt == nil {
		t.Fatal("expected next fire at")
	}
	if got := task.NextFireAt.Time.Sub(now.Time); got != 30*time.Second {
		t.Fatalf("unexpected next fire delta: %s", got)
	}
}

func TestBuildSubmitOnceCreateInputDefaultsToOnceNow(t *testing.T) {
	now := gtime.New(time.Date(2026, 3, 15, 10, 0, 0, 0, time.Local))
	input := buildSubmitOnceCreateInput(&SubmitOnceInput{TaskKey: "demo.task"}, now)

	if input.ScheduleType != consts.ScheduleTypeOnce {
		t.Fatalf("unexpected schedule type: %s", input.ScheduleType)
	}
	if input.NextFireAt == nil || !input.NextFireAt.Equal(now) {
		t.Fatal("expected next fire at to use provided now")
	}
	if input.TaskKey != "demo.task" {
		t.Fatalf("unexpected task key: %s", input.TaskKey)
	}
}
