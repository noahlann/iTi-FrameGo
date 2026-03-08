// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	IMiddleware interface {
		// Ctx 初始化请求上下文
		Ctx(r *ghttp.Request)
		// Token 全局Token中间件
		Token(r *ghttp.Request)
		// Auth 全局Auth中间件
		Auth(r *ghttp.Request)
		// CORS 跨域处理
		CORS(r *ghttp.Request)
		// DemoLimit 演示系统操作限制
		DemoLimit(r *ghttp.Request)
		Blacklist(r *ghttp.Request)
		// PermissionFilter 权限过滤中间件
		PermissionFilter(r *ghttp.Request)
		// PreFilter 请求输入预处理
		PreFilter(r *ghttp.Request)
		// ResponseHandler HTTP响应统一处理
		ResponseHandler(r *ghttp.Request)
	}
)

var (
	localMiddleware IMiddleware
)

func Middleware() IMiddleware {
	if localMiddleware == nil {
		panic("implement not found for interface IMiddleware, forgot register?")
	}
	return localMiddleware
}

func RegisterMiddleware(i IMiddleware) {
	localMiddleware = i
}
