package systemdto

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model/model/basedto"

	"github.com/gogf/gf/v2/errors/gerror"
)

//////////////// sms_log

// 获取列表
type SmsLogQueryInp struct {
	*basedto.PageReq
	basedto.StatusInp
	basedto.CreatedAtRangeInp
	Phone string `json:"phone"    dc:"手机号"`
	Ip    string `json:"ip"        dc:"IP"`
	Event string `json:"event"     dc:"事件"`
}

func (in *SmsLogQueryInp) Filter(ctx context.Context) (err error) {
	if in.Event != "" {
		if _, ok := consts.SmsTemplateEventMap[in.Event]; !ok {
			err = gerror.Newf("无效的事件类型:%v", in.Event)
			return
		}
	}
	return
}
