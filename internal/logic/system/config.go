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
	"iTi-FrameGo/utility/types"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

type sSysConfig struct{}

func NewSysConfig() *sSysConfig {
	return &sSysConfig{}
}

func init() {
	service.RegisterSysConfig(NewSysConfig())
}

// ========== 配置列表 ==========

// ListOrPage 配置列表或分页
func (s *sSysConfig) ListOrPage(ctx context.Context, in *systemdto.ConfigListInp) (*systemdto.ConfigListModel, int, error) {
	var (
		mod        = dao.SysConfig.Ctx(ctx)
		cols       = dao.SysConfig.Columns()
		list       []*systemdto.ConfigItem
		totalCount int
		err        error
	)

	// 条件构建
	if in.Group != "" {
		mod = mod.Where(cols.Group, in.Group)
	}
	if in.Key != "" {
		mod = mod.WhereLike(cols.Key, "%"+in.Key+"%")
	}
	if in.Code != "" {
		mod = mod.WhereLike(cols.Key, "%"+in.Code+"%")
	}
	if in.Name != "" {
		mod = mod.WhereLike(cols.Name, "%"+in.Name+"%")
	}
	if in.Type != "" {
		mod = mod.Where(cols.Type, in.Type)
	}
	if in.Status != nil {
		mod = mod.Where(cols.Status, *in.Status)
	}

	// 排序
	mod = mod.OrderAsc(cols.Sort).OrderAsc(cols.CreatedAt)

	// 分页查询
	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Scan(&list)
	}

	if err != nil {
		return nil, 0, errs.Wrap(ierrs.ErrSysConfigListQueryFailed, err)
	}

	return &systemdto.ConfigListModel{List: list}, totalCount, nil
}

// ========== 配置详情 ==========

// Detail 配置详情
func (s *sSysConfig) Detail(ctx context.Context, in *systemdto.ConfigDetailInp) (*systemdto.ConfigItem, error) {
	var item *systemdto.ConfigItem
	cols := dao.SysConfig.Columns()

	if err := dao.SysConfig.Ctx(ctx).Where(cols.Id, in.Id).Scan(&item); err != nil {
		return nil, errs.Wrap(ierrs.ErrSysConfigDetailQueryFailed, err)
	}

	if item == nil {
		return nil, errs.New(ierrs.ErrSysConfigNotFound)
	}

	return item, nil
}

// ========== 配置创建 ==========

// Create 创建配置
func (s *sSysConfig) Create(ctx context.Context, in *systemdto.ConfigCreateInp) error {
	// 检查 key 是否已存在
	cols := dao.SysConfig.Columns()
	count, err := dao.SysConfig.Ctx(ctx).
		Where(cols.Group, in.Group).
		Where(cols.Key, in.Key).
		Count()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysConfigKeyCheckFailed, err)
	}
	if count > 0 {
		return errs.New(ierrs.ErrSysConfigKeyExists)
	}

	// 插入数据
	_, err = dao.SysConfig.Ctx(ctx).Data(in).Insert()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysConfigCreateFailed, err)
	}

	// 审计日志
	service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{
		Module:     "系统配置",
		Action:     "创建配置",
		TargetType: "config",
		TargetId:   in.Key,
		NewValue:   in,
	})

	return nil
}

// ========== 配置更新 ==========

// Update 更新配置
func (s *sSysConfig) Update(ctx context.Context, in *systemdto.ConfigUpdateInp) error {
	cols := dao.SysConfig.Columns()

	// 查询旧数据（用于审计）
	var oldData *entity.SysConfig
	if err := dao.SysConfig.Ctx(ctx).Where(cols.Id, in.Id).Scan(&oldData); err != nil {
		return errs.Wrap(ierrs.ErrSysConfigQueryFailed, err)
	}
	if oldData == nil {
		return errs.New(ierrs.ErrSysConfigNotFound)
	}

	// 更新数据
	_, err := dao.SysConfig.Ctx(ctx).
		Where(cols.Id, in.Id).
		Data(in).
		Update()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysConfigUpdateFailed, err)
	}

	// 审计日志（记录变更）
	service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{
		Module:     "系统配置",
		Action:     "更新配置",
		TargetType: "config",
		TargetId:   in.Id,
		OldValue:   oldData,
		NewValue:   in,
	})

	// 查询更新后的值
	var newData *entity.SysConfig
	if err := dao.SysConfig.Ctx(ctx).Where(cols.Id, in.Id).Scan(&newData); err == nil && newData != nil {
		// 发布配置变更事件（传递新值）
		value := newData.Value
		if value == "" {
			value = newData.DefaultValue
		}
		event.Publish(consts.EventConfigChanged, g.Map{
			"group": oldData.Group,
			"key":   oldData.Key,
			"value": types.Convert(value, newData.Type),
		}, event.WithContext(ctx))
	}

	return nil
}

// ========== 配置删除 ==========

// Delete 删除配置
func (s *sSysConfig) Delete(ctx context.Context, in *systemdto.ConfigDeleteInp) error {
	cols := dao.SysConfig.Columns()

	// 查询要删除的配置（用于审计）
	var configs []*entity.SysConfig
	if err := dao.SysConfig.Ctx(ctx).WhereIn(cols.Id, in.Ids).Scan(&configs); err != nil {
		return errs.Wrap(ierrs.ErrSysConfigQueryFailed, err)
	}

	// 检查是否有系统默认配置
	for _, cfg := range configs {
		if cfg.IsDefault {
			return errs.New(ierrs.ErrSysConfigDefaultProtected)
		}
	}

	// 删除
	_, err := dao.SysConfig.Ctx(ctx).WhereIn(cols.Id, in.Ids).Delete()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysConfigDeleteFailed, err)
	}

	// 审计日志
	for _, cfg := range configs {
		service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{
			Module:     "系统配置",
			Action:     "删除配置",
			TargetType: "config",
			TargetId:   cfg.Id,
			OldValue:   cfg,
		})
	}

	return nil
}

// ========== 配置重置 ==========

// Reset 重置为默认值
func (s *sSysConfig) Reset(ctx context.Context, in *systemdto.ConfigResetInp) error {
	cols := dao.SysConfig.Columns()

	// 查询配置
	var configs []*entity.SysConfig
	if err := dao.SysConfig.Ctx(ctx).WhereIn(cols.Id, in.Ids).Scan(&configs); err != nil {
		return errs.Wrap(ierrs.ErrSysConfigQueryFailed, err)
	}

	// 批量重置
	for _, cfg := range configs {
		if cfg.DefaultValue == "" {
			continue
		}

		oldValue := cfg.Value
		_, err := dao.SysConfig.Ctx(ctx).
			Where(cols.Id, cfg.Id).
			Data(g.Map{cols.Value: cfg.DefaultValue}).
			Update()
		if err != nil {
			return errs.Wrap(gcode.WithCode(ierrs.ErrSysConfigResetFailed, cfg.Key), err)
		}

		// 审计日志
		service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{
			Module:     "系统配置",
			Action:     "重置配置",
			TargetType: "config",
			TargetId:   cfg.Id,
			OldValue:   g.Map{"value": oldValue},
			NewValue:   g.Map{"value": cfg.DefaultValue},
		})

		// 发布配置变更事件（传递新值）
		event.Publish(consts.EventConfigChanged, g.Map{
			"group": cfg.Group,
			"key":   cfg.Key,
			"value": types.Convert(cfg.DefaultValue, cfg.Type),
		}, event.WithContext(ctx))
	}

	return nil
}

// ========== 配置分组列表 ==========

// GroupList 获取配置分组列表
func (s *sSysConfig) GroupList(ctx context.Context) (*systemdto.ConfigGroupListModel, error) {
	cols := dao.SysConfig.Columns()

	var groups []*systemdto.ConfigGroup
	err := dao.SysConfig.Ctx(ctx).
		Fields(cols.Group, "COUNT(1) as count").
		Group(cols.Group).
		Scan(&groups)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysConfigGroupsQueryFailed, err)
	}

	// 补充分组名称
	for _, g := range groups {
		if name, ok := consts.ConfigGroupNames[g.Group]; ok {
			g.Name = name
		} else {
			g.Name = g.Group
		}
	}

	return &systemdto.ConfigGroupListModel{List: groups}, nil
}

// ========== 按分组获取配置 ==========

// GetConfigByGroup 获取指定分组的配置（返回 Map）
func (s *sSysConfig) GetConfigByGroup(ctx context.Context, in *systemdto.GetConfigInp) (*systemdto.GetConfigModel, error) {
	if in.Group == "" {
		return nil, errs.New(ierrs.ErrSysConfigGroupRequired)
	}

	// 只查询必要字段
	cols := dao.SysConfig.Columns()
	var models []*entity.SysConfig

	err := dao.SysConfig.Ctx(ctx).
		Fields(cols.Key, cols.Value, cols.Type, cols.DefaultValue).
		Where(cols.Group, in.Group).
		Where(cols.Status, consts.StatusEnabled).
		OrderAsc(cols.Sort).
		Scan(&models)

	if err != nil {
		return nil, errs.Wrap(gcode.WithCode(ierrs.ErrSysConfigGroupQueryFailed, in.Group), err)
	}

	// 数据库中没有配置
	if len(models) == 0 {
		return &systemdto.GetConfigModel{List: g.Map{}}, nil
	}

	// 构建配置 Map，自动填充默认值
	res := &systemdto.GetConfigModel{List: make(g.Map, len(models))}
	for _, v := range models {
		// 优先使用 value，其次使用 default_value
		finalValue := v.Value
		if finalValue == "" {
			finalValue = v.DefaultValue
		}

		// 类型转换
		res.List[v.Key] = types.Convert(finalValue, v.Type)
	}

	return res, nil
}

// ========== 按分组更新配置 ==========

// UpdateByGroup 按分组更新配置
func (s *sSysConfig) UpdateByGroup(ctx context.Context, in *systemdto.UpdateConfigInp) error {
	if in.Group == "" {
		return errs.New(ierrs.ErrSysConfigGroupRequired)
	}

	var (
		mod    = dao.SysConfig.Ctx(ctx)
		cols   = dao.SysConfig.Columns()
		models []*entity.SysConfig
	)

	if err := mod.Where(cols.Group, in.Group).Scan(&models); err != nil {
		return errs.Wrap(ierrs.ErrSysConfigQueryFailed, err)
	}

	// 优化：使用 map 提升查询效率
	configMap := make(map[string]*entity.SysConfig, len(models))
	for _, m := range models {
		configMap[m.Key] = m
	}

	// 构建更新后的配置数据（基于已有数据 + 更新的数据）
	groupData := make(map[string]any, len(models)+len(in.List))

	// 先填充所有现有配置
	for _, m := range models {
		value := m.Value
		if value == "" {
			value = m.DefaultValue
		}
		groupData[m.Key] = types.Convert(value, m.Type)
	}

	err := dao.SysConfig.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for k, v := range in.List {
			row := configMap[k]
			if row == nil {
				// 配置不存在，创建新配置
				_, err := dao.SysConfig.Ctx(ctx).Data(g.Map{
					cols.Group:  in.Group,
					cols.Key:    k,
					cols.Value:  gconv.String(v),
					cols.Name:   k,
					cols.Type:   consts.TypeString,
					cols.Status: consts.StatusEnabled,
				}).Insert()
				if err != nil {
					return errs.Wrap(gcode.WithCode(ierrs.ErrSysConfigGroupItemCreateFailed, k), err)
				}
				// 新创建的配置，直接使用输入值（类型默认为 string）
				groupData[k] = types.Convert(gconv.String(v), consts.TypeString)
				continue
			}

			// 更新
			_, err := dao.SysConfig.Ctx(ctx).
				Where(cols.Id, row.Id).
				Data(g.Map{cols.Value: gconv.String(v), cols.UpdatedAt: gtime.Now()}).
				Update()
			if err != nil {
				return errs.Wrap(gcode.WithCode(ierrs.ErrSysConfigGroupItemUpdateFailed, k), err)
			}

			// 审计日志
			service.SysAuditLog().Record(ctx, &systemdto.AuditLogCreateInp{
				Module:     "系统配置",
				Action:     "更新配置",
				TargetType: "config",
				TargetId:   row.Id,
				OldValue:   g.Map{"value": row.Value},
				NewValue:   g.Map{"value": v},
			})

			// 更新 groupData 中的值（使用原有的类型）
			groupData[k] = types.Convert(gconv.String(v), row.Type)
		}
		return nil
	})

	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysConfigGroupUpdateFailed, err)
	}

	// 发布配置变更事件（携带完整的分组数据，无需再次查询）
	event.Publish(consts.EventConfigChanged, g.Map{
		"group":     in.Group,
		"groupData": groupData,
	}, event.WithContext(ctx))

	return nil
}

// ========== 配置同步 ==========

// SyncConfig 同步配置（发布事件，触发缓存更新）
func (s *sSysConfig) SyncConfig(ctx context.Context, groups ...string) error {
	// 如果没有指定分组，查询所有分组
	if len(groups) == 0 {
		cols := dao.SysConfig.Columns()
		var groupArray gdb.Array
		var err error
		groupArray, err = dao.SysConfig.Ctx(ctx).
			Fields(cols.Group).
			Group(cols.Group).
			Array()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysConfigGroupsQueryFailed, err)
		}
		groups = gconv.Strings(groupArray)
	}

	cols := dao.SysConfig.Columns()
	for _, group := range groups {
		// 预先查询该分组的所有配置数据
		var configs []*entity.SysConfig
		err := dao.SysConfig.Ctx(ctx).
			Where(cols.Group, group).
			Where(cols.Status, consts.StatusEnabled).
			OrderAsc(cols.Sort).
			Scan(&configs)

		if err != nil {
			g.Log().Warningf(ctx, "[Config] 查询配置分组 [%s] 失败: %v", group, err)
			// 查询失败也发布事件，让事件处理器的兜底逻辑处理
			event.Publish(consts.EventConfigChanged, g.Map{
				"group": group,
			}, event.WithContext(ctx))
			continue
		}

		// 构建配置数据 Map
		groupData := make(map[string]any, len(configs))
		for _, cfg := range configs {
			value := cfg.Value
			if value == "" {
				value = cfg.DefaultValue
			}
			groupData[cfg.Key] = types.Convert(value, cfg.Type)
		}

		// 发布配置变更事件（携带完整的分组数据）
		event.Publish(consts.EventConfigChanged, g.Map{
			"group":     group,
			"groupData": groupData,
		}, event.WithContext(ctx))
		g.Log().Infof(ctx, "[Config] 已发布配置同步事件: %s (%d项)", group, len(groupData))
	}

	return nil
}
