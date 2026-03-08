package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysDict struct {
	cache *gcache.Cache
}

func NewSysDict() *sSysDict {
	return &sSysDict{
		cache: gcache.New(),
	}
}

func init() {
	service.RegisterSysDict(NewSysDict())
}

// ========== 字典类型 ==========

// TypeListOrPage 获取字典类型列表或分页
func (s *sSysDict) TypeListOrPage(ctx context.Context, in *systemdto.DictTypeQueryInp) (list []*entity.SysDictType, totalCount int, err error) {
	mod := dao.SysDictType.Ctx(ctx)
	cols := dao.SysDictType.Columns()

	// 关键字搜索
	if in.Keyword != "" {
		mod = mod.WhereOrLike(cols.Name, iorm.Like(in.Keyword)).
			WhereOrLike(cols.Code, iorm.Like(in.Keyword))
	}

	// 类型名称
	if in.Name != "" {
		mod = mod.WhereLike(cols.Name, iorm.Like(in.Name))
	}

	// 类型编码
	if in.Code != "" {
		mod = mod.WhereLike(cols.Code, iorm.Like(in.Code))
	}

	// 状态
	if in.Status != nil {
		mod = mod.Where(cols.Status, *in.Status)
	}

	// 创建时间范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, gtime.New(in.CreatedAt[0]), gtime.New(in.CreatedAt[1]))
	}

	// 排序
	mod = mod.Order(cols.Sort + " ASC," + cols.CreatedAt + " DESC")

	// 分页或列表
	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}

	return
}

// TypeDetail 获取字典类型详情
func (s *sSysDict) TypeDetail(ctx context.Context, id string) (res *systemdto.DictTypeDetailModel, err error) {
	var dictType *entity.SysDictType
	err = dao.SysDictType.Ctx(ctx).WherePri(id).Scan(&dictType)
	if err != nil {
		return nil, gerror.Wrap(err, "查询字典类型失败")
	}
	if dictType == nil {
		return nil, gerror.New("字典类型不存在")
	}

	res = &systemdto.DictTypeDetailModel{
		SysDictType: dictType,
	}

	// 统计字典数据数量
	count, _ := dao.SysDictData.Ctx(ctx).
		Where(dao.SysDictData.Columns().TypeCode, dictType.Code).
		Count()
	res.DataCount = count

	return
}

// TypeCreate 创建字典类型
func (s *sSysDict) TypeCreate(ctx context.Context, in *systemdto.DictTypeCreateInp) error {
	// 检查类型编码是否重复
	exists, err := dao.SysDictType.Ctx(ctx).
		Where(dao.SysDictType.Columns().Code, in.Code).
		Exist()
	if err != nil {
		return gerror.Wrap(err, "检查类型编码失败")
	}
	if exists {
		return gerror.New("类型编码已存在")
	}

	// 构建字典类型数据
	dictType := &do.SysDictType{
		Id:     guid.S(),
		Name:   in.Name,
		Code:   in.Code,
		Sort:   in.Sort,
		Status: consts.StatusEnabled,
		Desc:   in.Desc,
	}

	if in.Status != nil {
		dictType.Status = in.Status
	}

	// 插入数据
	_, err = dao.SysDictType.Ctx(ctx).Data(dictType).Insert()
	if err != nil {
		return gerror.Wrap(err, "创建字典类型失败")
	}

	return nil
}

// TypeUpdate 更新字典类型
func (s *sSysDict) TypeUpdate(ctx context.Context, in *systemdto.DictTypeUpdateInp) error {
	// 检查字典类型是否存在
	var oldType *entity.SysDictType
	err := dao.SysDictType.Ctx(ctx).WherePri(in.Id).Scan(&oldType)
	if err != nil {
		return gerror.Wrap(err, "检查字典类型失败")
	}
	if oldType == nil {
		return gerror.New("字典类型不存在")
	}

	return dao.SysDictType.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 检查类型编码是否重复
		if in.Code != nil && *in.Code != oldType.Code {
			exists, err := dao.SysDictType.Ctx(ctx).
				Where(dao.SysDictType.Columns().Code, *in.Code).
				WhereNot(dao.SysDictType.Columns().Id, in.Id).
				Exist()
			if err != nil {
				return gerror.Wrap(err, "检查类型编码失败")
			}
			if exists {
				return gerror.New("类型编码已存在")
			}

			// 如果修改了类型编码，需要同步更新字典数据表中的 type_code
			_, err = dao.SysDictData.Ctx(ctx).TX(tx).
				Data(dao.SysDictData.Columns().TypeCode, *in.Code).
				Where(dao.SysDictData.Columns().TypeCode, oldType.Code).
				Update()
			if err != nil {
				return gerror.Wrap(err, "同步字典数据类型编码失败")
			}

			// 清除缓存
			s.clearCache(ctx, oldType.Code)
		}

		// 更新字典类型
		_, err := dao.SysDictType.Ctx(ctx).TX(tx).Data(in).WherePri(in.Id).OmitNil().Update()
		if err != nil {
			return err
		}

		// 清除缓存
		if in.Code != nil {
			s.clearCache(ctx, *in.Code)
		} else {
			s.clearCache(ctx, oldType.Code)
		}

		return nil
	})
}

// TypeDelete 删除字典类型
func (s *sSysDict) TypeDelete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return gerror.New("请选择要删除的字典类型")
	}

	return dao.SysDictType.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, id := range ids {
			// 获取字典类型信息
			var dictType *entity.SysDictType
			err := dao.SysDictType.Ctx(ctx).WherePri(id).Scan(&dictType)
			if err != nil {
				return gerror.Wrap(err, "查询字典类型失败")
			}
			if dictType == nil {
				continue
			}

			// 检查是否有字典数据
			hasData, err := dao.SysDictData.Ctx(ctx).
				Where(dao.SysDictData.Columns().TypeCode, dictType.Code).
				Exist()
			if err != nil {
				return gerror.Wrap(err, "检查字典数据失败")
			}
			if hasData {
				return gerror.Newf("字典类型[%s]下存在字典数据，无法删除", dictType.Name)
			}

			// 删除字典类型
			_, err = dao.SysDictType.Ctx(ctx).TX(tx).WherePri(id).Delete()
			if err != nil {
				return gerror.Wrap(err, "删除字典类型失败")
			}

			// 清除缓存
			s.clearCache(ctx, dictType.Code)
		}
		return nil
	})
}

// TypeStatus 更新字典类型状态
func (s *sSysDict) TypeStatus(ctx context.Context, in *systemdto.DictTypeStatusInp) error {
	// 获取字典类型编码
	var dictType *entity.SysDictType
	err := dao.SysDictType.Ctx(ctx).Fields(dao.SysDictType.Columns().Code).WherePri(in.Id).Scan(&dictType)
	if err != nil {
		return err
	}

	_, err = dao.SysDictType.Ctx(ctx).
		Data(dao.SysDictType.Columns().Status, in.Status).
		WherePri(in.Id).
		Update()

	if err == nil && dictType != nil {
		s.clearCache(ctx, dictType.Code)
	}

	return err
}

// ========== 字典数据 ==========

// DataListOrPage 获取字典数据列表或分页
func (s *sSysDict) DataListOrPage(ctx context.Context, in *systemdto.DictDataQueryInp) (list []*entity.SysDictData, totalCount int, err error) {
	mod := dao.SysDictData.Ctx(ctx)
	cols := dao.SysDictData.Columns()

	// 类型编码（必填）
	if in.TypeCode != "" {
		mod = mod.Where(cols.TypeCode, in.TypeCode)
	}

	// 关键字搜索
	if in.Keyword != "" {
		mod = mod.WhereOrLike(cols.Label, iorm.Like(in.Keyword)).
			WhereOrLike(cols.Value, iorm.Like(in.Keyword))
	}

	// 标签
	if in.Label != "" {
		mod = mod.WhereLike(cols.Label, iorm.Like(in.Label))
	}

	// 值
	if in.Value != "" {
		mod = mod.WhereLike(cols.Value, iorm.Like(in.Value))
	}

	// 是否默认
	if in.IsDefault != nil {
		mod = mod.Where(cols.IsDefault, *in.IsDefault)
	}

	// 状态
	if in.Status != nil {
		mod = mod.Where(cols.Status, *in.Status)
	}

	// 创建时间范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, gtime.New(in.CreatedAt[0]), gtime.New(in.CreatedAt[1]))
	}

	// 排序
	mod = mod.Order(cols.Sort + " ASC," + cols.CreatedAt + " DESC")

	// 分页或列表
	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}

	return
}

// DataDetail 获取字典数据详情
func (s *sSysDict) DataDetail(ctx context.Context, id string) (res *systemdto.DictDataDetailModel, err error) {
	var dictData *entity.SysDictData
	err = dao.SysDictData.Ctx(ctx).WherePri(id).Scan(&dictData)
	if err != nil {
		return nil, gerror.Wrap(err, "查询字典数据失败")
	}
	if dictData == nil {
		return nil, gerror.New("字典数据不存在")
	}

	res = &systemdto.DictDataDetailModel{
		SysDictData: dictData,
	}

	// 获取字典类型名称
	var dictType *entity.SysDictType
	err = dao.SysDictType.Ctx(ctx).
		Fields(dao.SysDictType.Columns().Name).
		Where(dao.SysDictType.Columns().Code, dictData.TypeCode).
		Scan(&dictType)
	if err == nil && dictType != nil {
		res.TypeName = dictType.Name
	}

	return
}

// DataCreate 创建字典数据
func (s *sSysDict) DataCreate(ctx context.Context, in *systemdto.DictDataCreateInp) error {
	// 检查字典类型是否存在
	exists, err := dao.SysDictType.Ctx(ctx).
		Where(dao.SysDictType.Columns().Code, in.TypeCode).
		Exist()
	if err != nil {
		return gerror.Wrap(err, "检查字典类型失败")
	}
	if !exists {
		return gerror.New("字典类型不存在")
	}

	// 检查字典值是否重复（同一类型下）
	exists, err = dao.SysDictData.Ctx(ctx).
		Where(dao.SysDictData.Columns().TypeCode, in.TypeCode).
		Where(dao.SysDictData.Columns().Value, in.Value).
		Exist()
	if err != nil {
		return gerror.Wrap(err, "检查字典值失败")
	}
	if exists {
		return gerror.New("同一字典类型下已存在相同的字典值")
	}

	// 构建字典数据
	dictData := &do.SysDictData{
		Id:        guid.S(),
		TypeCode:  in.TypeCode,
		Label:     in.Label,
		Value:     in.Value,
		ValueType: in.ValueType,
		ListClass: in.ListClass,
		IsDefault: in.IsDefault,
		Sort:      in.Sort,
		Status:    consts.StatusEnabled,
		Desc:      in.Desc,
	}

	if in.Status != nil {
		dictData.Status = in.Status
	}

	// 插入数据
	_, err = dao.SysDictData.Ctx(ctx).Data(dictData).Insert()
	if err != nil {
		return gerror.Wrap(err, "创建字典数据失败")
	}

	// 清除缓存
	s.clearCache(ctx, in.TypeCode)

	return nil
}

// DataUpdate 更新字典数据
func (s *sSysDict) DataUpdate(ctx context.Context, in *systemdto.DictDataUpdateInp) error {
	// 检查字典数据是否存在
	var oldData *entity.SysDictData
	err := dao.SysDictData.Ctx(ctx).WherePri(in.Id).Scan(&oldData)
	if err != nil {
		return gerror.Wrap(err, "检查字典数据失败")
	}
	if oldData == nil {
		return gerror.New("字典数据不存在")
	}

	// 检查字典值是否重复
	if in.Value != nil {
		typeCode := oldData.TypeCode
		if in.TypeCode != nil {
			typeCode = *in.TypeCode
		}

		exists, err := dao.SysDictData.Ctx(ctx).
			Where(dao.SysDictData.Columns().TypeCode, typeCode).
			Where(dao.SysDictData.Columns().Value, *in.Value).
			WhereNot(dao.SysDictData.Columns().Id, in.Id).
			Exist()
		if err != nil {
			return gerror.Wrap(err, "检查字典值失败")
		}
		if exists {
			return gerror.New("同一字典类型下已存在相同的字典值")
		}
	}

	// 更新字典数据
	_, err = dao.SysDictData.Ctx(ctx).Data(in).WherePri(in.Id).OmitNil().Update()
	if err != nil {
		return err
	}

	// 清除缓存
	if in.TypeCode != nil {
		s.clearCache(ctx, *in.TypeCode)
	}
	s.clearCache(ctx, oldData.TypeCode)

	return nil
}

// DataDelete 删除字典数据
func (s *sSysDict) DataDelete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return gerror.New("请选择要删除的字典数据")
	}

	// 获取要删除的字典数据的类型编码（用于清除缓存）
	var dictDataList []*entity.SysDictData
	err := dao.SysDictData.Ctx(ctx).
		Fields(dao.SysDictData.Columns().TypeCode).
		WhereIn(dao.SysDictData.Columns().Id, ids).
		Scan(&dictDataList)
	if err != nil {
		return gerror.Wrap(err, "查询字典数据失败")
	}

	// 删除字典数据
	_, err = dao.SysDictData.Ctx(ctx).WhereIn(dao.SysDictData.Columns().Id, ids).Delete()
	if err != nil {
		return gerror.Wrap(err, "删除字典数据失败")
	}

	// 清除缓存
	for _, data := range dictDataList {
		s.clearCache(ctx, data.TypeCode)
	}

	return nil
}

// DataStatus 更新字典数据状态
func (s *sSysDict) DataStatus(ctx context.Context, in *systemdto.DictDataStatusInp) error {
	// 获取字典数据的类型编码
	var dictData *entity.SysDictData
	err := dao.SysDictData.Ctx(ctx).Fields(dao.SysDictData.Columns().TypeCode).WherePri(in.Id).Scan(&dictData)
	if err != nil {
		return err
	}

	_, err = dao.SysDictData.Ctx(ctx).
		Data(dao.SysDictData.Columns().Status, in.Status).
		WherePri(in.Id).
		Update()

	if err == nil && dictData != nil {
		s.clearCache(ctx, dictData.TypeCode)
	}

	return err
}

// GetDataByTypeCode 根据类型编码获取字典数据（带缓存）
func (s *sSysDict) GetDataByTypeCode(ctx context.Context, typeCode string) ([]*systemdto.DictDataModel, error) {
	// 尝试从缓存获取
	cacheKey := s.getCacheKey(typeCode)
	cacheValue, err := s.cache.Get(ctx, cacheKey)
	if err == nil && !cacheValue.IsNil() {
		var result []*systemdto.DictDataModel
		if err := cacheValue.Scan(&result); err == nil {
			return result, nil
		}
	}

	// 从数据库查询
	var dictDataList []*entity.SysDictData
	err = dao.SysDictData.Ctx(ctx).
		Where(dao.SysDictData.Columns().TypeCode, typeCode).
		Where(dao.SysDictData.Columns().Status, consts.StatusEnabled).
		Order(dao.SysDictData.Columns().Sort + " ASC").
		Scan(&dictDataList)
	if err != nil {
		return nil, gerror.Wrap(err, "查询字典数据失败")
	}

	// 转换为输出模型
	result := make([]*systemdto.DictDataModel, 0, len(dictDataList))
	for _, data := range dictDataList {
		// 根据值类型转换值
		var value any = data.Value
		if data.ValueType != "" {
			value = s.convertValue(data.Value, data.ValueType)
		}

		result = append(result, &systemdto.DictDataModel{
			Label:     data.Label,
			Value:     value,
			ListClass: data.ListClass,
			IsDefault: data.IsDefault,
		})
	}

	// 写入缓存（缓存1小时）
	err = s.cache.Set(ctx, cacheKey, result, time.Hour)
	if err != nil {
		g.Log().Warning(ctx, "写入字典缓存失败:", err)
	}

	return result, nil
}

// convertValue 根据值类型转换值
func (s *sSysDict) convertValue(value string, valueType string) any {
	switch valueType {
	case "int":
		return gconv.Int(value)
	case "uint":
		return gconv.Uint(value)
	case "bool":
		return gconv.Bool(value)
	case "datetime":
		return gconv.Time(value)
	case "date":
		return gconv.Time(value)
	default:
		return value
	}
}

// getCacheKey 获取缓存键
func (s *sSysDict) getCacheKey(typeCode string) string {
	return "dict:data:" + typeCode
}

// clearCache 清除缓存
func (s *sSysDict) clearCache(ctx context.Context, typeCode string) {
	cacheKey := s.getCacheKey(typeCode)
	_, err := s.cache.Remove(ctx, cacheKey)
	if err != nil {
		g.Log().Warning(ctx, "清除字典缓存失败:", err)
	}
}
