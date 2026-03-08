package permission

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/global"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
)

// ResourceInfo 资源信息
type ResourceInfo struct {
	Code     string `json:"code"`     // 权限码
	Module   string `json:"module"`   // 模块
	Resource string `json:"resource"` // 资源
	Action   string `json:"action"`   // 操作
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

// CollectAndSave 收集权限码并保存到数据库
// 在程序启动时调用，需要传入已注册路由的 Server 实例
func (c *Collector) CollectAndSave(ctx context.Context, server *ghttp.Server) error {
	// 从路由中收集权限码
	resources := c.collectFromRoutes(ctx, server)

	if len(resources) == 0 {
		g.Log().Warning(ctx, "未收集到任何权限码")
		return nil
	}

	// 保存到数据库
	return c.saveToDatabase(ctx, resources)
}

// collectFromRoutes 从路由中收集权限码
func (c *Collector) collectFromRoutes(ctx context.Context, server *ghttp.Server) []ResourceInfo {
	var resources []ResourceInfo

	if server == nil {
		g.Log().Error(ctx, "Server实例为空")
		return resources
	}

	// 获取所有路由
	allRoutes := server.GetRoutes()
	if len(allRoutes) == 0 {
		g.Log().Warning(ctx, "路由未注册，无法收集权限码")
		return resources
	}

	// 遍历所有路由
	for _, routeItem := range allRoutes {
		if routeItem.Handler == nil || routeItem.Handler.Router == nil {
			continue
		}

		router := routeItem.Handler.Router

		// 创建HTTPRouter来提取元数据
		httpRouter := &global.HTTPRouter{
			RouterItem: routeItem,
		}

		// 设置路由元数据
		httpRouter = global.SetRouterMeta(httpRouter)

		// 如果路由没有定义权限码，跳过
		if httpRouter.Permission == "" {
			continue
		}

		// 解析权限码：system.user.list（使用点号分隔）
		parts := strings.Split(httpRouter.Permission, ".")
		module := ""
		resource := ""
		action := ""

		if len(parts) >= 1 {
			module = parts[0]
		}
		if len(parts) >= 2 {
			resource = parts[1]
		}
		if len(parts) >= 3 {
			action = strings.Join(parts[2:], ".") // 支持多级 action
		}

		resources = append(resources, ResourceInfo{
			Code:     httpRouter.Permission,
			Module:   module,
			Resource: resource,
			Action:   action,
			Path:     router.Uri,
			Method:   router.Method,
			Summary:  httpRouter.Summary,
			Tags:     httpRouter.Tags,
			Source:   consts.ResourceSourceAPI, // 标记为接口自动收集
		})
	}

	g.Log().Infof(ctx, "从路由收集到 %d 个权限码", len(resources))
	return resources
}

// saveToDatabase 保存权限码到数据库
// 注意：此方法只处理 source = 'api' 的接口资源，不影响手动维护的资源
func (c *Collector) saveToDatabase(ctx context.Context, resources []ResourceInfo) error {
	now := gtime.Now()

	// 只查询接口资源（source = 'api'），使用 path + method 作为唯一标识
	var existingResources []entity.SysResources
	err := dao.SysResources.Ctx(ctx).
		Where(dao.SysResources.Columns().Source, consts.ResourceSourceAPI).
		Fields(
			dao.SysResources.Columns().Id,
			dao.SysResources.Columns().Path,
			dao.SysResources.Columns().Method,
		).
		Scan(&existingResources)
	if err != nil {
		return fmt.Errorf("查询现有资源失败: %v", err)
	}

	// 构建现有资源映射：key = "METHOD PATH", value = id
	existingResourceMap := make(map[string]string)
	for _, res := range existingResources {
		key := global.GenRouteKey(res.Method, res.Path)
		existingResourceMap[key] = res.Id
	}

	// 准备批量插入/更新的数据
	var insertData []do.SysResources
	var updateData []struct {
		Id   string
		Data do.SysResources
	}

	for _, res := range resources {
		resourceKey := global.GenRouteKey(res.Method, res.Path)

		resourceDo := do.SysResources{
			Code:      res.Code,
			Module:    res.Module,
			Resource:  res.Resource,
			Action:    res.Action,
			Path:      res.Path,
			Method:    res.Method,
			Summary:   res.Summary,
			Tags:      res.Tags,
			Source:    consts.ResourceSourceAPI, // 标记来源为接口自动收集
			Status:    1,
			UpdatedAt: now,
		}

		if existingId, exists := existingResourceMap[resourceKey]; exists {
			// 更新现有记录
			updateData = append(updateData, struct {
				Id   string
				Data do.SysResources
			}{Id: existingId, Data: resourceDo})
		} else {
			// 新增记录
			resourceDo.Id = grand.S(32)
			resourceDo.CreatedAt = now
			insertData = append(insertData, resourceDo)
		}
	}

	// 批量插入
	if len(insertData) > 0 {
		_, err = dao.SysResources.Ctx(ctx).Data(insertData).Insert()
		if err != nil {
			return fmt.Errorf("批量插入资源失败: %v", err)
		}
		g.Log().Infof(ctx, "新增 %d 个接口资源", len(insertData))
	}

	// 批量更新（按ID更新）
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

	// 标记已删除的接口资源（仅针对 source = 'api' 的资源）
	currentResourceKeys := make(map[string]bool)
	for _, res := range resources {
		key := global.GenRouteKey(res.Method, res.Path)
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
