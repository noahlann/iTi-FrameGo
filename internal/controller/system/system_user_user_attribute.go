package system

import (
	"context"

	"iTi-FrameGo/api/system/user"
	"iTi-FrameGo/internal/service"

	"github.com/gogf/gf/v2/container/gmap"
	"github.com/gogf/gf/v2/util/gconv"
)

func (c *ControllerUser) AttributeList(ctx context.Context, req *user.AttributeListReq) (res *user.AttributeListRes, err error) {
	req.PageReq = nil
	list, _, err := service.SysUserAttribute().ListOrPage(ctx, req.UserAttributeQueryInp)
	if err != nil {
		return nil, err
	}
	res = &user.AttributeListRes{
		List: list,
	}
	return
}

func (c *ControllerUser) AttributePage(ctx context.Context, req *user.AttributePageReq) (res *user.AttributePageRes, err error) {
	list, totalCount, err := service.SysUserAttribute().ListOrPage(ctx, req.UserAttributeQueryInp)
	if err != nil {
		return nil, err
	}
	res = &user.AttributePageRes{
		List: list,
	}
	res.PageRes.Pack(req.PageReq, totalCount)
	return
}

func (c *ControllerUser) AttributeCreate(ctx context.Context, req *user.AttributeCreateReq) (res *user.AttributeCreateRes, err error) {
	err = service.SysUserAttribute().Create(ctx, req.UserAttributeCreateInp)
	if err != nil {
		return nil, err
	}
	res = &user.AttributeCreateRes{}
	return
}

func (c *ControllerUser) AttributeUpdate(ctx context.Context, req *user.AttributeUpdateReq) (res *user.AttributeUpdateRes, err error) {
	err = service.SysUserAttribute().Update(ctx, req.UserAttributeUpdateInp)
	if err != nil {
		return nil, err
	}
	res = &user.AttributeUpdateRes{}
	return
}

func (c *ControllerUser) AttributeDelete(ctx context.Context, req *user.AttributeDeleteReq) (res *user.AttributeDeleteRes, err error) {
	err = service.SysUserAttribute().Delete(ctx, req.IdsInp)
	if err != nil {
		return nil, err
	}
	res = &user.AttributeDeleteRes{}
	return
}

func (c *ControllerUser) AttributeGetByUser(ctx context.Context, req *user.AttributeGetByUserReq) (res *user.AttributeGetByUserRes, err error) {
	attrs, err := service.SysUserAttribute().GetUserAttributes(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	// 将 gmap.Map 转换为普通 map（保留类型）
	result := make(map[string]map[string]interface{})
	attrs.Iterator(func(groupKey interface{}, groupValue interface{}) bool {
		group := gconv.String(groupKey)
		if groupMap, ok := groupValue.(*gmap.Map); ok {
			result[group] = make(map[string]interface{})
			groupMap.Iterator(func(key interface{}, value interface{}) bool {
				result[group][gconv.String(key)] = value
				return true
			})
		}
		return true
	})

	res = &user.AttributeGetByUserRes{
		Attributes: result,
	}
	return
}

func (c *ControllerUser) AttributeGetByGroup(ctx context.Context, req *user.AttributeGetByGroupReq) (res *user.AttributeGetByGroupRes, err error) {
	attrs, err := service.SysUserAttribute().GetUserAttributesByGroup(ctx, req.UserId, req.AttrGroup)
	if err != nil {
		return nil, err
	}

	// 将 gmap.Map 转换为普通 map（保留类型）
	result := make(map[string]interface{})
	attrs.Iterator(func(key interface{}, value interface{}) bool {
		result[gconv.String(key)] = value
		return true
	})

	res = &user.AttributeGetByGroupRes{
		Attributes: result,
	}
	return
}

func (c *ControllerUser) AttributeGetGroups(ctx context.Context, req *user.AttributeGetGroupsReq) (res *user.AttributeGetGroupsRes, err error) {
	groups, err := service.SysUserAttribute().GetUserAttributeGroups(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	res = &user.AttributeGetGroupsRes{
		Groups: groups,
	}
	return
}

func (c *ControllerUser) AttributeBatchSet(ctx context.Context, req *user.AttributeBatchSetReq) (res *user.AttributeBatchSetRes, err error) {
	err = service.SysUserAttribute().BatchSet(ctx, req.UserAttributeBatchSetInp)
	if err != nil {
		return nil, err
	}
	res = &user.AttributeBatchSetRes{}
	return
}
