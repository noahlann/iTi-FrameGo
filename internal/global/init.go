package global

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/library/cache"
	"iTi-FrameGo/internal/library/event"
	"iTi-FrameGo/internal/library/storager"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/utility/validate"
	"runtime"

	"github.com/gogf/gf/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gmode"
)

func Init(ctx context.Context) {
	// 设置GF运行模式
	SetGFMode(ctx)

	// 默认上海时区
	if err := gtime.SetTimeZone("Asia/Shanghai"); err != nil {
		g.Log().Fatalf(ctx, "时区设置异常 err：%+v", err)
		return
	}

	// 设置缓存适配器
	cache.SetAdapter(ctx)

	// 初始化事件总线
	event.InitEventBus(ctx)

	// 初始化 token
	token.InitToken(ctx)

	// 初始化存储驱动（从配置读取驱动类型）
	driverName := g.Cfg().MustGet(ctx, "storage.drive", "local").String()
	storager.SetDefaultDriver(ctx, driverName)

	fmt.Printf("欢迎使用iTi-FrameGo！\r\n当前运行环境：%v, 运行根路径为：%v \r\n版本：%v, gf版本：%v \n", runtime.GOOS, gfile.Pwd(), "v1.0.0", gf.VERSION)
}

// SetGFMode 设置gf运行模式
func SetGFMode(ctx context.Context) {
	mode := g.Cfg().MustGet(ctx, "system.mode").String()
	if len(mode) == 0 {
		mode = gmode.NOT_SET
	}

	var modes = []string{gmode.DEVELOP, gmode.TESTING, gmode.STAGING, gmode.PRODUCT}

	// 如果是有效的运行模式，就进行设置
	if validate.InSlice(modes, mode) {
		gmode.Set(mode)
	}
}
