package scheduler

import (
	"context"
	"sync"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type HandlerFunc func(ctx context.Context, tc *TaskContext) error

// ProgressFunc 进度上报回调，由 scheduler 内部注入。
// percent: 0~100，message: 可选的进度描述。
type ProgressFunc func(ctx context.Context, percent int, message string)

type TaskContext struct {
	TaskID      string      `json:"taskId"`
	TaskKey     string      `json:"taskKey"`
	Params      g.Map       `json:"params"`
	FireAt      *gtime.Time `json:"fireAt"`
	TriggerType string      `json:"triggerType"`
	LogID       string      `json:"logId"`

	mu         sync.RWMutex
	result     any
	progressFn ProgressFunc
}

func (c *TaskContext) SetResult(result any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.result = result
}

func (c *TaskContext) Result() any {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.result
}

// ReportProgress 上报执行进度。percent 取值 0~100，message 为可选描述。
// 如果 scheduler 未注入回调则静默忽略。
func (c *TaskContext) ReportProgress(ctx context.Context, percent int, message string) {
	c.mu.RLock()
	fn := c.progressFn
	c.mu.RUnlock()
	if fn != nil {
		fn(ctx, percent, message)
	}
}

// setProgressFn 由 scheduler 内部调用，注入进度回调。
func (c *TaskContext) setProgressFn(fn ProgressFunc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.progressFn = fn
}

type HandlerMeta struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ExecuteRequest struct {
	TaskID       string
	TaskKey      string
	TaskName     string
	Params       string
	Timeout      time.Duration
	TriggerType  string
	FireAt       *gtime.Time
	LogID        string
	RetryAttempt int
}

// DefaultSchedule 定义 handler 注册时的默认调度配置。
// 当 scheduler 启动时，如果 DB 中不存在对应 task_key 的记录，
// 则会自动创建一条内置任务记录（is_builtin=1）。
type DefaultSchedule struct {
	ScheduleType      string   // "cron" / "interval" / "once"
	CronExpr          string   // cron 表达式（ScheduleType=cron 时必填）
	IntervalSeconds   int      // 间隔秒数（ScheduleType=interval 时必填）
	Timezone          string   // 时区，默认 "Asia/Shanghai"
	GroupName         string   // 分组名，默认 "system"
	Params            string   // 默认参数 JSON
	TimeoutSeconds    int      // 超时秒数，默认 300
	RetryCount        int      // 重试次数，默认 0
	RetryInterval     int      // 重试间隔秒数，默认 10
	ConcurrencyPolicy string   // "forbid" / "allow"，默认 "forbid"
	Status            int      // 0=禁用 1=启用，默认 1
	DependsOn         []string // 前置依赖的 task_key 列表，全部成功后才触发本任务
}

type CreateTaskInput struct {
	TX                gdb.TX      `json:"-"`
	Name              string      `json:"name"`
	TaskKey           string      `json:"taskKey"`
	TaskCode          string      `json:"taskCode"`
	GroupName         string      `json:"groupName"`
	ScheduleType      string      `json:"scheduleType"`
	CronExpr          string      `json:"cronExpr"`
	IntervalSeconds   int         `json:"intervalSeconds"`
	Timezone          string      `json:"timezone"`
	Params            g.Map       `json:"params"`
	TimeoutSeconds    int         `json:"timeoutSeconds"`
	RetryCount        int         `json:"retryCount"`
	RetryInterval     int         `json:"retryInterval"`
	ConcurrencyPolicy string      `json:"concurrencyPolicy"`
	Status            int         `json:"status"`
	NextFireAt        *gtime.Time `json:"nextFireAt"`
	DependsOn         []string    `json:"dependsOn"`
	Description       string      `json:"description"`
	CreatedBy         string      `json:"createdBy"`
	UpdatedBy         string      `json:"updatedBy"`
}

type CreateTaskResult struct {
	TaskID   string `json:"taskId"`
	TaskCode string `json:"taskCode"`
	TaskKey  string `json:"taskKey"`
	Name     string `json:"name"`
}

type SubmitOnceInput struct {
	Name              string      `json:"name"`
	TaskKey           string      `json:"taskKey"`
	TaskCode          string      `json:"taskCode"`
	GroupName         string      `json:"groupName"`
	Params            g.Map       `json:"params"`
	TimeoutSeconds    int         `json:"timeoutSeconds"`
	RetryCount        int         `json:"retryCount"`
	RetryInterval     int         `json:"retryInterval"`
	ConcurrencyPolicy string      `json:"concurrencyPolicy"`
	Status            int         `json:"status"`
	NextFireAt        *gtime.Time `json:"nextFireAt"`
	DependsOn         []string    `json:"dependsOn"`
	Description       string      `json:"description"`
	CreatedBy         string      `json:"createdBy"`
	UpdatedBy         string      `json:"updatedBy"`
	TriggerNow        bool        `json:"triggerNow"`
}

type SubmitResult struct {
	TaskID   string `json:"taskId"`
	TaskCode string `json:"taskCode"`
	TaskKey  string `json:"taskKey"`
	Name     string `json:"name"`
	LogID    string `json:"logId"`
}

// RegisterOption 用于 Register 时传入可选配置
type RegisterOption func(entry *registryEntry)

type registryEntry struct {
	handler         HandlerFunc
	meta            *HandlerMeta
	defaultSchedule *DefaultSchedule
}

// WithDefaultSchedule 指定 handler 的默认调度配置，使其成为自注册内置任务。
func WithDefaultSchedule(ds *DefaultSchedule) RegisterOption {
	return func(entry *registryEntry) {
		entry.defaultSchedule = ds
	}
}
