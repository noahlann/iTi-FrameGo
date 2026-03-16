package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/contexts"
	"iTi-FrameGo/internal/library/iplocation"
	"iTi-FrameGo/internal/library/queue"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/diff"
	"iTi-FrameGo/utility/errs"
	"iTi-FrameGo/utility/sensitive"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysAuditLog struct{}

func NewSysAuditLog() *sSysAuditLog {
	return &sSysAuditLog{}
}

func init() {
	service.RegisterSysAuditLog(NewSysAuditLog())
}

// Record 记录审计日志（手动调用）
func (s *sSysAuditLog) Record(ctx context.Context, in *systemdto.AuditLogCreateInp) error {
	// 1. 检查是否启用审计日志
	config, err := s.getConfig(ctx)
	if err != nil {
		g.Log().Warning(ctx, "获取审计日志配置失败:", err)
		return nil // 配置获取失败不影响业务
	}

	if !config.Enabled {
		return nil // 未启用，直接返回
	}

	// 2. 检查审计级别
	if in.Level < config.MinLevel {
		return nil // 级别不够，不记录
	}

	// 3. 检查排除列表
	if s.isExcluded(config, in.Module, in.Action) {
		return nil
	}

	// 4. 自动填充操作人信息
	s.fillOperatorInfo(ctx, in)

	// 5. 敏感数据脱敏
	s.maskSensitiveData(config, in)

	// 6. 计算差异
	if in.OldValue != nil && in.NewValue != nil {
		diffJson, _ := diff.Compare(in.OldValue, in.NewValue)
		in.Diff = diffJson
	}

	// 7. 构建实体
	entity := s.buildEntity(ctx, in)

	// 8. 写入日志
	if config.Queue {
		// 异步队列写入
		return errs.Wrap(ierrs.GenericOperationFailed("审计日志写入"), queue.Push(consts.QueueAuditLogTopic, entity))
	}
	// 同步写入
	return s.RealWrite(ctx, entity)
}

// RealWrite 真实写入数据库
func (s *sSysAuditLog) RealWrite(ctx context.Context, log *entity.SysAuditLog) error {
	if log.Id == "" {
		log.Id = guid.S()
	}
	_, err := dao.SysAuditLog.Ctx(ctx).Data(log).Insert()
	if err != nil {
		err = errs.Wrap(ierrs.GenericOperationFailed("审计日志写入"), err)
		g.Log().Error(ctx, "写入审计日志失败:", err)
	}
	return errs.WrapIfNoCode(ierrs.GenericOperationFailed("审计日志写入"), err)
}

// getConfig 获取审计日志配置
func (s *sSysAuditLog) getConfig(ctx context.Context) (*systemdto.AuditLogConfig, error) {
	// 默认配置
	config := &systemdto.AuditLogConfig{
		Enabled:       true,
		MinLevel:      consts.AuditLevelInfo, // 默认记录所有级别
		Queue:         true,
		RetentionDays: 180, // 6个月
		SensitiveFields: []string{
			"password", "pwd", "phone", "mobile", "email",
			"id_card", "idcard", "bank_card", "bankcard",
		},
	}

	// 从系统配置加载（散列存储）
	// 注意：审计日志配置现在应该从 config 包获取，而不是从数据库
	// 这里暂时使用默认配置
	// TODO: 如果需要从数据库加载审计配置，需要实现相应的配置加载逻辑
	return config, nil
}

// isExcluded 检查是否在排除列表中
func (s *sSysAuditLog) isExcluded(config *systemdto.AuditLogConfig, module, action string) bool {
	for _, m := range config.ExcludedModules {
		if m == module {
			return true
		}
	}

	for _, a := range config.ExcludedActions {
		if a == action {
			return true
		}
	}

	return false
}

// fillOperatorInfo 自动填充操作人信息
func (s *sSysAuditLog) fillOperatorInfo(ctx context.Context, in *systemdto.AuditLogCreateInp) {
	if in.OperatorId == "" {
		in.OperatorId = token.UserId(ctx)
	}

	if in.OperatorName == "" {
		// 从完整用户信息中获取用户名
		if user := token.GetFullUser(ctx); user != nil {
			in.OperatorName = user.Username
		}
	}

	if in.OperatorType == "" {
		in.OperatorType = consts.OperatorTypeUser
	}

	request := ghttp.RequestFromCtx(ctx)
	if request != nil {
		if in.OperatorIp == "" {
			in.OperatorIp = iplocation.GetClientIp(request)

			// 获取地理位置
			ipData, _ := iplocation.GetLocation(ctx, in.OperatorIp)
			if ipData != nil && in.OperatorLocation == "" {
				in.OperatorLocation = ipData.Province + ipData.City + ipData.Area
			}
		}

		if in.UserAgent == "" {
			in.UserAgent = request.Header.Get("User-Agent")
		}
	}

	if in.TraceId == "" {
		mctx := contexts.Get(ctx)
		if mctx != nil && mctx.Response != nil {
			in.TraceId = mctx.Response.TraceID
		}
	}
}

// maskSensitiveData 敏感数据脱敏
func (s *sSysAuditLog) maskSensitiveData(config *systemdto.AuditLogConfig, in *systemdto.AuditLogCreateInp) {
	if in.OldValue != nil {
		if oldMap, ok := in.OldValue.(map[string]any); ok {
			in.OldValue = sensitive.MaskDataWithFields(oldMap, config.SensitiveFields)
		}
	}

	if in.NewValue != nil {
		if newMap, ok := in.NewValue.(map[string]any); ok {
			in.NewValue = sensitive.MaskDataWithFields(newMap, config.SensitiveFields)
		}
	}
}

// buildEntity 构建实体
func (s *sSysAuditLog) buildEntity(ctx context.Context, in *systemdto.AuditLogCreateInp) *entity.SysAuditLog {
	return &entity.SysAuditLog{
		Id:               guid.S(),
		TraceId:          in.TraceId,
		Module:           in.Module,
		Action:           in.Action,
		Level:            in.Level,
		RiskLevel:        in.RiskLevel,
		OperatorId:       in.OperatorId,
		OperatorName:     in.OperatorName,
		OperatorType:     in.OperatorType,
		OperatorIp:       in.OperatorIp,
		OperatorLocation: in.OperatorLocation,
		TargetType:       in.TargetType,
		TargetId:         in.TargetId,
		TargetName:       in.TargetName,
		TargetLabel:      in.TargetLabel,
		OperationDesc:    in.OperationDesc,
		OldValue:         gjson.New(in.OldValue),
		NewValue:         gjson.New(in.NewValue),
		Diff:             in.Diff,
		Reason:           in.Reason,
		BusinessId:       in.BusinessId,
		ExtraData:        gjson.New(in.ExtraData),
		Tags:             in.Tags,
		UserAgent:        in.UserAgent,
		Status:           in.Status,
		ErrorMsg:         in.ErrorMsg,
		Duration:         in.Duration,
		CreatedAt:        gtime.Now(),
		UpdatedAt:        gtime.Now(),
	}
}

// ListOrPage 查询审计日志列表
func (s *sSysAuditLog) ListOrPage(ctx context.Context, in *systemdto.AuditLogQueryInp) (res *systemdto.AuditLogListModel, totalCount int, err error) {
	cols := dao.SysAuditLog.Columns()
	mod := dao.SysAuditLog.Ctx(ctx)

	// 模块
	if in.Module != "" {
		mod = mod.Where(cols.Module, in.Module)
	}

	// 操作
	if in.Action != "" {
		mod = mod.Where(cols.Action, in.Action)
	}

	// 级别
	if in.Level > 0 {
		mod = mod.Where(cols.Level, in.Level)
	}

	// 操作人
	if in.OperatorId != "" {
		mod = mod.Where(cols.OperatorId, in.OperatorId)
	}

	if in.OperatorName != "" {
		mod = mod.WhereLike(cols.OperatorName, "%"+in.OperatorName+"%")
	}

	// 目标
	if in.TargetType != "" {
		mod = mod.Where(cols.TargetType, in.TargetType)
	}

	if in.TargetId != "" {
		mod = mod.Where(cols.TargetId, in.TargetId)
	}

	// 状态
	if in.Status > 0 {
		mod = mod.Where(cols.Status, in.Status)
	}

	// 关键字（搜索目标名称、操作描述）
	if in.Keyword != "" {
		mod = mod.Where(cols.TargetName+" LIKE ? OR "+cols.OperationDesc+" LIKE ?",
			"%"+in.Keyword+"%", "%"+in.Keyword+"%")
	}

	// 时间范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	mod = mod.OrderDesc(cols.CreatedAt)

	var list []*entity.SysAuditLog
	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}
	if err != nil {
		return nil, 0, errs.Wrap(ierrs.GenericQueryFailed("审计日志列表"), err)
	}

	res = &systemdto.AuditLogListModel{
		List: list,
	}
	return
}

// Detail 查询审计日志详情
func (s *sSysAuditLog) Detail(ctx context.Context, id string) (*systemdto.AuditLogDetailModel, error) {
	var entity *entity.SysAuditLog
	err := dao.SysAuditLog.Ctx(ctx).WherePri(id).Scan(&entity)
	if err != nil {
		return nil, errs.Wrap(ierrs.GenericQueryFailed("审计日志详情"), err)
	}

	if entity == nil {
		return nil, errs.New(ierrs.ErrSysAuditNotFound)
	}

	// 格式化差异
	detail := &systemdto.AuditLogDetailModel{
		SysAuditLog: entity,
	}

	if entity.Diff != nil && !entity.Diff.Var().IsEmpty() {
		detail.DiffFormatted = diff.Format(entity.Diff)
	}

	return detail, nil
}

// Stats 统计审计日志
func (s *sSysAuditLog) Stats(ctx context.Context, in *systemdto.AuditLogStatsInp) ([]*systemdto.AuditLogStatsModel, error) {
	cols := dao.SysAuditLog.Columns()
	mod := dao.SysAuditLog.Ctx(ctx)

	// 模块筛选
	if in.Module != "" {
		mod = mod.Where(cols.Module, in.Module)
	}

	// 时间范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}

	// 分组字段
	groupField := cols.Module
	switch in.GroupBy {
	case "action":
		groupField = cols.Action
	case "operator":
		groupField = cols.OperatorId
	case "level":
		groupField = cols.Level
	}

	var results []*systemdto.AuditLogStatsModel
	err := mod.Fields(
		groupField+" as group_key",
		"COUNT(*) as total_count",
		"SUM(CASE WHEN "+cols.Status+" = 1 THEN 1 ELSE 0 END) as success_count",
		"SUM(CASE WHEN "+cols.Status+" = 2 THEN 1 ELSE 0 END) as fail_count",
	).Group(groupField).Scan(&results)
	if err != nil {
		return nil, errs.Wrap(ierrs.GenericQueryFailed("审计日志统计"), err)
	}
	return results, nil
}

// Delete 删除审计日志（仅超级管理员）
func (s *sSysAuditLog) Delete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}

	// 记录删除操作本身也需要审计
	_ = s.Record(ctx, &systemdto.AuditLogCreateInp{
		Module:        consts.AuditModuleSystem,
		Action:        consts.AuditActionDelete,
		Level:         consts.AuditLevelCritical,
		RiskLevel:     consts.RiskLevelHigh,
		TargetType:    "audit_log",
		TargetLabel:   "删除审计日志",
		OperationDesc: "删除审计日志",
		ExtraData: map[string]any{
			"ids":   ids,
			"count": len(ids),
		},
		Status: consts.AuditStatusSuccess,
	})

	_, err := dao.SysAuditLog.Ctx(ctx).WhereIn(dao.SysAuditLog.Columns().Id, ids).Delete()
	if err != nil {
		return errs.Wrap(ierrs.GenericDeleteFailed("审计日志"), err)
	}
	return nil
}

// Clean 清理过期审计日志
func (s *sSysAuditLog) Clean(ctx context.Context) error {
	config, err := s.getConfig(ctx)
	if err != nil {
		return errs.Wrap(ierrs.GenericOperationFailed("审计日志清理"), err)
	}

	// 计算过期时间
	expireTime := gtime.Now().AddDate(0, 0, -config.RetentionDays)

	// 删除过期数据
	result, err := dao.SysAuditLog.Ctx(ctx).
		Where(dao.SysAuditLog.Columns().CreatedAt+" < ?", expireTime).
		Delete()

	if err != nil {
		return errs.Wrap(ierrs.GenericOperationFailed("审计日志清理"), err)
	}

	affected, _ := result.RowsAffected()
	g.Log().Infof(ctx, "清理审计日志：删除 %d 条过期数据（保留%d天）", affected, config.RetentionDays)

	return nil
}
