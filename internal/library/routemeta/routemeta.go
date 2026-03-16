package routemeta

import (
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gmeta"
	"github.com/gogf/gf/v2/util/gtag"
)

// RouteMeta HTTP路由元数据。
type RouteMeta struct {
	ghttp.RouterItem
	Tags        string            `json:"tags"        dc:"接口所属的标签，用于接口分类"`
	Summary     string            `json:"summary"     dc:"接口/参数概要描述"`
	Description string            `json:"description" dc:"接口/参数详细描述"`
	Permission  string            `json:"permission"  dc:"接口权限标识，格式：{模块}.{资源}.{操作}，支持通配符 * 和 **"`
	Meta        map[string]string `json:"meta"        dc:"请求结构体原始元数据"`
}

var (
	buildMu   sync.RWMutex
	routeList []*RouteMeta
	routeMap  map[string]*RouteMeta
)

// Build 从已启动且已注册完成的 Server 构建路由元数据缓存。
func Build(server *ghttp.Server) error {
	if server == nil {
		return gerror.New("server实例为空")
	}

	allRoutes := server.GetRoutes()
	if len(allRoutes) == 0 {
		return gerror.New("路由未注册，无法构建路由元数据缓存")
	}

	list := make([]*RouteMeta, 0, len(allRoutes))
	mapping := make(map[string]*RouteMeta, len(allRoutes))
	for _, item := range allRoutes {
		if item.Handler == nil || item.Handler.Router == nil {
			continue
		}
		if !item.IsServiceHandler {
			continue
		}

		meta, ok := buildRouteMeta(item)
		if !ok {
			continue
		}

		list = append(list, meta)
		if key := Key(meta.Handler.Router.Method, meta.Handler.Router.Uri); mapping[key] == nil {
			mapping[key] = meta
		}
	}
	if len(mapping) == 0 {
		return gerror.New("未收集到任何服务路由，无法构建路由元数据缓存")
	}

	buildMu.Lock()
	routeList = list
	routeMap = mapping
	buildMu.Unlock()
	return nil
}

// List 返回当前缓存的全部路由元数据。
func List() []*RouteMeta {
	buildMu.RLock()
	defer buildMu.RUnlock()

	if len(routeList) == 0 {
		return nil
	}
	list := make([]*RouteMeta, len(routeList))
	copy(list, routeList)
	return list
}

// GetByMethodPath 按 method + path 查询路由元数据。
func GetByMethodPath(method, path string) *RouteMeta {
	buildMu.RLock()
	defer buildMu.RUnlock()

	if len(routeMap) == 0 {
		return nil
	}
	return routeMap[Key(method, path)]
}

// GetRequestRoute 获取当前请求路由元数据。
func GetRequestRoute(r *ghttp.Request) *RouteMeta {
	if r == nil {
		return nil
	}
	if serveHandler := r.GetServeHandler(); serveHandler != nil && serveHandler.Handler != nil && serveHandler.Handler.Router != nil {
		if route := GetByMethodPath(serveHandler.Handler.Router.Method, serveHandler.Handler.Router.Uri); route != nil {
			return route
		}
	}
	if r.Request == nil || r.Request.URL == nil {
		return nil
	}
	return GetByMethodPath(r.Method, r.Request.URL.Path)
}

// Key 生成 METHOD PATH 唯一键。
func Key(method, path string) string {
	return strings.ToUpper(method) + " " + path
}

func buildRouteMeta(item ghttp.RouterItem) (*RouteMeta, bool) {
	meta := &RouteMeta{
		RouterItem: item,
	}
	if !item.Handler.Info.IsStrictRoute || item.Handler.Info.Type == nil || item.Handler.Info.Type.NumIn() != 2 {
		meta.Meta = map[string]string{}
		return meta, true
	}

	inputType := item.Handler.Info.Type.In(1)
	if inputType.Kind() == reflect.Ptr {
		inputType = inputType.Elem()
	}
	if inputType.Kind() != reflect.Struct {
		meta.Meta = map[string]string{}
		return meta, true
	}

	inputObject := reflect.New(inputType).Elem().Interface()
	inputMeta := gmeta.Data(inputObject)
	if inputMeta == nil {
		inputMeta = map[string]string{}
	}
	meta.Meta = cloneMeta(inputMeta)
	meta.Tags = resolveMeta(inputMeta, "tags")
	meta.Summary = resolveMeta(inputMeta, gtag.Summary, gtag.SummaryShort, gtag.SummaryShort2)
	meta.Description = resolveMeta(inputMeta, gtag.Description, gtag.DescriptionShort, gtag.DescriptionShort2)
	meta.Permission = resolveMeta(inputMeta, "permission", "perm", "p")
	return meta, true
}

func resolveMeta(meta map[string]string, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(meta[key]); value != "" {
			return value
		}
	}
	return ""
}

func cloneMeta(meta map[string]string) map[string]string {
	if len(meta) == 0 {
		return map[string]string{}
	}
	cloned := make(map[string]string, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}

// MustBuilt 校验缓存已构建。
func MustBuilt() error {
	buildMu.RLock()
	defer buildMu.RUnlock()
	if routeMap == nil {
		return gerror.New("路由元数据缓存未构建")
	}
	return nil
}

// ResetForTesting 重置缓存，仅供测试使用。
func ResetForTesting() {
	buildMu.Lock()
	defer buildMu.Unlock()
	routeList = nil
	routeMap = nil
}

// String 返回缓存概览，仅供调试。
func String() string {
	buildMu.RLock()
	defer buildMu.RUnlock()
	return fmt.Sprintf("routes=%d", len(routeList))
}
