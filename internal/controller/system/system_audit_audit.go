package system

import (
	"context"

	"iTi-FrameGo/api/system/audit"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	entityUtil "iTi-FrameGo/utility/entity"
	"iTi-FrameGo/utility/excel"

	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerAudit) List(ctx context.Context, req *audit.ListReq) (res *audit.ListRes, err error) {
	list, _, err := service.SysAuditLog().ListOrPage(ctx, &req.AuditLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &audit.ListRes{AuditLogListModel: list}
	return
}

func (c *ControllerAudit) Page(ctx context.Context, req *audit.PageReq) (res *audit.PageRes, err error) {
	list, totalCount, err := service.SysAuditLog().ListOrPage(ctx, &req.AuditLogQueryInp)
	if err != nil {
		return nil, err
	}
	res = &audit.PageRes{AuditLogListModel: list}
	res.PageRes.Pack(req.AuditLogQueryInp, totalCount)
	return
}

func (c *ControllerAudit) Detail(ctx context.Context, req *audit.DetailReq) (res *audit.DetailRes, err error) {
	detail, err := service.SysAuditLog().Detail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &audit.DetailRes{AuditLogDetailModel: detail}
	return
}

func (c *ControllerAudit) Stats(ctx context.Context, req *audit.StatsReq) (res *audit.StatsRes, err error) {
	stats, err := service.SysAuditLog().Stats(ctx, &req.AuditLogStatsInp)
	if err != nil {
		return nil, err
	}
	res = &audit.StatsRes{List: stats}
	return
}

func (c *ControllerAudit) Export(ctx context.Context, req *audit.ExportReq) (res *audit.ExportRes, err error) {
	var (
		page      = 1
		pageSize  = 2000
		total     int
		allModels = make([]*entity.SysAuditLog, 0)
	)
	for {
		query := req.AuditLogQueryInp
		query.PageReq = &basedto.PageReq{Page: &page, PageSize: &pageSize}
		list, totalCount, err := service.SysAuditLog().ListOrPage(ctx, &query)
		if err != nil {
			return nil, err
		}
		total = totalCount
		if list == nil || len(list.List) == 0 {
			break
		}
		allModels = append(allModels, list.List...)
		if len(allModels) >= total {
			break
		}
		page++
	}

	tags, err := entityUtil.GetEntityDescTags(systemdto.AuditLogExportModel{})
	if err != nil {
		return nil, err
	}
	var exports []systemdto.AuditLogExportModel
	if err = gconv.Scan(allModels, &exports); err != nil {
		return nil, err
	}
	if err = excel.ExportByStructs(ctx, tags, exports, "audit-log", "audit-log"); err != nil {
		return nil, err
	}
	res = &audit.ExportRes{}
	return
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
