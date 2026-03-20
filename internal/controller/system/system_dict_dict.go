package system

import (
	"context"

	"iTi-FrameGo/api/system/dict"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerDict) TypeList(ctx context.Context, req *dict.TypeListReq) (res *dict.TypeListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysDict().TypeListOrPage(ctx, &req.DictTypeQueryInp)
	if err != nil {
		return nil, err
	}
	res = &dict.TypeListRes{DictTypeListModel: &systemdto.DictTypeListModel{List: list}}
	return
}

func (c *ControllerDict) TypePage(ctx context.Context, req *dict.TypePageReq) (res *dict.TypePageRes, err error) {
	list, totalCount, err := service.SysDict().TypeListOrPage(ctx, &req.DictTypeQueryInp)
	if err != nil {
		return nil, err
	}
	res = &dict.TypePageRes{DictTypeListModel: &systemdto.DictTypeListModel{List: list}}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerDict) TypeDetail(ctx context.Context, req *dict.TypeDetailReq) (res *dict.TypeDetailRes, err error) {
	detail, err := service.SysDict().TypeDetail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &dict.TypeDetailRes{DictTypeDetailModel: detail}
	return
}

func (c *ControllerDict) TypeCreate(ctx context.Context, req *dict.TypeCreateReq) (res *dict.TypeCreateRes, err error) {
	err = service.SysDict().TypeCreate(ctx, &req.DictTypeCreateInp)
	if err != nil {
		return nil, err
	}
	res = &dict.TypeCreateRes{}
	return
}

func (c *ControllerDict) TypeUpdate(ctx context.Context, req *dict.TypeUpdateReq) (res *dict.TypeUpdateRes, err error) {
	err = service.SysDict().TypeUpdate(ctx, &req.DictTypeUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &dict.TypeUpdateRes{}
	return
}

func (c *ControllerDict) TypeDelete(ctx context.Context, req *dict.TypeDeleteReq) (res *dict.TypeDeleteRes, err error) {
	var ids []string
	if err = gconv.Scan(req.Ids, &ids); err != nil {
		return nil, err
	}
	err = service.SysDict().TypeDelete(ctx, ids)
	if err != nil {
		return nil, err
	}
	res = &dict.TypeDeleteRes{}
	return
}

func (c *ControllerDict) TypeDeleteById(ctx context.Context, req *dict.TypeDeleteByIdReq) (res *dict.TypeDeleteByIdRes, err error) {
	err = service.SysDict().TypeDelete(ctx, []string{req.Id})
	if err != nil {
		return nil, err
	}
	res = &dict.TypeDeleteByIdRes{}
	return
}

func (c *ControllerDict) TypeStatus(ctx context.Context, req *dict.TypeStatusReq) (res *dict.TypeStatusRes, err error) {
	err = service.SysDict().TypeStatus(ctx, &req.DictTypeStatusInp)
	if err != nil {
		return nil, err
	}
	res = &dict.TypeStatusRes{}
	return
}

func (c *ControllerDict) DataList(ctx context.Context, req *dict.DataListReq) (res *dict.DataListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysDict().DataListOrPage(ctx, &req.DictDataQueryInp)
	if err != nil {
		return nil, err
	}
	res = &dict.DataListRes{DictDataListModel: &systemdto.DictDataListModel{List: list}}
	return
}

func (c *ControllerDict) DataPage(ctx context.Context, req *dict.DataPageReq) (res *dict.DataPageRes, err error) {
	list, totalCount, err := service.SysDict().DataListOrPage(ctx, &req.DictDataQueryInp)
	if err != nil {
		return nil, err
	}
	res = &dict.DataPageRes{DictDataListModel: &systemdto.DictDataListModel{List: list}}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerDict) DataDetail(ctx context.Context, req *dict.DataDetailReq) (res *dict.DataDetailRes, err error) {
	detail, err := service.SysDict().DataDetail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	res = &dict.DataDetailRes{DictDataDetailModel: detail}
	return
}

func (c *ControllerDict) DataCreate(ctx context.Context, req *dict.DataCreateReq) (res *dict.DataCreateRes, err error) {
	err = service.SysDict().DataCreate(ctx, &req.DictDataCreateInp)
	if err != nil {
		return nil, err
	}
	res = &dict.DataCreateRes{}
	return
}

func (c *ControllerDict) DataUpdate(ctx context.Context, req *dict.DataUpdateReq) (res *dict.DataUpdateRes, err error) {
	err = service.SysDict().DataUpdate(ctx, &req.DictDataUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &dict.DataUpdateRes{}
	return
}

func (c *ControllerDict) DataDelete(ctx context.Context, req *dict.DataDeleteReq) (res *dict.DataDeleteRes, err error) {
	var ids []string
	if err = gconv.Scan(req.Ids, &ids); err != nil {
		return nil, err
	}
	err = service.SysDict().DataDelete(ctx, ids)
	if err != nil {
		return nil, err
	}
	res = &dict.DataDeleteRes{}
	return
}

func (c *ControllerDict) DataDeleteById(ctx context.Context, req *dict.DataDeleteByIdReq) (res *dict.DataDeleteByIdRes, err error) {
	err = service.SysDict().DataDelete(ctx, []string{req.Id})
	if err != nil {
		return nil, err
	}
	res = &dict.DataDeleteByIdRes{}
	return
}

func (c *ControllerDict) DataStatus(ctx context.Context, req *dict.DataStatusReq) (res *dict.DataStatusRes, err error) {
	err = service.SysDict().DataStatus(ctx, &req.DictDataStatusInp)
	if err != nil {
		return nil, err
	}
	res = &dict.DataStatusRes{}
	return
}

func (c *ControllerDict) GetDataByTypeCode(ctx context.Context, req *dict.GetDataByTypeCodeReq) (res *dict.GetDataByTypeCodeRes, err error) {
	list, err := service.SysDict().GetDataByTypeCode(ctx, req.TypeCode)
	if err != nil {
		return nil, err
	}
	res = &dict.GetDataByTypeCodeRes{List: list}
	return
}
