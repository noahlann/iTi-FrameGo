package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/authorizer"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysResource struct{}

func NewSysResource() *sSysResource {
	return &sSysResource{}
}

func init() {
	service.RegisterSysResource(NewSysResource())
}

// ListOrPage 获取资源列表或分页
func (s *sSysResource) ListOrPage(ctx context.Context, in *systemdto.ResourceQueryInp) (list []*entity.SysResources, totalCount int, err error) {
	mod := dao.SysResources.Ctx(ctx)
	cols := dao.SysResources.Columns()

	// 关键字搜索
	if in.Keyword != "" {
		mod = mod.WhereOrLike(cols.Code, iorm.Like(in.Keyword)).
			WhereOrLike(cols.Path, iorm.Like(in.Keyword)).
			WhereOrLike(cols.Summary, iorm.Like(in.Keyword))
	}

	// 权限码
	if in.Code != "" {
		mod = mod.WhereLike(cols.Code, iorm.Like(in.Code))
	}

	// 模块名称
	if in.Module != "" {
		mod = mod.Where(cols.Module, in.Module)
	}

	// 资源名称
	if in.Resource != "" {
		mod = mod.Where(cols.Resource, in.Resource)
	}

	// 操作名称
	if in.Action != "" {
		mod = mod.Where(cols.Action, in.Action)
	}

	// 匹配类型
	if in.MatchType != "" {
		mod = mod.Where(cols.MatchType, in.MatchType)
	}

	// 路由路径
	if in.Path != "" {
		mod = mod.WhereLike(cols.Path, iorm.Like(in.Path))
	}

	// HTTP方法
	if in.Method != "" {
		mod = mod.Where(cols.Method, in.Method)
	}

	// 来源
	if in.Source != "" {
		if in.Source == consts.ResourceSourceRoute {
			mod = mod.WhereIn(cols.Source, []string{consts.ResourceSourceRoute, "api"})
		} else {
			mod = mod.Where(cols.Source, in.Source)
		}
	}

	// 标签
	if in.Tags != "" {
		mod = mod.WhereLike(cols.Tags, iorm.Like(in.Tags))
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
	mod = mod.Order(cols.Module + " ASC," + cols.Resource + " ASC," + cols.Action + " ASC")

	// 分页或列表
	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}
	if err != nil {
		return nil, 0, errs.Wrap(ierrs.ErrSysResourceQueryFailed, err)
	}

	return
}

// Detail 获取资源详情
func (s *sSysResource) Detail(ctx context.Context, id string) (res *systemdto.ResourceDetailModel, err error) {
	var resource *entity.SysResources
	err = dao.SysResources.Ctx(ctx).WherePri(id).Scan(&resource)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysResourceQueryFailed, err)
	}
	if resource == nil {
		return nil, errs.New(ierrs.ErrSysResourceNotFound)
	}

	res = &systemdto.ResourceDetailModel{
		SysResources: resource,
	}

	// 统计关联角色数量
	count, _ := dao.SysRoleResource.Ctx(ctx).
		Where(dao.SysRoleResource.Columns().ResourceCode, resource.Code).
		Count()
	res.RoleCount = count

	return
}

// Create 创建资源
func (s *sSysResource) Create(ctx context.Context, in *systemdto.ResourceCreateInp) error {
	normalizedCode := authorizer.NormalizePermissionCode(in.Code)

	// 检查权限码是否重复
	exists, err := dao.SysResources.Ctx(ctx).
		Where(dao.SysResources.Columns().Code, normalizedCode).
		Exist()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysResourceCodeCheckFailed, err)
	}
	if exists {
		return errs.New(ierrs.ErrSysResourceCodeExists)
	}

	// 构建资源数据
	resource := &do.SysResources{
		Id:        guid.S(),
		Code:      normalizedCode,
		Module:    in.Module,
		Resource:  in.Resource,
		Action:    in.Action,
		MatchType: in.MatchType,
		Path:      in.Path,
		Method:    in.Method,
		Summary:   in.Summary,
		Tags:      in.Tags,
		Status:    consts.StatusEnabled,
		Source:    consts.ResourceSourceManual,
	}

	if in.Status != nil {
		resource.Status = in.Status
	}

	if in.Source != "" {
		resource.Source = in.Source
	}

	// 插入数据
	_, err = dao.SysResources.Ctx(ctx).Data(resource).Insert()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysResourceCreateFailed, err)
	}

	return nil
}

// Update 更新资源
func (s *sSysResource) Update(ctx context.Context, in *systemdto.ResourceUpdateInp) error {
	// 检查资源是否存在
	var oldResource *entity.SysResources
	err := dao.SysResources.Ctx(ctx).WherePri(in.Id).Scan(&oldResource)
	if err != nil {
		return errs.Wrap(ierrs.ErrSysResourceCheckFailed, err)
	}
	if oldResource == nil {
		return errs.New(ierrs.ErrSysResourceNotFound)
	}

	return dao.SysResources.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		normalizedCode := oldResource.Code
		if in.Code != nil {
			normalizedCode = authorizer.NormalizePermissionCode(*in.Code)
		}

		// 检查权限码是否重复
		if in.Code != nil && normalizedCode != oldResource.Code {
			exists, err := dao.SysResources.Ctx(ctx).
				Where(dao.SysResources.Columns().Code, normalizedCode).
				WhereNot(dao.SysResources.Columns().Id, in.Id).
				Exist()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysResourceCodeCheckFailed, err)
			}
			if exists {
				return errs.New(ierrs.ErrSysResourceCodeExists)
			}

			// 如果修改了权限码，需要同步更新角色资源关联表
			_, err = dao.SysRoleResource.Ctx(ctx).TX(tx).
				Data(dao.SysRoleResource.Columns().ResourceCode, normalizedCode).
				Where(dao.SysRoleResource.Columns().ResourceCode, oldResource.Code).
				Update()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysResourceRoleRelationSyncFailed, err)
			}
		}

		if in.Code != nil {
			in.Code = &normalizedCode
		}

		// 更新资源
		_, err := dao.SysResources.Ctx(ctx).TX(tx).Data(in).WherePri(in.Id).OmitNil().Update()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysResourceUpdateFailed, err)
		}
		return nil
	})
}

// Delete 删除资源
func (s *sSysResource) Delete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return errs.New(ierrs.ErrSysResourceDeleteSelectionReq)
	}

	return dao.SysResources.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 获取要删除的资源的权限码
		var resources []*entity.SysResources
		err := dao.SysResources.Ctx(ctx).
			Fields(dao.SysResources.Columns().Code).
			WhereIn(dao.SysResources.Columns().Id, ids).
			Scan(&resources)
		if err != nil {
			return errs.Wrap(ierrs.ErrSysResourceQueryFailed, err)
		}

		// 提取权限码列表
		codes := make([]string, 0, len(resources))
		for _, res := range resources {
			codes = append(codes, res.Code)
		}

		// 删除角色资源关联
		if len(codes) > 0 {
			_, err = dao.SysRoleResource.Ctx(ctx).TX(tx).
				WhereIn(dao.SysRoleResource.Columns().ResourceCode, codes).
				Delete()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysResourceRoleRelationDeleteFailed, err)
			}
		}

		// 删除资源
		_, err = dao.SysResources.Ctx(ctx).TX(tx).WhereIn(dao.SysResources.Columns().Id, ids).Delete()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysResourceDeleteFailed, err)
		}

		return nil
	})
}

// Status 更新资源状态
func (s *sSysResource) Status(ctx context.Context, in *systemdto.ResourceStatusInp) error {
	_, err := dao.SysResources.Ctx(ctx).
		Data(dao.SysResources.Columns().Status, in.Status).
		WherePri(in.Id).
		Update()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysResourceStatusUpdateFailed, err)
	}
	return nil
}

// GetResourceGroup 获取资源分组列表
func (s *sSysResource) GetResourceGroup(ctx context.Context) ([]*systemdto.ResourceGroupModel, error) {
	// 查询所有启用的资源
	var resources []*entity.SysResources
	err := dao.SysResources.Ctx(ctx).
		Where(dao.SysResources.Columns().Status, consts.StatusEnabled).
		Order(dao.SysResources.Columns().Module + " ASC," + dao.SysResources.Columns().Resource + " ASC," + dao.SysResources.Columns().Action + " ASC").
		Scan(&resources)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysResourceQueryFailed, err)
	}

	// 按模块分组
	groupMap := make(map[string][]*entity.SysResources)
	for _, res := range resources {
		if _, ok := groupMap[res.Module]; !ok {
			groupMap[res.Module] = make([]*entity.SysResources, 0)
		}
		groupMap[res.Module] = append(groupMap[res.Module], res)
	}

	// 转换为分组模型
	result := make([]*systemdto.ResourceGroupModel, 0, len(groupMap))
	for module, resList := range groupMap {
		result = append(result, &systemdto.ResourceGroupModel{
			Module:    module,
			Resources: resList,
		})
	}

	return result, nil
}

// CheckCode 检查权限码是否重复
func (s *sSysResource) CheckCode(ctx context.Context, in *systemdto.ResourceCheckCodeInp) error {
	mod := dao.SysResources.Ctx(ctx).Where(dao.SysResources.Columns().Code, authorizer.NormalizePermissionCode(in.Code))

	// 如果是编辑，排除自己
	if in.Id != "" {
		mod = mod.WhereNot(dao.SysResources.Columns().Id, in.Id)
	}

	exists, err := mod.Exist()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysResourceCodeCheckFailed, err)
	}
	if exists {
		return errs.New(ierrs.ErrSysResourceCodeExists)
	}

	return nil
}
