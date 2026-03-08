package systemdto

import (
	"iTi-FrameGo/internal/model/model/basedto"
)

//////////// ems_log

// 修改状态
type EmsStatusInp struct {
	basedto.StatusInp
	basedto.IdInp
}

// 获取列表
type EmsLogQueryInp struct {
	*basedto.PageReq
	basedto.StatusInp
	basedto.CreatedAtRangeInp

	Title   string `json:"title"`   // 标题
	Content string `json:"content"` // 内容
}
