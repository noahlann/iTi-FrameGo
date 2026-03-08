package event

import (
	"context"
	"time"
)

// Event 事件定义
type Event struct {
	Name      string          // 事件名称
	Data      any             // 事件数据
	Context   context.Context // 上下文
	Source    string          // 事件来源
	Tags      []string        // 事件标签
	Metadata  map[string]any  // 元数据
	Timestamp time.Time       // 发布时间
	TraceID   string          // 追踪ID
}

// Handler 事件处理器函数
type Handler func(ctx context.Context, event *Event) error

// HandlerConfig 处理器配置
type HandlerConfig struct {
	Name       string        // 处理器名称
	Handler    Handler       // 处理器函数
	Timeout    time.Duration // 超时时间（0表示不限制）
	RetryTimes int           // 重试次数（0表示不重试）
	Order      int           // 执行顺序（数值越小优先级越高）
}

// EventOption 事件选项
type EventOption func(*Event)

// WithContext 设置事件上下文
func WithContext(ctx context.Context) EventOption {
	return func(e *Event) {
		e.Context = ctx
	}
}

// WithSource 设置事件来源
func WithSource(source string) EventOption {
	return func(e *Event) {
		e.Source = source
	}
}

// WithTags 设置事件标签
func WithTags(tags ...string) EventOption {
	return func(e *Event) {
		e.Tags = tags
	}
}

// WithMetadata 设置元数据
func WithMetadata(metadata map[string]any) EventOption {
	return func(e *Event) {
		e.Metadata = metadata
	}
}

// WithTraceID 设置追踪ID
func WithTraceID(traceID string) EventOption {
	return func(e *Event) {
		e.TraceID = traceID
	}
}

// HandlerResult 处理器执行结果
type HandlerResult struct {
	HandlerName   string
	Success       bool
	Error         error
	RetryTimes    int
	ExecutionTime time.Duration
	Status        int // 0:成功 1:失败 2:超时
}

// EventResult 事件执行结果
type EventResult struct {
	EventName      string
	Success        bool
	HandlerResults []*HandlerResult
	TotalTime      time.Duration
}
