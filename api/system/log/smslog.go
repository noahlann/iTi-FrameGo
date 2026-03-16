package log

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 短信日志列表 ==========

type SmsLogListReq struct {
	g.Meta `path:"/log/sms/list" method:"get" tags:"Sys-SmsLog" perm:"system.smslog.list" summary:"查询短信日志列表"`
	systemdto.SmsLogQueryInp
}

type SmsLogListRes struct {
	g.Meta `mime:"application/json"`
	List   []*entity.SysSmsLog `json:"list"`
}

// ========== 短信日志分页 ==========

type SmsLogPageReq struct {
	g.Meta `path:"/log/sms/page" method:"get" tags:"Sys-SmsLog" perm:"system.smslog.list" summary:"分页查询短信日志列表"`
	systemdto.SmsLogQueryInp
}

type SmsLogPageRes struct {
	g.Meta `mime:"application/json"`
	List   []*entity.SysSmsLog `json:"list"`
	basedto.PageRes
}

// ========== 短信日志详情 ==========

type SmsLogDetailReq struct {
	g.Meta `path:"/log/sms/{id}" method:"get" tags:"Sys-SmsLog" perm:"system.smslog.info" summary:"查询短信日志详情"`
	basedto.IdInp
}

type SmsLogDetailRes struct {
	g.Meta `mime:"application/json"`
	*entity.SysSmsLog
}

// ========== 删除短信日志 ==========

type SmsLogDeleteReq struct {
	g.Meta `path:"/log/sms" method:"delete" tags:"Sys-SmsLog" perm:"system.smslog.delete" summary:"删除短信日志"`
	basedto.IdsInp
}

type SmsLogDeleteRes struct {
	g.Meta `mime:"application/json"`
}
