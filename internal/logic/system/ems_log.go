package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/validate"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysEmsLog struct{}

func NewSysEmsLog() *sSysEmsLog {
	return &sSysEmsLog{}
}

func init() {
	service.RegisterSysEmsLog(NewSysEmsLog())
}

// 修改/新增
func (s *sSysEmsLog) CreateOrEdit(ctx context.Context, in *entity.SysEmsLog) (err error) {
	if in.Ip == "" {
		err = gerror.New("ip不能为空")
		return
	}

	// 修改
	if in.Id != "" {
		if _, err = dao.SysEmsLog.Ctx(ctx).WherePri(in.Id).Data(in).Update(); err != nil {
			err = gerror.WrapCode(consts.ErrDB, err)
		}
		return
	}

	// 新增
	in.Id = guid.S()
	if _, err = dao.SysEmsLog.Ctx(ctx).Data(in).OmitEmptyData().Insert(); err != nil {
		err = gerror.WrapCode(consts.ErrDB, err)
	}
	return
}

// Delete 删除
func (s *sSysEmsLog) Delete(ctx context.Context, in *basedto.IdsInp) (err error) {
	_, err = dao.SysEmsLog.Ctx(ctx).WhereIn(dao.SysEmsLog.Columns().Id, in.Ids).Delete()
	return
}

// Status 更新状态
func (s *sSysEmsLog) Status(ctx context.Context, in *systemdto.EmsStatusInp) (err error) {
	if in.Id == nil || in.Id == "" {
		err = gerror.New("ID不能为空")
		return
	}

	if in.Status == nil {
		err = gerror.New("状态不能为空")
		return
	}

	if !validate.InSlice(consts.StatusSlice, *in.Status) {
		err = gerror.New("状态不正确")
		return
	}
	cols := dao.SysEmsLog.Columns()

	// 修改
	if _, err = dao.SysEmsLog.Ctx(ctx).WherePri(in.Id).Data(cols.Status, in.Status).Update(); err != nil {
		err = gerror.WrapCode(consts.ErrDB, err)
	}
	return
}

// 获取指定字典类型信息
func (s *sSysEmsLog) Detail(ctx context.Context, in *basedto.IdInp) (res *entity.SysEmsLog, err error) {
	if err = dao.SysEmsLog.Ctx(ctx).WherePri(in.Id).Scan(&res); err != nil {
		err = gerror.WrapCode(consts.ErrDB, err)
	}
	return
}

// 获取列表或分页
func (s *sSysEmsLog) ListOrPage(ctx context.Context, in *systemdto.EmsLogQueryInp) (list []*entity.SysEmsLog, totalCount int, err error) {
	mod := dao.SysEmsLog.Ctx(ctx)
	cols := dao.SysEmsLog.Columns()

	if in.Status != nil {
		mod = mod.Where(cols.Status, *in.Status)
	}
	mod = mod.OrderDesc(cols.CreatedAt)

	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).
			ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}
	return
}
