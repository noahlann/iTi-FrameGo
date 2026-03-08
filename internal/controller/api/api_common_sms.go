package api

import (
	"context"

	"iTi-FrameGo/api/api/common"
	"iTi-FrameGo/internal/model/model/commondto"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerCommon) SendSmsCode(ctx context.Context, req *common.SendSmsCodeReq) (res *common.SendSmsCodeRes, err error) {
	res = new(common.SendSmsCodeRes)
	_, err = service.SysSms().SendSms(ctx, &commondto.SendSmsInp{
		Phone: req.Phone,
		Event: req.Event,
	})
	return
}
