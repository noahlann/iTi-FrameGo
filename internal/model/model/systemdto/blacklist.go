package systemdto

import (
	"context"
	"iTi-FrameGo/internal/model/model/basedto"
)

// BlacklistListInp 获取列表
type BlacklistListInp struct {
	*basedto.PageReq
	basedto.StatusInp
	basedto.CreatedAtRangeInp
	Ip   string `json:"ip"  dc:"IP"`
	Desc string `json:"desc"  dc:"备注"`
}

func (in *BlacklistListInp) Filter(ctx context.Context) (err error) {
	return
}

// BlacklistStatusInp 更新状态
type BlacklistStatusInp struct {
	basedto.IdInp
	Status int `json:"status" v:"required|in:0,1#validation.status.required|validation.status.invalid"`
}

func (in *BlacklistStatusInp) Filter(ctx context.Context) (err error) {
	return
}
