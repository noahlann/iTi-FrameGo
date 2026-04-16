package system

import (
	"context"

	"iTi-FrameGo/api/system/config"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerConfig) List(ctx context.Context, req *config.ListReq) (res *config.ListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysConfig().ListOrPage(ctx, &req.ConfigListInp)
	if err != nil {
		return nil, err
	}
	res = &config.ListRes{ConfigListModel: list}
	return
}

func (c *ControllerConfig) Page(ctx context.Context, req *config.PageReq) (res *config.PageRes, err error) {
	list, totalCount, err := service.SysConfig().ListOrPage(ctx, &req.ConfigListInp)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = &systemdto.ConfigListModel{}
	}
	list.PageRes.Pack(req.PageReq, totalCount)
	res = &config.PageRes{ConfigListModel: list}
	return
}

func (c *ControllerConfig) Detail(ctx context.Context, req *config.DetailReq) (res *config.DetailRes, err error) {
	detail, err := service.SysConfig().Detail(ctx, &req.ConfigDetailInp)
	if err != nil {
		return nil, err
	}
	res = &config.DetailRes{ConfigItem: detail}
	return
}

func (c *ControllerConfig) DetailById(ctx context.Context, req *config.DetailByIdReq) (res *config.DetailByIdRes, err error) {
	detail, err := service.SysConfig().Detail(ctx, &systemdto.ConfigDetailInp{Id: req.Id})
	if err != nil {
		return nil, err
	}
	res = &config.DetailByIdRes{ConfigItem: detail}
	return
}

func (c *ControllerConfig) Create(ctx context.Context, req *config.CreateReq) (res *config.CreateRes, err error) {
	err = service.SysConfig().Create(ctx, &req.ConfigCreateInp)
	if err != nil {
		return nil, err
	}
	res = &config.CreateRes{}
	return
}

func (c *ControllerConfig) CreateRest(ctx context.Context, req *config.CreateRestReq) (res *config.CreateRestRes, err error) {
	err = service.SysConfig().Create(ctx, &req.ConfigCreateInp)
	if err != nil {
		return nil, err
	}
	res = &config.CreateRestRes{}
	return
}

func (c *ControllerConfig) Update(ctx context.Context, req *config.UpdateReq) (res *config.UpdateRes, err error) {
	err = service.SysConfig().Update(ctx, &req.ConfigUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &config.UpdateRes{}
	return
}

func (c *ControllerConfig) UpdateById(ctx context.Context, req *config.UpdateByIdReq) (res *config.UpdateByIdRes, err error) {
	req.ConfigUpdateInp.Id = req.Id
	err = service.SysConfig().Update(ctx, &req.ConfigUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &config.UpdateByIdRes{}
	return
}

func (c *ControllerConfig) Delete(ctx context.Context, req *config.DeleteReq) (res *config.DeleteRes, err error) {
	err = service.SysConfig().Delete(ctx, &req.ConfigDeleteInp)
	if err != nil {
		return nil, err
	}
	res = &config.DeleteRes{}
	return
}

func (c *ControllerConfig) DeleteById(ctx context.Context, req *config.DeleteByIdReq) (res *config.DeleteByIdRes, err error) {
	err = service.SysConfig().Delete(ctx, &basedto.IdsInp{Ids: []any{req.Id}})
	if err != nil {
		return nil, err
	}
	res = &config.DeleteByIdRes{}
	return
}

func (c *ControllerConfig) Reset(ctx context.Context, req *config.ResetReq) (res *config.ResetRes, err error) {
	err = service.SysConfig().Reset(ctx, &req.ConfigResetInp)
	if err != nil {
		return nil, err
	}
	res = &config.ResetRes{}
	return
}

func (c *ControllerConfig) GroupList(ctx context.Context, req *config.GroupListReq) (res *config.GroupListRes, err error) {
	groups, err := service.SysConfig().GroupList(ctx)
	if err != nil {
		return nil, err
	}
	res = &config.GroupListRes{ConfigGroupListModel: groups}
	return
}

func (c *ControllerConfig) GetByGroup(ctx context.Context, req *config.GetByGroupReq) (res *config.GetByGroupRes, err error) {
	data, err := service.SysConfig().GetConfigByGroup(ctx, &req.GetConfigInp)
	if err != nil {
		return nil, err
	}
	res = &config.GetByGroupRes{GetConfigModel: data}
	return
}

func (c *ControllerConfig) UpdateByGroup(ctx context.Context, req *config.UpdateByGroupReq) (res *config.UpdateByGroupRes, err error) {
	err = service.SysConfig().UpdateByGroup(ctx, &req.UpdateConfigInp)
	if err != nil {
		return nil, err
	}
	res = &config.UpdateByGroupRes{}
	return
}

func (c *ControllerConfig) Sync(ctx context.Context, req *config.SyncReq) (res *config.SyncRes, err error) {
	err = service.SysConfig().SyncConfig(ctx, req.Groups...)
	if err != nil {
		return nil, err
	}
	res = &config.SyncRes{}
	return
}

func (c *ControllerConfig) Export(ctx context.Context, req *config.ExportReq) (res *config.ExportRes, err error) {
	data, err := service.SysConfig().GetConfigByGroup(ctx, &systemdto.GetConfigInp{Group: req.Group})
	if err != nil {
		return nil, err
	}
	res = &config.ExportRes{ConfigExportModel: &systemdto.ConfigExportModel{Group: req.Group, Data: data.List}}
	return
}

func (c *ControllerConfig) Import(ctx context.Context, req *config.ImportReq) (res *config.ImportRes, err error) {
	if req.Data == nil {
		req.Data = g.Map{}
	}

	importData := req.Data
	if !req.Override {
		existing, _, err := service.SysConfig().ListOrPage(ctx, &systemdto.ConfigListInp{Group: req.Group})
		if err != nil {
			return nil, err
		}
		filtered := g.Map{}
		exists := make(map[string]struct{})
		if existing != nil {
			for _, item := range existing.List {
				exists[item.Key] = struct{}{}
			}
		}
		for key, value := range req.Data {
			if _, ok := exists[key]; ok {
				continue
			}
			filtered[key] = value
		}
		importData = filtered
	}

	if len(importData) == 0 {
		res = &config.ImportRes{}
		return
	}
	if err = service.SysConfig().UpdateByGroup(ctx, &systemdto.UpdateConfigInp{Group: req.Group, List: importData}); err != nil {
		return nil, err
	}
	res = &config.ImportRes{}
	return
}
