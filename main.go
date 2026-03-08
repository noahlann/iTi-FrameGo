package main

import (
	_ "iTi-FrameGo/internal/packed"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"

	_ "iTi-FrameGo/internal/boot"
	_ "iTi-FrameGo/internal/logic"

	"github.com/gogf/gf/v2/os/gctx"

	"iTi-FrameGo/internal/cmd"
	"iTi-FrameGo/internal/global"
)

func main() {
	var ctx = gctx.GetInitCtx()
	global.Init(ctx)
	cmd.Main.Run(ctx)
}
