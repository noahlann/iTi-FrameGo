package permission

import (
	"context"
	"fmt"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/authorizer"
	"iTi-FrameGo/internal/library/routemeta"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
)

// ResourceInfo 资源信息
type ResourceInfo struct {
	Code     string `json:"code"`     // 权限码
	Module   string `json:"module"`   // 模块
	Resource string `json:"resource"` // 资源
	Action   string `json:"action"`   // 操作
	MatchType string `json:"matchType"` // 匹配类型
	Path     string `json:"path"`     // 路由路径
	Method   string `json:"method"`   // HTTP方法
	Summary  string `json:"summary"`  // 接口描述
	Tags     string `json:"tags"`     // 标签
	Source   string `json:"source"`   // 来源：api-接口自动收集，manual-手动维护
}

// Collector 权限收集器
type Collector struct{}

var collector = &Collector{}

// GetCollector 获取权限收集器
func GetCollector() *Collector {
	return collector
}

// CollectAndSave 收集权限码并保存到数据库。
func (c *Collector) CollectAndSave(ctx context.Context) error {
	resources, err := c.collectFromRoutes(ctx)
	if err != nil {
		return err
	}

	if len(resources) == 0 {
		g.Log().Warning(ctx, "未收集到任何权限码")
		return nil
	}

	return c.saveToDatabase(ctx, resources)
}

// collectFromRoutes 从路由元数据缓存中收集权限码。
func (c *Collector) collectFromRoutes(ctx context.Context) ([]ResourceInfo, error) {
	var resources []ResourceInfo

	if err := routemeta.MustBuilt(); err != nil {
		return nil, err
	}

	allRoutes := routemeta.List()
	if len(allRoutes) == 0 {
		g.Log().Warning(ctx, "路由元数据缓存为空，无法收集权限码")
		return resources, nil
	}

	for _, route := range allRoutes {
		if route == nil || route.Handler == nil || route.Handler.Router == nil {
			continue
		}
		if route.Permission == "" {
			continue
		}

		normalizedCode := authorizer.NormalizePermissionCode(route.Permission)
		module, resource, action := parsePermissionCode(normalizedCode)
		resources = append(resources, ResourceInfo{
			Code:     normalizedCode,
			Module:   module,
			Resource: resource,
			Action:   action,
			MatchType: consts.ResourceMatchTypeAPI,
			Path:     route.Handler.Router.Uri,
			Method:   route.Handler.Router.Method,
			Summary:  route.Summary,
			Tags:     route.Tags,
			Source:   consts.ResourceSourceRoute,
		})
	}

	g.Log().Infof(ctx, "从路由收集到 %d 个权限码", len(resources))
	return resources, nil
}

func parsePermissionCode(permissionCode string) (module, resource, action string) {
	return authorizer.SplitPermissionCode(permissionCode)
}

// saveToDatabase 保存权限码到数据库
// 注意：此方法只处理 source = 'api' 的接口资源，不影响手动维护的资源
func (c *Collector) saveToDatabase(ctx context.Context, resources []ResourceInfo) error {
	now := gtime.Now()

	var existingResources []entity.SysResources
	err := dao.SysResources.Ctx(ctx).
		WhereIn(dao.SysResources.Columns().Source, []string{consts.ResourceSourceRoute, "api"}).
		Fields(
			dao.SysResources.Columns().Id,
			dao.SysResources.Columns().Path,
			dao.SysResources.Columns().Method,
		).
		Scan(&existingResources)
	if err != nil {
		return fmt.Errorf("查询现有资源失败: %v", err)
	}

	existingResourceMap := make(map[string]string)
	for _, res := range existingResources {
		key := routemeta.Key(res.Method, res.Path)
		existingResourceMap[key] = res.Id
	}

	var insertData []do.SysResources
	var updateData []struct {
		Id   string
		Data do.SysResources
	}

	for _, res := range resources {
		resourceKey := routemeta.Key(res.Method, res.Path)
		resourceDo := do.SysResources{
			Code:      res.Code,
			Module:    res.Module,
			Resource:  res.Resource,
			Action:    res.Action,
			MatchType: res.MatchType,
			Path:      res.Path,
			Method:    res.Method,
			Summary:   res.Summary,
			Tags:      res.Tags,
			Source:    consts.ResourceSourceRoute,
			Status:    1,
			UpdatedAt: now,
		}

		if existingId, exists := existingResourceMap[resourceKey]; exists {
			updateData = append(updateData, struct {
				Id   string
				Data do.SysResources
			}{Id: existingId, Data: resourceDo})
		} else {
			resourceDo.Id = grand.S(32)
			resourceDo.CreatedAt = now
			insertData = append(insertData, resourceDo)
		}
	}

	if len(insertData) > 0 {
		_, err = dao.SysResources.Ctx(ctx).Data(insertData).Insert()
		if err != nil {
			return fmt.Errorf("批量插入资源失败: %v", err)
		}
		g.Log().Infof(ctx, "新增 %d 个接口资源", len(insertData))
	}

	if len(updateData) > 0 {
		for _, item := range updateData {
			_, err = dao.SysResources.Ctx(ctx).
				Where(dao.SysResources.Columns().Id, item.Id).
				Data(item.Data).
				Update()
			if err != nil {
				g.Log().Errorf(ctx, "更新资源失败 [%s]: %v", item.Id, err)
			}
		}
		g.Log().Infof(ctx, "更新 %d 个接口资源", len(updateData))
	}

	currentResourceKeys := make(map[string]bool)
	for _, res := range resources {
		key := routemeta.Key(res.Method, res.Path)
		currentResourceKeys[key] = true
	}

	var deletedIds []string
	for key, id := range existingResourceMap {
		if !currentResourceKeys[key] {
			deletedIds = append(deletedIds, id)
		}
	}

	if len(deletedIds) > 0 {
		_, err = dao.SysResources.Ctx(ctx).
			WhereIn(dao.SysResources.Columns().Id, deletedIds).
			Data(do.SysResources{Status: 0, UpdatedAt: now}).
			Update()
		if err != nil {
			g.Log().Errorf(ctx, "标记删除资源失败: %v", err)
		} else {
			g.Log().Infof(ctx, "标记删除 %d 个已废弃的接口资源", len(deletedIds))
		}
	}

	return nil
}

// GetResourcesByModule 按模块获取资源列表
func (c *Collector) GetResourcesByModule(ctx context.Context) (map[string][]ResourceInfo, error) {
	var list []entity.SysResources
	err := dao.SysResources.Ctx(ctx).
		Where(dao.SysResources.Columns().Status, 1).
		OrderAsc(dao.SysResources.Columns().Module).
		OrderAsc(dao.SysResources.Columns().Resource).
		OrderAsc(dao.SysResources.Columns().Action).
		Scan(&list)
	if err != nil {
		return nil, err
	}

	result := make(map[string][]ResourceInfo)
	for _, item := range list {
		module := item.Module
		if module == "" {
			module = "other"
		}
		if result[module] == nil {
			result[module] = []ResourceInfo{}
		}
		result[module] = append(result[module], ResourceInfo{
			Code:     item.Code,
			Module:   item.Module,
			Resource: item.Resource,
			Action:   item.Action,
			Path:     item.Path,
			Method:   item.Method,
			Summary:  item.Summary,
			Tags:     item.Tags,
			Source:   item.Source,
		})
	}

	return result, nil
}
