package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/types"

	"github.com/gogf/gf/v2/container/gmap"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysUserAttribute struct{}

func NewSysUserAttribute() *sSysUserAttribute {
	return &sSysUserAttribute{}
}

func init() {
	service.RegisterSysUserAttribute(NewSysUserAttribute())
}

// ListOrPage 获取用户属性列表或分页（按分组查询）
func (s *sSysUserAttribute) ListOrPage(ctx context.Context, in *systemdto.UserAttributeQueryInp) (list []*entity.SysUserAttribute, totalCount int, err error) {
	var (
		m    = dao.SysUserAttribute.Ctx(ctx)
		cols = dao.SysUserAttribute.Columns()
	)

	// 条件过滤 - 使用 OmitEmptyWhere 和 OmitNilWhere 自动过滤空值
	m = m.Where(cols.UserId, in.UserId).
		Where(cols.AttrGroup, in.AttrGroup).
		Where(cols.AttrKey, in.AttrKey).
		OmitEmptyWhere().
		OmitNilWhere()

	// 排序
	m = m.Order(cols.Sort + " ASC," + cols.CreatedAt + " DESC")

	// 是否分页
	if in.Pagination() {
		err = m.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = m.Scan(&list)
	}

	if err != nil {
		return nil, 0, gerror.WrapCode(consts.ErrDB, err, "查询用户属性列表失败")
	}

	return
}

// Create 创建用户属性
func (s *sSysUserAttribute) Create(ctx context.Context, in *systemdto.UserAttributeCreateInp) error {
	// 检查是否已存在相同的 userId + attrGroup + attrKey
	exists, err := dao.SysUserAttribute.Ctx(ctx).
		Where(dao.SysUserAttribute.Columns().UserId, in.UserId).
		Where(dao.SysUserAttribute.Columns().AttrGroup, in.AttrGroup).
		Where(dao.SysUserAttribute.Columns().AttrKey, in.AttrKey).
		Exist()
	if err != nil {
		return gerror.WrapCode(consts.ErrDB, err, "检查用户属性失败")
	}
	if exists {
		return gerror.NewCode(consts.ErrUserAttributeExists)
	}

	// 设置默认值
	if in.AttrType == "" {
		in.AttrType = consts.TypeString
	}

	var attrDo *do.SysUserAttribute
	if err = gconv.Struct(in, &attrDo); err != nil {
		return gerror.Wrap(err, "数据转换失败")
	}
	attrDo.Id = guid.S()

	_, err = dao.SysUserAttribute.Ctx(ctx).Data(attrDo).OmitNilData().Insert()
	if err != nil {
		return gerror.WrapCode(consts.ErrDB, err, "创建用户属性失败")
	}
	return nil
}

// Update 更新用户属性
func (s *sSysUserAttribute) Update(ctx context.Context, in *systemdto.UserAttributeUpdateInp) error {
	// 检查属性是否存在
	exists, err := dao.SysUserAttribute.Ctx(ctx).Where(dao.SysUserAttribute.Columns().Id, in.Id).Exist()
	if err != nil {
		return gerror.WrapCode(consts.ErrDB, err, "检查用户属性失败")
	}
	if !exists {
		return gerror.NewCode(consts.ErrUserAttributeNotFound)
	}

	var attrDo *do.SysUserAttribute
	if err = gconv.Struct(in, &attrDo); err != nil {
		return gerror.Wrap(err, "数据转换失败")
	}

	_, err = dao.SysUserAttribute.Ctx(ctx).
		Data(attrDo).
		Where(dao.SysUserAttribute.Columns().Id, in.Id).
		OmitNil().
		Update()
	if err != nil {
		return gerror.WrapCode(consts.ErrDB, err, "更新用户属性失败")
	}
	return nil
}

// Delete 删除用户属性
func (s *sSysUserAttribute) Delete(ctx context.Context, in *basedto.IdsInp) error {
	_, err := dao.SysUserAttribute.Ctx(ctx).
		WhereIn(dao.SysUserAttribute.Columns().Id, in.Ids).
		Delete()
	if err != nil {
		return gerror.WrapCode(consts.ErrDB, err, "删除用户属性失败")
	}
	return nil
}

// GetUserAttributes 获取用户的所有属性（返回Map结构，支持类型转换）
func (s *sSysUserAttribute) GetUserAttributes(ctx context.Context, userId string) (*gmap.Map, error) {
	var list []*entity.SysUserAttribute
	err := dao.SysUserAttribute.Ctx(ctx).
		Where(dao.SysUserAttribute.Columns().UserId, userId).
		Order(dao.SysUserAttribute.Columns().Sort + " ASC").
		Scan(&list)
	if err != nil {
		return nil, gerror.WrapCode(consts.ErrDB, err, "查询用户属性失败")
	}

	// 构建嵌套Map结构: {group: {key: value}}
	// value 根据 attr_type 进行类型转换
	result := gmap.New(true)
	for _, attr := range list {
		var groupMap *gmap.Map
		groupVal := result.Get(attr.AttrGroup)
		if groupVal == nil {
			groupMap = gmap.New(true)
			result.Set(attr.AttrGroup, groupMap)
		} else {
			groupMap = groupVal.(*gmap.Map)
		}

		convertedValue := types.Convert(attr.AttrValue, attr.AttrType)
		groupMap.Set(attr.AttrKey, convertedValue)
	}

	return result, nil
}

// GetUserAttributesByGroup 获取用户指定分组的属性（返回 gmap，支持类型转换）
func (s *sSysUserAttribute) GetUserAttributesByGroup(ctx context.Context, userId string, attrGroup string) (*gmap.Map, error) {
	var list []*entity.SysUserAttribute
	err := dao.SysUserAttribute.Ctx(ctx).
		Where(dao.SysUserAttribute.Columns().UserId, userId).
		Where(dao.SysUserAttribute.Columns().AttrGroup, attrGroup).
		Order(dao.SysUserAttribute.Columns().Sort + " ASC").
		Scan(&list)
	if err != nil {
		return nil, gerror.WrapCode(consts.ErrDB, err, "查询用户属性失败")
	}

	// 使用 gmap 存储，value 根据 attr_type 进行类型转换
	result := gmap.New(true)
	for _, attr := range list {
		convertedValue := types.Convert(attr.AttrValue, attr.AttrType)
		result.Set(attr.AttrKey, convertedValue)
	}

	return result, nil
}

// GetUserAttributeGroups 获取用户的所有属性分组
func (s *sSysUserAttribute) GetUserAttributeGroups(ctx context.Context, userId string) ([]string, error) {
	groups, err := dao.SysUserAttribute.Ctx(ctx).
		Fields(dao.SysUserAttribute.Columns().AttrGroup).
		Where(dao.SysUserAttribute.Columns().UserId, userId).
		Distinct().
		Array()
	if err != nil {
		return nil, gerror.WrapCode(consts.ErrDB, err, "查询用户属性分组失败")
	}

	return gconv.Strings(groups), nil
}

// BatchSet 批量设置用户属性（支持单个或多个分组）
func (s *sSysUserAttribute) BatchSet(ctx context.Context, in *systemdto.UserAttributeBatchSetInp) error {
	return dao.SysUserAttribute.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for group, attrs := range in.Attributes {
			for key, attrData := range attrs {
				// 检查是否已存在
				var existingAttr *entity.SysUserAttribute
				err := dao.SysUserAttribute.Ctx(ctx).TX(tx).
					Where(dao.SysUserAttribute.Columns().UserId, in.UserId).
					Where(dao.SysUserAttribute.Columns().AttrGroup, group).
					Where(dao.SysUserAttribute.Columns().AttrKey, key).
					Scan(&existingAttr)
				if err != nil {
					return gerror.WrapCode(consts.ErrDB, err, "检查用户属性失败")
				}

				// 准备数据
				attrValue := gconv.String(attrData)
				attrType := types.Detect(attrData)

				if existingAttr != nil {
					// 更新
					_, err = dao.SysUserAttribute.Ctx(ctx).TX(tx).
						Data(do.SysUserAttribute{
							AttrValue: attrValue,
							AttrType:  attrType,
						}).
						Where(dao.SysUserAttribute.Columns().Id, existingAttr.Id).
						Update()
					if err != nil {
						return gerror.WrapCode(consts.ErrDB, err, "更新用户属性失败")
					}
				} else {
					// 插入
					_, err = dao.SysUserAttribute.Ctx(ctx).TX(tx).
						Data(do.SysUserAttribute{
							Id:        guid.S(),
							UserId:    in.UserId,
							AttrGroup: group,
							AttrKey:   key,
							AttrValue: attrValue,
							AttrType:  attrType,
						}).
						Insert()
					if err != nil {
						return gerror.WrapCode(consts.ErrDB, err, "创建用户属性失败")
					}
				}
			}
		}
		return nil
	})
}

// DeleteByUser 删除用户的所有属性
func (s *sSysUserAttribute) DeleteByUser(ctx context.Context, userId string) error {
	_, err := dao.SysUserAttribute.Ctx(ctx).
		Where(dao.SysUserAttribute.Columns().UserId, userId).
		Delete()
	if err != nil {
		return gerror.WrapCode(consts.ErrDB, err, "删除用户属性失败")
	}
	return nil
}

// DeleteByUserAndGroup 删除用户指定分组的所有属性
func (s *sSysUserAttribute) DeleteByUserAndGroup(ctx context.Context, userId string, attrGroup string) error {
	_, err := dao.SysUserAttribute.Ctx(ctx).
		Where(dao.SysUserAttribute.Columns().UserId, userId).
		Where(dao.SysUserAttribute.Columns().AttrGroup, attrGroup).
		Delete()
	if err != nil {
		return gerror.WrapCode(consts.ErrDB, err, "删除用户属性失败")
	}
	return nil
}
