package event

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"
	"sync"
	"time"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

// EventLogWriter 事件日志写入器（由 service 层实现并注册）
type EventLogWriter interface {
	WriteEventLog(ctx context.Context, log *entity.SysEventLog) error
	BatchWriteEventHandleLogs(ctx context.Context, logs []*entity.SysEventHandleLog) error
}

var (
	logWriter   EventLogWriter
	logWriterMu sync.RWMutex
)

// RegisterLogWriter 注册事件日志写入器
func RegisterLogWriter(writer EventLogWriter) {
	logWriterMu.Lock()
	defer logWriterMu.Unlock()
	logWriter = writer
}

func getLogWriter() EventLogWriter {
	logWriterMu.RLock()
	defer logWriterMu.RUnlock()
	return logWriter
}

// EventLogger 事件日志记录器
type EventLogger struct {
	config       *model.EventBusConfig
	logBuffer    []*entity.SysEventLog
	handleBuffer []*entity.SysEventHandleLog
	mu           sync.Mutex
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
}

// NewEventLogger 创建事件日志记录器
func NewEventLogger(config *model.EventBusConfig) *EventLogger {
	if config == nil {
		config = GetConfig()
	}

	ctx, cancel := context.WithCancel(context.Background())

	logger := &EventLogger{
		config:       config,
		logBuffer:    make([]*entity.SysEventLog, 0, 100),
		handleBuffer: make([]*entity.SysEventHandleLog, 0, 100),
		ctx:          ctx,
		cancel:       cancel,
	}

	// 启动批量写入协程
	if config.EnableLog {
		logger.startBatchWriter()
	}

	return logger
}

// LogEvent 记录事件日志
func (l *EventLogger) LogEvent(event *Event, result *EventResult) {
	if !l.config.EnableLog {
		return
	}

	// 计算事件状态
	status := consts.EventLogStatusSuccess
	if result != nil {
		if !result.Success {
			status = consts.EventLogStatusAllFail
		} else {
			// 检查是否有失败的处理器
			for _, hr := range result.HandlerResults {
				if !hr.Success {
					status = consts.EventLogStatusPartialFail
					break
				}
			}
		}
	}

	// 构建事件日志
	eventLog := &entity.SysEventLog{
		Id:        guid.S(),
		EventName: event.Name,
		EventData: gjson.New(event.Data),
		Source:    event.Source,
		Tags:      joinTags(event.Tags),
		Metadata:  gjson.New(event.Metadata),
		TraceId:   event.TraceID,
		Status:    status,
		CreatedAt: gtime.Now(),
		UpdatedAt: gtime.Now(),
	}

	// 添加到缓冲区
	l.mu.Lock()
	l.logBuffer = append(l.logBuffer, eventLog)
	l.mu.Unlock()

	// 记录处理日志
	if result != nil {
		for _, hr := range result.HandlerResults {
			l.LogHandleResult(eventLog.Id, hr)
		}
	}
}

// LogHandleResult 记录处理器执行结果
func (l *EventLogger) LogHandleResult(eventLogId string, result *HandlerResult) {
	if !l.config.EnableLog {
		return
	}

	errorMsg := ""
	if result.Error != nil {
		errorMsg = result.Error.Error()
	}

	handleLog := &entity.SysEventHandleLog{
		Id:            guid.S(),
		EventLogId:    eventLogId,
		HandlerName:   result.HandlerName,
		Status:        result.Status,
		RetryTimes:    result.RetryTimes,
		ExecutionTime: result.ExecutionTime.Milliseconds(),
		ErrorMsg:      errorMsg,
		CreatedAt:     gtime.Now(),
		UpdatedAt:     gtime.Now(),
	}

	// 添加到缓冲区
	l.mu.Lock()
	l.handleBuffer = append(l.handleBuffer, handleLog)
	l.mu.Unlock()
}

// startBatchWriter 启动批量写入协程
func (l *EventLogger) startBatchWriter() {
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()

		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				l.flush()
			case <-l.ctx.Done():
				// 最后一次刷新
				l.flush()
				return
			}
		}
	}()
}

// flush 刷新缓冲区到数据库
func (l *EventLogger) flush() {
	l.mu.Lock()
	eventLogs := l.logBuffer
	handleLogs := l.handleBuffer
	l.logBuffer = make([]*entity.SysEventLog, 0, 100)
	l.handleBuffer = make([]*entity.SysEventHandleLog, 0, 100)
	l.mu.Unlock()

	if len(eventLogs) == 0 && len(handleLogs) == 0 {
		return
	}

	ctx := context.Background()
	writer := getLogWriter()
	if writer == nil {
		return
	}

	// 批量写入事件日志
	if len(eventLogs) > 0 {
		for _, log := range eventLogs {
			if err := writer.WriteEventLog(ctx, log); err != nil {
				g.Log().Errorf(ctx, "写入事件日志失败: %v", err)
			}
		}
	}

	// 批量写入处理日志
	if len(handleLogs) > 0 {
		if err := writer.BatchWriteEventHandleLogs(ctx, handleLogs); err != nil {
			g.Log().Errorf(ctx, "批量写入事件处理日志失败: %v", err)
		}
	}

	g.Log().Debugf(ctx, "事件日志批量写入完成: eventLogs=%d, handleLogs=%d", len(eventLogs), len(handleLogs))
}

// Close 关闭日志记录器
func (l *EventLogger) Close() error {
	l.cancel()
	l.wg.Wait()
	return nil
}

// joinTags 连接标签
func joinTags(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	result := ""
	for i, tag := range tags {
		if i > 0 {
			result += ","
		}
		result += tag
	}
	return result
}

// --- 全局事件日志记录器 ---

var (
	defaultLogger *EventLogger
	loggerOnce    sync.Once
)

// GetDefaultLogger 获取默认事件日志记录器
func GetDefaultLogger() *EventLogger {
	if defaultLogger == nil {
		loggerOnce.Do(func() {
			defaultLogger = NewEventLogger(nil)
		})
	}
	return defaultLogger
}

// InitEventLogger 初始化事件日志记录器
func InitEventLogger(ctx context.Context) {
	cfg := GetConfig()
	defaultLogger = NewEventLogger(cfg)
	g.Log().Infof(ctx, "事件日志记录器初始化完成: enableLog=%v", cfg.EnableLog)
}

