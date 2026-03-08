package hook

import (
	"context"
	"iTi-FrameGo/internal/library/iplocation"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AreaLabel 城市地区标签
var AreaLabel = gdb.HookHandler{
	Select: func(ctx context.Context, in *gdb.HookSelectInput) (result gdb.Result, err error) {
		result, err = in.Next(ctx)
		if err != nil {
			return
		}

		parse := func(id int64, index int) {
			cityLabel, err := iplocation.ParseSimpleRegion(ctx, id)
			if err != nil {
				g.Log().Warningf(ctx, "hook.AreaLabel parse err:%+v", err)
			}
			result[index]["areaLabel"] = gvar.New(cityLabel)
		}

		for i, record := range result {
			// 优先级： 区 > 市 > 省

			areaId, ok := record["area_id"]
			if ok && !areaId.IsEmpty() {
				parse(areaId.Int64(), i)
				continue
			}

			cityId, ok := record["city_id"]
			if ok && !cityId.IsEmpty() {
				parse(cityId.Int64(), i)
				continue
			}

			provinceId, ok := record["province_id"]
			if ok && !provinceId.IsEmpty() {
				parse(cityId.Int64(), i)
				continue
			}
		}
		return
	},
}
