package http

import (
	"context"
	"iTi-FrameGo/internal/consts"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// GetLocale 获取请求语言
// header: Locale
// query: lang
// gf支持格式：en/ja/ru/zh-CN/zh-TW
func GetLocale(ctx context.Context) (lang string) {
	lang = g.Cfg().MustGet(ctx, "system.i18n.defaultLanguage", consts.SysDefaultLanguage).String()
	// 没有开启国际化，使用默认语言
	if !g.Cfg().MustGet(ctx, "system.i18n.enabled", true).Bool() {
		return
	}

	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return
	}
	locale := r.Header.Get("Locale")
	if locale == "" {
		locale = r.GetQuery("lang", "zh-CN").String()
	}
	// 简体中文
	if locale == "zh-CN" || locale == "zh-Hans" || locale == "zh" || locale == "ZH" {
		lang = "zh-CN"
		return
	}
	// 繁体
	if locale == "zh-TW" || locale == "zh-Hant" {
		lang = "zh-TW"
		return
	}
	// 英文
	if locale == "en" || locale == "EN" {
		lang = "en"
		return
	}
	// 更多语言
	// ...
	return
}
