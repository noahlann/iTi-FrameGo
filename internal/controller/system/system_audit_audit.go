package system

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"

	"iTi-FrameGo/api/system/audit"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerAudit) List(ctx context.Context, req *audit.ListReq) (res *audit.ListRes, err error) {
	list, _, err := service.SysAuditLog().ListOrPage(ctx, req.AuditLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &audit.ListRes{
		AuditLogListModel: list,
	}
	return
}
func (c *ControllerAudit) Page(ctx context.Context, req *audit.PageReq) (res *audit.PageRes, err error) {
	list, totalCount, err := service.SysAuditLog().ListOrPage(ctx, req.AuditLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &audit.PageRes{
		AuditLogListModel: list,
	}
	res.PageRes.Pack(req.AuditLogQueryInp, totalCount)
	return
}
func (c *ControllerAudit) Detail(ctx context.Context, req *audit.DetailReq) (res *audit.DetailRes, err error) {
	detail, err := service.SysAuditLog().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &audit.DetailRes{
		AuditLogDetailModel: detail,
	}
	return
}
func (c *ControllerAudit) Stats(ctx context.Context, req *audit.StatsReq) (res *audit.StatsRes, err error) {
	stats, err := service.SysAuditLog().Stats(ctx, req.AuditLogStatsInp)
	if err != nil {
		return nil, err
	}
	res = &audit.StatsRes{
		List: stats,
	}
	return
}
func (c *ControllerAudit) Export(ctx context.Context, req *audit.ExportReq) (res *audit.ExportRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
func (c *ControllerAudit) Delete(ctx context.Context, req *audit.DeleteReq) (res *audit.DeleteRes, err error) {
	var ids []string
	if err = gconv.Scan(req.Ids, &ids); err != nil {
		return nil, err
	}
	err = service.SysAuditLog().Delete(ctx, ids)
	if err != nil {
		return nil, err
	}
	res = &audit.DeleteRes{}
	return
}
