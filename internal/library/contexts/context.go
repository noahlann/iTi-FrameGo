package contexts

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func Init(r *ghttp.Request, customCtx *model.Context) {
	r.SetCtxVar(consts.ContextHttpKey, customCtx)
}

func Get(ctx context.Context) *model.Context {
	value := ctx.Value(consts.ContextHttpKey)
	if value == nil {
		return nil
	}
	if localCtx, ok := value.(*model.Context); ok {
		return localCtx
	}
	return nil
}

func SetResponse(ctx context.Context, response *model.Response) {
	c := Get(ctx)
	if c == nil {
		g.Log().Warning(ctx, "contexts.SetResponse, c == nil ")
		return
	}
	c.Response = response
}

func SetData(ctx context.Context, k string, v any) {
	c := Get(ctx)
	if c == nil {
		g.Log().Warning(ctx, "contexts.SetData, c == nil ")
		return
	}
	if c.Data == nil {
		c.Data = make(g.Map)
	}
	c.Data[k] = v
}

func SetDataMap(ctx context.Context, vs g.Map) {
	c := Get(ctx)
	if c == nil {
		g.Log().Warning(ctx, "contexts.SetDataMap, c == nil ")
		return
	}

	if c.Data == nil {
		c.Data = make(g.Map)
	}

	for k, v := range vs {
		c.Data[k] = v
	}
}

func GetData(ctx context.Context) g.Map {
	c := Get(ctx)
	if c == nil {
		return nil
	}
	return c.Data
}
