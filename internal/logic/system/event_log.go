package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/event"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sSysEventLog struct{}

func NewSysEventLog() *sSysEventLog {
	return &sSysEventLog{}
}

func init() {
	eventLogService := NewSysEventLog()
	service.RegisterSysEventLog(eventLogService)
	event.RegisterLogWriter(eventLogService)
}

// ListOrPage 查询事件日志列表
func (s *sSysEventLog) ListOrPage(ctx context.Context, in *systemdto.EventLogQueryInp) (list []*entity.SysEventLog, totalCount int, err error) {
	cols := dao.SysEventLog.Columns()
	mod := dao.SysEventLog.Ctx(ctx)

	// 事件名称
	if in.EventName != "" {
		mod = mod.Where(cols.EventName, in.EventName)
	}

	// 事件来源
	if in.Source != "" {
		mod = mod.Where(cols.Source, in.Source)
	}

	// 状态
	if in.Status >= 0 {
		mod = mod.Where(cols.Status, in.Status)
	}

	// 追踪ID
	if in.TraceId != "" {
		mod = mod.Where(cols.TraceId, in.TraceId)
	}

	// 标签
	if in.Tags != "" {
		mod = mod.WhereLike(cols.Tags, "%"+in.Tags+"%")
	}

	// 关键字（搜索事件名称）
	if in.Keyword != "" {
		mod = mod.WhereLike(cols.EventName, "%"+in.Keyword+"%")
	}

	// 时间范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	mod = mod.OrderDesc(cols.CreatedAt)

	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}
	if err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("事件日志"), err)
	}

	return
}

// Detail 查询事件日志详情
func (s *sSysEventLog) Detail(ctx context.Context, id string) (*systemdto.EventLogDetailModel, error) {
	var eventLog *entity.SysEventLog
	err := dao.SysEventLog.Ctx(ctx).WherePri(id).Scan(&eventLog)
	if err != nil {
		return nil, errs.Wrap(ierrs.GenericQueryFailed("事件日志"), err)
	}

	if eventLog == nil {
		return nil, errs.New(ierrs.ErrSysEventLogNotFound)
	}

	// 查询处理日志
	var handleLogs []*entity.SysEventHandleLog
	err = dao.SysEventHandleLog.Ctx(ctx).
		Where(dao.SysEventHandleLog.Columns().EventLogId, id).
		OrderAsc(dao.SysEventHandleLog.Columns().CreatedAt).
		Scan(&handleLogs)
	if err != nil {
		g.Log().Warningf(ctx, "查询事件处理日志失败: %v", err)
	}

	detail := &systemdto.EventLogDetailModel{
		SysEventLog: eventLog,
		HandleLogs:  handleLogs,
	}

	return detail, nil
}

// HandleListOrPage 查询事件处理日志列表
func (s *sSysEventLog) HandleListOrPage(ctx context.Context, in *systemdto.EventHandleLogQueryInp) (list []*entity.SysEventHandleLog, totalCount int, err error) {
	cols := dao.SysEventHandleLog.Columns()
	mod := dao.SysEventHandleLog.Ctx(ctx)

	// 事件日志ID
	if in.EventLogId != "" {
		mod = mod.Where(cols.EventLogId, in.EventLogId)
	}

	// 处理器名称
	if in.HandlerName != "" {
		mod = mod.Where(cols.HandlerName, in.HandlerName)
	}

	// 状态
	if in.Status >= 0 {
		mod = mod.Where(cols.Status, in.Status)
	}

	// 时间范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	mod = mod.OrderDesc(cols.CreatedAt)

	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}
	if err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("事件处理日志"), err)
	}

	return
}

// Stats 统计事件日志
func (s *sSysEventLog) Stats(ctx context.Context, in *systemdto.EventLogStatsInp) ([]*systemdto.EventLogStatsModel, error) {
	cols := dao.SysEventLog.Columns()
	mod := dao.SysEventLog.Ctx(ctx)

	// 事件名称筛选
	if in.EventName != "" {
		mod = mod.Where(cols.EventName, in.EventName)
	}

	// 时间范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 分组字段
	groupField := cols.EventName
	switch in.GroupBy {
	case "status":
		groupField = cols.Status
	case "handler":
		// 需要关联查询事件处理日志表
		return s.statsGroupByHandler(ctx, in)
	}

	var results []*systemdto.EventLogStatsModel
	err := mod.Fields(
		groupField+" as group_key",
		"COUNT(*) as total_count",
		"SUM(CASE WHEN "+cols.Status+" = 0 THEN 1 ELSE 0 END) as success_count",
		"SUM(CASE WHEN "+cols.Status+" != 0 THEN 1 ELSE 0 END) as fail_count",
	).Group(groupField).Scan(&results)

	if err != nil {
		return nil, errs.Wrap(ierrs.GenericQueryFailed("事件统计"), err)
	}

	// 计算成功率
	for _, result := range results {
		if result.TotalCount > 0 {
			rate := float64(result.SuccessCount) / float64(result.TotalCount) * 100
			result.SuccessRate = gconv.String(rate) + "%"
		} else {
			result.SuccessRate = "0%"
		}
	}

	return results, nil
}

// statsGroupByHandler 按处理器统计
func (s *sSysEventLog) statsGroupByHandler(ctx context.Context, in *systemdto.EventLogStatsInp) ([]*systemdto.EventLogStatsModel, error) {
	cols := dao.SysEventHandleLog.Columns()
	mod := dao.SysEventHandleLog.Ctx(ctx)

	// 时间范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	var results []*systemdto.EventLogStatsModel
	err := mod.Fields(
		cols.HandlerName+" as group_key",
		"COUNT(*) as total_count",
		"SUM(CASE WHEN "+cols.Status+" = 0 THEN 1 ELSE 0 END) as success_count",
		"SUM(CASE WHEN "+cols.Status+" != 0 THEN 1 ELSE 0 END) as fail_count",
	).Group(cols.HandlerName).Scan(&results)

	if err != nil {
		return nil, errs.Wrap(ierrs.GenericQueryFailed("事件统计"), err)
	}

	// 计算成功率
	for _, result := range results {
		if result.TotalCount > 0 {
			rate := float64(result.SuccessCount) / float64(result.TotalCount) * 100
			result.SuccessRate = gconv.String(rate) + "%"
		} else {
			result.SuccessRate = "0%"
		}
	}

	return results, nil
}

// Retry 重试失败的事件
func (s *sSysEventLog) Retry(ctx context.Context, eventId string, handlerName string) (bool, string, error) {
	// 查询事件日志
	var eventLog *entity.SysEventLog
	err := dao.SysEventLog.Ctx(ctx).WherePri(eventId).Scan(&eventLog)
	if err != nil {
		return false, "", errs.Wrap(ierrs.GenericQueryFailed("事件日志"), err)
	}

	if eventLog == nil {
		return false, "", errs.New(ierrs.ErrSysEventLogNotFound)
	}

	// 查询失败的处理器
	handleCols := dao.SysEventHandleLog.Columns()
	handleMod := dao.SysEventHandleLog.Ctx(ctx).
		Where(handleCols.EventLogId, eventId).
		Where(handleCols.Status+" != ?", consts.EventHandleLogStatusSuccess)

	if handlerName != "" {
		handleMod = handleMod.Where(handleCols.HandlerName, handlerName)
	}

	var failedHandlers []*entity.SysEventHandleLog
	err = handleMod.Scan(&failedHandlers)
	if err != nil {
		return false, "", errs.Wrap(ierrs.GenericQueryFailed("事件处理日志"), err)
	}

	if len(failedHandlers) == 0 {
		return false, g.I18n().T(ctx, "sys.event.retry.none_failed_handlers"), nil
	}

	// 重新构建事件
	var eventData any
	if eventLog.EventData != nil {
		eventData = eventLog.EventData.Interface()
	}

	evt := &event.Event{
		Name:      eventLog.EventName,
		Data:      eventData,
		Context:   ctx,
		Source:    eventLog.Source,
		Timestamp: time.Now(),
		TraceID:   eventLog.TraceId,
		Metadata:  make(map[string]any),
	}

	if eventLog.Metadata != nil {
		evt.Metadata = eventLog.Metadata.Map()
	}

	// 获取事件总线
	bus := event.GetDefaultBus()

	// 只重试失败的处理器
	successCount := 0
	failCount := 0
	var messages []string

	for _, failedHandler := range failedHandlers {
		// 获取处理器配置
		handlers := bus.GetHandlers(eventLog.EventName)
		var handlerConfig *event.HandlerConfig
		for _, h := range handlers {
			if h.Name == failedHandler.HandlerName {
				handlerConfig = h
				break
			}
		}

		if handlerConfig == nil {
			messages = append(messages, g.I18n().Tf(ctx, "sys.event.retry.handler.unregistered", failedHandler.HandlerName))
			failCount++
			continue
		}

		// 执行处理器
		err := handlerConfig.Handler(ctx, evt)
		if err != nil {
			messages = append(messages, g.I18n().Tf(ctx, "sys.event.retry.handler.failed", failedHandler.HandlerName, err.Error()))
			failCount++
		} else {
			messages = append(messages, g.I18n().Tf(ctx, "sys.event.retry.handler.success", failedHandler.HandlerName))
			successCount++

			// 更新处理日志状态
			_, _ = dao.SysEventHandleLog.Ctx(ctx).
				Where(handleCols.Id, failedHandler.Id).
				Data(g.Map{
					handleCols.Status:    consts.EventHandleLogStatusSuccess,
					handleCols.ErrorMsg:  "",
					handleCols.UpdatedAt: gtime.Now(),
				}).Update()
		}
	}

	// 更新事件日志状态
	if failCount == 0 {
		_, _ = dao.SysEventLog.Ctx(ctx).
			Where(dao.SysEventLog.Columns().Id, eventId).
			Data(g.Map{
				dao.SysEventLog.Columns().Status:    consts.EventLogStatusSuccess,
				dao.SysEventLog.Columns().UpdatedAt: gtime.Now(),
			}).Update()
	}

	message := g.I18n().Tf(ctx, "sys.event.retry.summary", successCount, failCount)
	return failCount == 0, message, nil
}

// BatchRetry 批量重试失败的事件
func (s *sSysEventLog) BatchRetry(ctx context.Context, eventIds []string) (successCount int, failCount int, messages []string, err error) {
	for _, eventId := range eventIds {
		success, message, retryErr := s.Retry(ctx, eventId, "")
		if retryErr != nil {
			messages = append(messages, g.I18n().Tf(ctx, "sys.event.retry.event.failed", eventId, retryErr.Error()))
			failCount++
		} else if success {
			messages = append(messages, g.I18n().Tf(ctx, "sys.event.retry.event.success", eventId))
			successCount++
		} else {
			messages = append(messages, g.I18n().Tf(ctx, "sys.event.retry.event.result", eventId, message))
			failCount++
		}
	}

	return
}

// GetMetrics 获取事件总线监控指标
func (s *sSysEventLog) GetMetrics(ctx context.Context) (*systemdto.EventBusMetrics, error) {
	bus := event.GetDefaultBus()
	config := event.GetConfig()

	// 统计事件日志
	var totalEvents, successEvents, failEvents int64
	var avgExecutionTime int64

	// 总事件数
	count, _ := dao.SysEventLog.Ctx(ctx).Count()
	totalEvents = int64(count)

	// 成功事件数
	successCount, _ := dao.SysEventLog.Ctx(ctx).
		Where(dao.SysEventLog.Columns().Status, consts.EventLogStatusSuccess).
		Count()
	successEvents = int64(successCount)

	// 失败事件数
	failEvents = totalEvents - successEvents

	// 平均执行时间（从处理日志中计算）
	var avgResult struct {
		AvgTime float64 `json:"avg_time"`
	}
	_ = dao.SysEventHandleLog.Ctx(ctx).
		Fields("AVG(execution_time) as avg_time").
		Scan(&avgResult)
	avgExecutionTime = int64(avgResult.AvgTime)

	// 计算成功率
	var successRate float64
	if totalEvents > 0 {
		successRate = float64(successEvents) / float64(totalEvents) * 100
	}

	// 获取已注册的事件和处理器数量
	allEvents := bus.GetAllEvents()
	registeredEvents := len(allEvents)
	registeredHandlers := 0
	for _, eventName := range allEvents {
		handlers := bus.GetHandlers(eventName)
		registeredHandlers += len(handlers)
	}

	metrics := &systemdto.EventBusMetrics{
		QueueSize:          0, // 队列大小需要从事件总线获取（暂不支持）
		QueueCapacity:      config.QueueSize,
		WorkerCount:        config.WorkerCount,
		TotalEvents:        totalEvents,
		SuccessEvents:      successEvents,
		FailEvents:         failEvents,
		SuccessRate:        successRate,
		AvgExecutionTime:   avgExecutionTime,
		RegisteredEvents:   registeredEvents,
		RegisteredHandlers: registeredHandlers,
	}

	return metrics, nil
}

// GetRegisteredEvents 获取所有已注册的事件
func (s *sSysEventLog) GetRegisteredEvents(ctx context.Context) ([]*systemdto.RegisteredEventModel, error) {
	bus := event.GetDefaultBus()
	allEvents := bus.GetAllEvents()

	var result []*systemdto.RegisteredEventModel
	for _, eventName := range allEvents {
		handlers := bus.GetHandlers(eventName)

		var handlerModels []*systemdto.RegisteredHandlerModel
		for _, h := range handlers {
			handlerModels = append(handlerModels, &systemdto.RegisteredHandlerModel{
				Name:       h.Name,
				Order:      h.Order,
				Timeout:    int64(h.Timeout.Seconds()),
				RetryTimes: h.RetryTimes,
			})
		}

		result = append(result, &systemdto.RegisteredEventModel{
			EventName:    eventName,
			HandlerCount: len(handlers),
			Handlers:     handlerModels,
		})
	}

	return result, nil
}

// Delete 删除事件日志
func (s *sSysEventLog) Delete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}

	return dao.SysEventLog.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 删除事件处理日志
		_, err := dao.SysEventHandleLog.Ctx(ctx).TX(tx).
			WhereIn(dao.SysEventHandleLog.Columns().EventLogId, ids).
			Delete()
		if err != nil {
			return errs.Wrap(ierrs.GenericDeleteFailed("事件处理日志"), err)
		}

		// 删除事件日志
		_, err = dao.SysEventLog.Ctx(ctx).TX(tx).
			WhereIn(dao.SysEventLog.Columns().Id, ids).
			Delete()
		if err != nil {
			return errs.Wrap(ierrs.GenericDeleteFailed("事件日志"), err)
		}

		return nil
	})
}

// Clean 清理过期事件日志
func (s *sSysEventLog) Clean(ctx context.Context, retentionDays int) error {
	if retentionDays <= 0 {
		retentionDays = 30 // 默认保留30天
	}

	// 计算过期时间
	expireTime := gtime.Now().AddDate(0, 0, -retentionDays)

	// 查询过期的事件日志ID
	var expiredIds []string
	err := dao.SysEventLog.Ctx(ctx).
		Fields(dao.SysEventLog.Columns().Id).
		Where(dao.SysEventLog.Columns().CreatedAt+" < ?", expireTime).
		Limit(1000). // 每次最多删除1000条
		Scan(&expiredIds)

	if err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("事件日志"), err)
	}

	if len(expiredIds) == 0 {
		g.Log().Infof(ctx, "没有需要清理的过期事件日志")
		return nil
	}

	// 删除过期数据
	err = s.Delete(ctx, expiredIds)
	if err != nil {
		return errs.WrapIfNoCode(ierrs.GenericDeleteFailed("事件日志"), err)
	}

	g.Log().Infof(ctx, "清理事件日志：删除 %d 条过期数据（保留%d天）", len(expiredIds), retentionDays)
	return nil
}

// WriteEventLog 写入事件日志（由事件日志记录器调用）
func (s *sSysEventLog) WriteEventLog(ctx context.Context, log *entity.SysEventLog) error {
	_, err := dao.SysEventLog.Ctx(ctx).Data(log).Insert()
	return errs.Wrap(ierrs.GenericWriteFailed("事件日志"), err)
}

// WriteEventHandleLog 写入事件处理日志（由事件日志记录器调用）
func (s *sSysEventLog) WriteEventHandleLog(ctx context.Context, log *entity.SysEventHandleLog) error {
	_, err := dao.SysEventHandleLog.Ctx(ctx).Data(log).Insert()
	return errs.Wrap(ierrs.GenericWriteFailed("事件处理日志"), err)
}

// BatchWriteEventHandleLogs 批量写入事件处理日志
func (s *sSysEventLog) BatchWriteEventHandleLogs(ctx context.Context, logs []*entity.SysEventHandleLog) error {
	if len(logs) == 0 {
		return nil
	}
	_, err := dao.SysEventHandleLog.Ctx(ctx).Data(logs).Insert()
	return errs.Wrap(ierrs.GenericWriteFailed("事件处理日志批量"), err)
}
