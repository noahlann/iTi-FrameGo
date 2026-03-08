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

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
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
		mod = mod.Where(cols.Source, in.Source)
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

	return
}

// Detail 获取资源详情
func (s *sSysResource) Detail(ctx context.Context, id string) (res *systemdto.ResourceDetailModel, err error) {
	var resource *entity.SysResources
	err = dao.SysResources.Ctx(ctx).WherePri(id).Scan(&resource)
	if err != nil {
		return nil, gerror.Wrap(err, "查询资源失败")
	}
	if resource == nil {
		return nil, gerror.New("资源不存在")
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
	// 检查权限码是否重复
	exists, err := dao.SysResources.Ctx(ctx).
		Where(dao.SysResources.Columns().Code, in.Code).
		Exist()
	if err != nil {
		return gerror.Wrap(err, "检查权限码失败")
	}
	if exists {
		return gerror.New("权限码已存在")
	}

	// 构建资源数据
	resource := &do.SysResources{
		Id:       guid.S(),
		Code:     in.Code,
		Module:   in.Module,
		Resource: in.Resource,
		Action:   in.Action,
		Path:     in.Path,
		Method:   in.Method,
		Summary:  in.Summary,
		Tags:     in.Tags,
		Status:   consts.StatusEnabled,
		Source:   "manual", // 手动创建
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
		return gerror.Wrap(err, "创建资源失败")
	}

	return nil
}

// Update 更新资源
func (s *sSysResource) Update(ctx context.Context, in *systemdto.ResourceUpdateInp) error {
	// 检查资源是否存在
	var oldResource *entity.SysResources
	err := dao.SysResources.Ctx(ctx).WherePri(in.Id).Scan(&oldResource)
	if err != nil {
		return gerror.Wrap(err, "检查资源失败")
	}
	if oldResource == nil {
		return gerror.New("资源不存在")
	}

	return dao.SysResources.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 检查权限码是否重复
		if in.Code != nil && *in.Code != oldResource.Code {
			exists, err := dao.SysResources.Ctx(ctx).
				Where(dao.SysResources.Columns().Code, *in.Code).
				WhereNot(dao.SysResources.Columns().Id, in.Id).
				Exist()
			if err != nil {
				return gerror.Wrap(err, "检查权限码失败")
			}
			if exists {
				return gerror.New("权限码已存在")
			}

			// 如果修改了权限码，需要同步更新角色资源关联表
			_, err = dao.SysRoleResource.Ctx(ctx).TX(tx).
				Data(dao.SysRoleResource.Columns().ResourceCode, *in.Code).
				Where(dao.SysRoleResource.Columns().ResourceCode, oldResource.Code).
				Update()
			if err != nil {
				return gerror.Wrap(err, "同步角色资源关联失败")
			}
		}

		// 更新资源
		_, err := dao.SysResources.Ctx(ctx).TX(tx).Data(in).WherePri(in.Id).OmitNil().Update()
		return err
	})
}

// Delete 删除资源
func (s *sSysResource) Delete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return gerror.New("请选择要删除的资源")
	}

	return dao.SysResources.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 获取要删除的资源的权限码
		var resources []*entity.SysResources
		err := dao.SysResources.Ctx(ctx).
			Fields(dao.SysResources.Columns().Code).
			WhereIn(dao.SysResources.Columns().Id, ids).
			Scan(&resources)
		if err != nil {
			return gerror.Wrap(err, "查询资源失败")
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
				return gerror.Wrap(err, "删除角色资源关联失败")
			}
		}

		// 删除资源
		_, err = dao.SysResources.Ctx(ctx).TX(tx).WhereIn(dao.SysResources.Columns().Id, ids).Delete()
		if err != nil {
			return gerror.Wrap(err, "删除资源失败")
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
	return err
}

// Sync 同步资源（从路由自动收集）
func (s *sSysResource) Sync(ctx context.Context, in *systemdto.ResourceSyncInp) (addedCount, updateCount int, err error) {
	// TODO: 实现从路由自动收集资源的逻辑
	// 这里需要遍历 GoFrame 的路由表，提取所有带有 perm 标签的接口
	// 然后与数据库中的资源进行对比，新增或更新

	// 示例实现框架：
	// 1. 获取所有路由信息（需要访问 ghttp.Server 的路由表）
	// 2. 解析路由的 Meta 信息，提取 perm 标签
	// 3. 构建资源列表
	// 4. 与数据库对比，执行新增或更新操作

	return 0, 0, gerror.New("资源同步功能待实现")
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
		return nil, gerror.Wrap(err, "查询资源失败")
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
	mod := dao.SysResources.Ctx(ctx).Where(dao.SysResources.Columns().Code, in.Code)

	// 如果是编辑，排除自己
	if in.Id != "" {
		mod = mod.WhereNot(dao.SysResources.Columns().Id, in.Id)
	}

	exists, err := mod.Exist()
	if err != nil {
		return gerror.Wrap(err, "检查权限码失败")
	}
	if exists {
		return gerror.New("权限码已存在")
	}

	return nil
}
