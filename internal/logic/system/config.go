package system

import (
	"context"
	"strings"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	configlib "iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/event"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysConfig struct{}

func NewSysConfig() *sSysConfig {
	return &sSysConfig{}
}

func init() {
	service.RegisterSysConfig(NewSysConfig())
}

func (s *sSysConfig) ListOrPage(ctx context.Context, in *systemdto.ConfigListInp) (*systemdto.ConfigListModel, int, error) {
	var (
		mod        = dao.SysConfig.Ctx(ctx)
		cols       = dao.SysConfig.Columns()
		rows       []*entity.SysConfig
		totalCount int
		err        error
	)

	if in.Group != "" {
		mod = mod.Where(cols.GroupCode, in.Group)
	}
	fieldPath := strings.TrimSpace(in.FieldPath)
	if fieldPath == "" {
		fieldPath = strings.TrimSpace(in.Key)
	}
	if fieldPath == "" {
		fieldPath = strings.TrimSpace(in.Code)
	}
	if fieldPath != "" {
		mod = mod.WhereLike(cols.FieldPath, "%"+fieldPath+"%")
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

	mod = mod.OrderAsc(cols.Sort).OrderAsc(cols.CreatedAt)

	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&rows, &totalCount, false)
	} else {
		err = mod.Scan(&rows)
		totalCount = len(rows)
	}
	if err != nil {
		return nil, 0, errs.Wrap(ierrs.ErrSysConfigListQueryFailed, err)
	}

	list := make([]*systemdto.ConfigItem, 0, len(rows))
	for _, row := range rows {
		list = append(list, configItemFromRow(row))
	}
	return &systemdto.ConfigListModel{List: list}, totalCount, nil
}

func (s *sSysConfig) Detail(ctx context.Context, in *systemdto.ConfigDetailInp) (*systemdto.ConfigItem, error) {
	cols := dao.SysConfig.Columns()
	var row *entity.SysConfig
	if err := dao.SysConfig.Ctx(ctx).Where(cols.Id, in.Id).Scan(&row); err != nil {
		return nil, errs.Wrap(ierrs.ErrSysConfigDetailQueryFailed, err)
	}
	if row == nil {
		return nil, errs.New(ierrs.ErrSysConfigNotFound)
	}
	return configItemFromRow(row), nil
}

func (s *sSysConfig) Create(ctx context.Context, in *systemdto.ConfigCreateInp) error {
	cols := dao.SysConfig.Columns()
	fieldPath := normalizedFieldPath(in.FieldPath, in.Key)
	if fieldPath == "" {
		return errs.New(ierrs.ErrSysConfigGroupRequired)
	}

	count, err := dao.SysConfig.Ctx(ctx).
		Where(cols.GroupCode, in.Group).
		Where(cols.FieldPath, fieldPath).
		Count()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysConfigKeyCheckFailed, err)
	}
	if count > 0 {
		return errs.New(ierrs.ErrSysConfigKeyExists)
	}

	_, err = dao.SysConfig.Ctx(ctx).Data(g.Map{
		cols.Id:           guid.S(),
		cols.GroupCode:    in.Group,
		cols.FieldPath:    fieldPath,
		cols.Type:         in.Type,
		cols.Name:         in.Name,
		cols.Desc:         in.Desc,
		cols.Remark:       in.Remark,
		cols.DefaultValue: in.DefaultValue,
		cols.Value:        nullableValue(in.Value),
		cols.Sort:         in.Sort,
		cols.Status:       inputStatus(in.Status),
		cols.IsSecret:     in.IsSecret,
	}).Insert()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysConfigCreateFailed, err)
	}

	publishConfigChanged(ctx, in.Group)
	return nil
}

func (s *sSysConfig) Update(ctx context.Context, in *systemdto.ConfigUpdateInp) error {
	cols := dao.SysConfig.Columns()
	var row *entity.SysConfig
	if err := dao.SysConfig.Ctx(ctx).Where(cols.Id, in.Id).Scan(&row); err != nil {
		return errs.Wrap(ierrs.ErrSysConfigQueryFailed, err)
	}
	if row == nil {
		return errs.New(ierrs.ErrSysConfigNotFound)
	}

	fieldPath := normalizedFieldPath(in.FieldPath, in.Key)
	if fieldPath == "" {
		fieldPath = row.FieldPath
	}

	if fieldPath != row.FieldPath {
		count, err := dao.SysConfig.Ctx(ctx).
			Where(cols.GroupCode, row.GroupCode).
			Where(cols.FieldPath, fieldPath).
			WhereNot(cols.Id, row.Id).
			Count()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysConfigKeyCheckFailed, err)
		}
		if count > 0 {
			return errs.New(ierrs.ErrSysConfigKeyExists)
		}
	}

	data := g.Map{
		cols.FieldPath: fieldPath,
		cols.Name:      in.Name,
		cols.Type:      fallbackString(in.Type, row.Type),
		cols.Desc:      in.Desc,
		cols.Remark:    in.Remark,
		cols.Sort:      in.Sort,
		cols.IsSecret:  in.IsSecret,
	}
	if in.DefaultValue != "" || row.DefaultValue != "" {
		data[cols.DefaultValue] = in.DefaultValue
	}
	if in.Value != "" {
		data[cols.Value] = in.Value
	}
	if in.Status != nil {
		data[cols.Status] = *in.Status
	}

	if _, err := dao.SysConfig.Ctx(ctx).Where(cols.Id, row.Id).Data(data).Update(); err != nil {
		return errs.Wrap(ierrs.ErrSysConfigUpdateFailed, err)
	}

	publishConfigChanged(ctx, row.GroupCode)
	return nil
}

func (s *sSysConfig) Delete(ctx context.Context, in *systemdto.ConfigDeleteInp) error {
	cols := dao.SysConfig.Columns()
	var rows []*entity.SysConfig
	if err := dao.SysConfig.Ctx(ctx).WhereIn(cols.Id, in.Ids).Scan(&rows); err != nil {
		return errs.Wrap(ierrs.ErrSysConfigQueryFailed, err)
	}
	if _, err := dao.SysConfig.Ctx(ctx).WhereIn(cols.Id, in.Ids).Delete(); err != nil {
		return errs.Wrap(ierrs.ErrSysConfigDeleteFailed, err)
	}
	changedGroups := make(map[string]struct{})
	for _, row := range rows {
		changedGroups[row.GroupCode] = struct{}{}
	}
	for group := range changedGroups {
		publishConfigChanged(ctx, group)
	}
	return nil
}

func (s *sSysConfig) Reset(ctx context.Context, in *systemdto.ConfigResetInp) error {
	cols := dao.SysConfig.Columns()
	var rows []*entity.SysConfig
	if err := dao.SysConfig.Ctx(ctx).WhereIn(cols.Id, in.Ids).Scan(&rows); err != nil {
		return errs.Wrap(ierrs.ErrSysConfigQueryFailed, err)
	}

	for _, row := range rows {
		if _, err := dao.SysConfig.Ctx(ctx).
			Where(cols.Id, row.Id).
			Data(g.Map{
				cols.Value:     nil,
			}).
			Update(); err != nil {
			return errs.Wrap(gcode.WithCode(ierrs.ErrSysConfigResetFailed, row.FieldPath), err)
		}
	}

	changedGroups := make(map[string]struct{})
	for _, row := range rows {
		changedGroups[row.GroupCode] = struct{}{}
	}
	for group := range changedGroups {
		publishConfigChanged(ctx, group)
	}
	return nil
}

func (s *sSysConfig) GroupList(ctx context.Context) (*systemdto.ConfigGroupListModel, error) {
	schemas, err := configlib.Schemas()
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int)
	var raw []*struct {
		GroupCode string `orm:"group_code"`
		Count     int    `orm:"count"`
	}
	if err := dao.SysConfig.Ctx(ctx).
		Fields(dao.SysConfig.Columns().GroupCode+", COUNT(1) as count").
		Group(dao.SysConfig.Columns().GroupCode).
		Scan(&raw); err != nil {
		return nil, errs.Wrap(ierrs.ErrSysConfigGroupsQueryFailed, err)
	}
	for _, item := range raw {
		counts[item.GroupCode] = item.Count
	}

	result := make([]*systemdto.ConfigGroup, 0, len(schemas))
	for _, schema := range schemas {
		result = append(result, &systemdto.ConfigGroup{
			Group: schema.Group,
			Name:  schema.Name,
			Count: counts[schema.Group],
		})
	}
	return &systemdto.ConfigGroupListModel{List: result}, nil
}

func (s *sSysConfig) GetConfigByGroup(ctx context.Context, in *systemdto.GetConfigInp) (*systemdto.GetConfigModel, error) {
	if in.Group == "" {
		return nil, errs.New(ierrs.ErrSysConfigGroupRequired)
	}
	data, err := configlib.GetMap(ctx, in.Group)
	if err != nil {
		return nil, errs.Wrap(gcode.WithCode(ierrs.ErrSysConfigGroupQueryFailed, in.Group), err)
	}
	return &systemdto.GetConfigModel{List: data}, nil
}

func (s *sSysConfig) UpdateByGroup(ctx context.Context, in *systemdto.UpdateConfigInp) error {
	if in.Group == "" {
		return errs.New(ierrs.ErrSysConfigGroupRequired)
	}

	schema, err := configlib.Schema(in.Group)
	if err != nil {
		return errs.Wrap(ierrs.ErrSysConfigGroupQueryFailed, err)
	}
	if err = configlib.SyncConfig(ctx, in.Group); err != nil {
		return errs.Wrap(ierrs.ErrSysConfigGroupUpdateFailed, err)
	}

	flatValues, err := configlib.FlattenInputBySchema(schema, map[string]any(in.List))
	if err != nil {
		return errs.Wrap(ierrs.ErrSysConfigGroupUpdateFailed, err)
	}
	if len(flatValues) == 0 {
		return nil
	}

	rows, err := s.groupRows(ctx, in.Group)
	if err != nil {
		return errs.Wrap(ierrs.ErrSysConfigQueryFailed, err)
	}
	rowMap := make(map[string]*entity.SysConfig, len(rows))
	for _, row := range rows {
		rowMap[row.FieldPath] = row
	}

	err = dao.SysConfig.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for fieldPath, value := range flatValues {
			row := rowMap[fieldPath]
			field, _ := schema.Field(fieldPath)
			if row == nil {
				if field == nil {
					continue
				}
				if _, err := dao.SysConfig.Ctx(ctx).TX(tx).Data(g.Map{
					dao.SysConfig.Columns().Id:           guid.S(),
					dao.SysConfig.Columns().GroupCode:    in.Group,
					dao.SysConfig.Columns().FieldPath:    fieldPath,
					dao.SysConfig.Columns().Type:         field.Type,
					dao.SysConfig.Columns().Name:         field.Name,
					dao.SysConfig.Columns().DefaultValue: field.DefaultValue,
					dao.SysConfig.Columns().Value:        value,
					dao.SysConfig.Columns().Sort:         0,
					dao.SysConfig.Columns().Status:       consts.StatusEnabled,
					dao.SysConfig.Columns().IsSecret:     field.IsSecret,
				}).Insert(); err != nil {
					return errs.Wrap(gcode.WithCode(ierrs.ErrSysConfigGroupItemCreateFailed, fieldPath), err)
				}
				continue
			}

			if _, err := dao.SysConfig.Ctx(ctx).TX(tx).
				Where(dao.SysConfig.Columns().Id, row.Id).
				Data(g.Map{
					dao.SysConfig.Columns().Value: value,
				}).
				Update(); err != nil {
				return errs.Wrap(gcode.WithCode(ierrs.ErrSysConfigGroupItemUpdateFailed, fieldPath), err)
			}
		}
		return nil
	})
	if err != nil {
		return errs.WrapIfNoCode(ierrs.ErrSysConfigGroupUpdateFailed, err)
	}

	publishConfigChanged(ctx, in.Group)
	return nil
}

func (s *sSysConfig) SyncConfig(ctx context.Context, groups ...string) error {
	if err := configlib.SyncConfig(ctx, groups...); err != nil {
		return errs.Wrap(ierrs.ErrSysConfigGroupUpdateFailed, err)
	}
	return nil
}

func (s *sSysConfig) groupRows(ctx context.Context, group string) ([]*entity.SysConfig, error) {
	cols := dao.SysConfig.Columns()
	rows := make([]*entity.SysConfig, 0)
	if err := dao.SysConfig.Ctx(ctx).
		Where(cols.GroupCode, group).
		Scan(&rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func configItemFromRow(row *entity.SysConfig) *systemdto.ConfigItem {
	if row == nil {
		return nil
	}
	item := &systemdto.ConfigItem{
		Id:           row.Id,
		Group:        row.GroupCode,
		FieldPath:    row.FieldPath,
		Key:          row.FieldPath,
		Name:         row.Name,
		Type:         row.Type,
		DefaultValue: row.DefaultValue,
		Sort:         row.Sort,
		Desc:         row.Desc,
		Remark:       row.Remark,
		Status:       row.Status,
		IsSecret:     row.IsSecret == 1,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
	if row.Value != nil {
		item.Value = *row.Value
		item.ValueSet = true
	}
	return item
}

func publishConfigChanged(ctx context.Context, group string) {
	event.Publish(consts.EventConfigChanged, g.Map{"group": group}, event.WithContext(ctx))
}

func normalizedFieldPath(fieldPath, key string) string {
	fieldPath = strings.TrimSpace(fieldPath)
	if fieldPath != "" {
		return fieldPath
	}
	return strings.TrimSpace(key)
}

func inputStatus(status *int) int {
	if status == nil {
		return consts.StatusEnabled
	}
	return *status
}

func nullableValue(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func fallbackString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}
