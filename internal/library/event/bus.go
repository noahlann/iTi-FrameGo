package event

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/model"
	"sort"
	"sync"
	"time"

	"github.com/gogf/gf/v2/container/gqueue"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/util/guid"
)

var (
	// defaultBus 默认事件总线实例
	defaultBus *EventBus
	once       sync.Once
)

// EventBus 事件总线
type EventBus struct {
	config   *model.EventBusConfig
	handlers map[string][]*HandlerConfig // 事件名称 -> 处理器列表
	queue    *gqueue.Queue               // 异步事件队列
	mu       sync.RWMutex                // 读写锁
	ctx      context.Context             // 上下文
	cancel   context.CancelFunc          // 取消函数
	wg       sync.WaitGroup              // 等待组
}

// NewEventBus 创建事件总线
func NewEventBus(config *model.EventBusConfig) *EventBus {
	if config == nil {
		// 使用配置管理器的默认配置
		config = GetConfig()
	}

	ctx, cancel := context.WithCancel(gctx.New())

	bus := &EventBus{
		config:   config,
		handlers: make(map[string][]*HandlerConfig),
		queue:    gqueue.New(config.QueueSize),
		ctx:      ctx,
		cancel:   cancel,
	}

	// 启动工作协程
	bus.startWorkers()

	return bus
}

// GetDefaultBus 获取默认事件总线实例（单例）
func GetDefaultBus() *EventBus {
	if defaultBus == nil {
		// 如果没有初始化，使用配置管理器创建
		once.Do(func() {
			defaultBus = NewEventBus(nil)
		})
	}
	return defaultBus
}

// Subscribe 订阅事件（注册处理器）
func (bus *EventBus) Subscribe(eventName string, config *HandlerConfig) error {
	if eventName == "" {
		return gerror.New("事件名称不能为空")
	}
	if config == nil || config.Handler == nil {
		return gerror.New("处理器配置不能为空")
	}

	// 设置默认值
	if config.Name == "" {
		config.Name = fmt.Sprintf("handler_%d", time.Now().UnixNano())
	}
	if config.Timeout == 0 {
		config.Timeout = time.Duration(bus.config.DefaultTimeout) * time.Second
	}

	bus.mu.Lock()
	defer bus.mu.Unlock()

	// 添加处理器
	bus.handlers[eventName] = append(bus.handlers[eventName], config)

	// 按 Order 排序（数值越小优先级越高）
	sort.Slice(bus.handlers[eventName], func(i, j int) bool {
		return bus.handlers[eventName][i].Order < bus.handlers[eventName][j].Order
	})

	g.Log().Infof(bus.ctx, "事件处理器已注册: event=%s, handler=%s, order=%d",
		eventName, config.Name, config.Order)

	return nil
}

// Unsubscribe 取消订阅
func (bus *EventBus) Unsubscribe(eventName string, handlerName string) error {
	bus.mu.Lock()
	defer bus.mu.Unlock()

	handlers, exists := bus.handlers[eventName]
	if !exists {
		return gerror.Newf("事件 %s 不存在", eventName)
	}

	// 查找并移除处理器
	for i, h := range handlers {
		if h.Name == handlerName {
			bus.handlers[eventName] = append(handlers[:i], handlers[i+1:]...)
			g.Log().Infof(bus.ctx, "事件处理器已取消: event=%s, handler=%s", eventName, handlerName)
			return nil
		}
	}

	return gerror.Newf("处理器 %s 不存在", handlerName)
}

// PublishSync 发布同步事件（阻塞等待所有处理器完成）
func (bus *EventBus) PublishSync(eventName string, data any, opts ...EventOption) (*EventResult, error) {
	event := bus.createEvent(eventName, data, opts...)

	g.Log().Debugf(event.Context, "发布同步事件: event=%s, traceId=%s", eventName, event.TraceID)

	// 获取处理器列表
	bus.mu.RLock()
	handlers := bus.handlers[eventName]
	bus.mu.RUnlock()

	if len(handlers) == 0 {
		g.Log().Warningf(event.Context, "事件 %s 没有注册处理器", eventName)
		return &EventResult{
			EventName: eventName,
			Success:   true,
		}, nil
	}

	// 执行处理器
	startTime := time.Now()
	result := &EventResult{
		EventName:      eventName,
		Success:        true,
		HandlerResults: make([]*HandlerResult, 0, len(handlers)),
	}

	for _, handlerConfig := range handlers {
		handlerResult := bus.executeHandler(event, handlerConfig)
		result.HandlerResults = append(result.HandlerResults, handlerResult)

		if !handlerResult.Success {
			result.Success = false
		}
	}

	result.TotalTime = time.Since(startTime)

	g.Log().Infof(event.Context, "同步事件执行完成: event=%s, success=%v, time=%v",
		eventName, result.Success, result.TotalTime)

	// 记录事件日志
	GetDefaultLogger().LogEvent(event, result)

	return result, nil
}

// PublishAsync 发布异步事件（立即返回，后台处理）
func (bus *EventBus) PublishAsync(eventName string, data any, opts ...EventOption) error {
	event := bus.createEvent(eventName, data, opts...)

	g.Log().Debugf(event.Context, "发布异步事件: event=%s, traceId=%s", eventName, event.TraceID)

	// 将事件放入队列
	bus.queue.Push(event)

	return nil
}

// Publish 发布事件（默认同步）
func (bus *EventBus) Publish(eventName string, data any, opts ...EventOption) (*EventResult, error) {
	return bus.PublishSync(eventName, data, opts...)
}

// createEvent 创建事件
func (bus *EventBus) createEvent(eventName string, data any, opts ...EventOption) *Event {
	event := &Event{
		Name:      eventName,
		Data:      data,
		Context:   bus.ctx,
		Timestamp: time.Now(),
		TraceID:   guid.S(),
		Metadata:  make(map[string]any),
	}

	// 应用选项
	for _, opt := range opts {
		opt(event)
	}

	return event
}

// executeHandler 执行处理器
func (bus *EventBus) executeHandler(event *Event, config *HandlerConfig) *HandlerResult {
	result := &HandlerResult{
		HandlerName: config.Name,
		Success:     false,
		RetryTimes:  0,
		Status:      1, // 默认失败
	}

	startTime := time.Now()
	defer func() {
		result.ExecutionTime = time.Since(startTime)
	}()

	// 执行处理器（带重试）
	maxRetries := config.RetryTimes + 1 // 第一次执行 + 重试次数
	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			result.RetryTimes++
			g.Log().Warningf(event.Context, "处理器重试: handler=%s, attempt=%d/%d",
				config.Name, attempt, config.RetryTimes)
		}

		// 创建带超时的上下文
		ctx := event.Context
		var cancel context.CancelFunc
		if config.Timeout > 0 {
			ctx, cancel = context.WithTimeout(event.Context, config.Timeout)
			defer cancel()
		}

		// 执行处理器
		err := bus.executeWithTimeout(ctx, config.Handler, event)

		if err == nil {
			result.Success = true
			result.Status = 0 // 成功
			result.Error = nil
			return result
		}

		// 检查是否超时
		if ctx.Err() == context.DeadlineExceeded {
			result.Status = 2 // 超时
			result.Error = gerror.Newf("处理器执行超时: timeout=%v", config.Timeout)
			g.Log().Errorf(event.Context, "处理器执行超时: handler=%s, timeout=%v",
				config.Name, config.Timeout)
			break // 超时不重试
		}

		result.Error = err
	}

	return result
}

// executeWithTimeout 带超时执行处理器
func (bus *EventBus) executeWithTimeout(ctx context.Context, handler Handler, event *Event) error {
	done := make(chan error, 1)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- gerror.Newf("处理器panic: %v", r)
			}
		}()
		done <- handler(ctx, event)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// startWorkers 启动工作协程
func (bus *EventBus) startWorkers() {
	for i := 0; i < bus.config.WorkerCount; i++ {
		bus.wg.Add(1)
		go bus.worker(i)
	}
}

// worker 工作协程
func (bus *EventBus) worker(id int) {
	defer bus.wg.Done()

	g.Log().Infof(bus.ctx, "事件总线工作协程启动: worker=%d", id)

	for {
		// 从队列获取事件（Close后会立即返回nil）
		item := bus.queue.Pop()
		if item == nil {
			// 队列已关闭
			g.Log().Infof(bus.ctx, "事件总线工作协程退出: worker=%d", id)
			return
		}

		event, ok := item.(*Event)
		if !ok {
			g.Log().Error(bus.ctx, "无效的事件类型")
			continue
		}

		// 处理异步事件
		bus.handleAsyncEvent(event)
	}
}

// handleAsyncEvent 处理异步事件
func (bus *EventBus) handleAsyncEvent(event *Event) {
	g.Log().Debugf(event.Context, "处理异步事件: event=%s, traceId=%s", event.Name, event.TraceID)

	// 获取处理器列表
	bus.mu.RLock()
	handlers := bus.handlers[event.Name]
	bus.mu.RUnlock()

	if len(handlers) == 0 {
		g.Log().Warningf(event.Context, "事件 %s 没有注册处理器", event.Name)
		return
	}

	startTime := time.Now()
	allSuccess := true
	handlerResults := make([]*HandlerResult, 0, len(handlers))

	for _, handlerConfig := range handlers {
		handlerResult := bus.executeHandler(event, handlerConfig)
		handlerResults = append(handlerResults, handlerResult)

		if !handlerResult.Success {
			allSuccess = false
		}
	}

	totalTime := time.Since(startTime)

	g.Log().Infof(event.Context, "异步事件处理完成: event=%s, success=%v, time=%v",
		event.Name, allSuccess, totalTime)

	// 记录事件日志
	result := &EventResult{
		EventName:      event.Name,
		Success:        allSuccess,
		HandlerResults: handlerResults,
		TotalTime:      totalTime,
	}
	GetDefaultLogger().LogEvent(event, result)
}

// Close 关闭事件总线
func (bus *EventBus) Close() error {
	g.Log().Info(bus.ctx, "关闭事件总线...")

	// 先关闭队列，让所有 Pop() 立即返回 nil
	bus.queue.Close()

	// 取消上下文
	bus.cancel()

	// 等待所有工作协程退出
	bus.wg.Wait()

	g.Log().Info(bus.ctx, "事件总线已关闭")
	return nil
}

// GetHandlers 获取事件的所有处理器
func (bus *EventBus) GetHandlers(eventName string) []*HandlerConfig {
	bus.mu.RLock()
	defer bus.mu.RUnlock()

	handlers := bus.handlers[eventName]
	result := make([]*HandlerConfig, len(handlers))
	copy(result, handlers)
	return result
}

// GetAllEvents 获取所有已注册的事件名称
func (bus *EventBus) GetAllEvents() []string {
	bus.mu.RLock()
	defer bus.mu.RUnlock()

	events := make([]string, 0, len(bus.handlers))
	for eventName := range bus.handlers {
		events = append(events, eventName)
	}
	return events
}

// --- 全局便捷函数 ---

// Subscribe 订阅事件（使用默认总线）
func Subscribe(eventName string, config *HandlerConfig) error {
	return GetDefaultBus().Subscribe(eventName, config)
}

// Unsubscribe 取消订阅（使用默认总线）
func Unsubscribe(eventName string, handlerName string) error {
	return GetDefaultBus().Unsubscribe(eventName, handlerName)
}

// PublishSync 发布同步事件（使用默认总线）
func PublishSync(eventName string, data any, opts ...EventOption) (*EventResult, error) {
	return GetDefaultBus().PublishSync(eventName, data, opts...)
}

// PublishAsync 发布异步事件（使用默认总线）
func PublishAsync(eventName string, data any, opts ...EventOption) error {
	return GetDefaultBus().PublishAsync(eventName, data, opts...)
}

// Publish 发布事件（使用默认总线，默认同步）
func Publish(eventName string, data any, opts ...EventOption) (*EventResult, error) {
	return GetDefaultBus().Publish(eventName, data, opts...)
}

// SimpleSubscribe 简化的订阅方法
func SimpleSubscribe(eventName string, handler Handler) error {
	return Subscribe(eventName, &HandlerConfig{
		Name:    fmt.Sprintf("handler_%s_%d", eventName, time.Now().UnixNano()),
		Handler: handler,
	})
}
