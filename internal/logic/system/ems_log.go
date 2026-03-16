package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"
	"iTi-FrameGo/utility/validate"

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
		err = errs.New(ierrs.GenericParameterRequired("IP"))
		return
	}

	// 修改
	if in.Id != "" {
		if _, err = dao.SysEmsLog.Ctx(ctx).WherePri(in.Id).Data(in).Update(); err != nil {
			err = errs.Wrap(ierrs.GenericUpdateFailed("邮件记录"), err)
		}
		return
	}

	// 新增
	in.Id = guid.S()
	if _, err = dao.SysEmsLog.Ctx(ctx).Data(in).OmitEmptyData().Insert(); err != nil {
		err = errs.Wrap(ierrs.GenericCreateFailed("邮件记录"), err)
	}
	return
}

// Delete 删除
func (s *sSysEmsLog) Delete(ctx context.Context, in *basedto.IdsInp) (err error) {
	_, err = dao.SysEmsLog.Ctx(ctx).WhereIn(dao.SysEmsLog.Columns().Id, in.Ids).Delete()
	if err != nil {
		err = errs.Wrap(ierrs.GenericDeleteFailed("邮件记录"), err)
	}
	return
}

// Status 更新状态
func (s *sSysEmsLog) Status(ctx context.Context, in *systemdto.EmsStatusInp) (err error) {
	if in.Id == nil || in.Id == "" {
		err = errs.New(ierrs.GenericParameterRequired("ID"))
		return
	}

	if in.Status == nil {
		err = errs.New(ierrs.GenericParameterRequired("状态"))
		return
	}

	if !validate.InSlice(consts.StatusSlice, *in.Status) {
		err = errs.New(ierrs.GenericValidationFailed("状态"))
		return
	}
	cols := dao.SysEmsLog.Columns()

	// 修改
	if _, err = dao.SysEmsLog.Ctx(ctx).WherePri(in.Id).Data(cols.Status, in.Status).Update(); err != nil {
		err = errs.Wrap(ierrs.GenericUpdateFailed("邮件记录"), err)
	}
	return
}

// 获取指定字典类型信息
func (s *sSysEmsLog) Detail(ctx context.Context, in *basedto.IdInp) (res *entity.SysEmsLog, err error) {
	if err = dao.SysEmsLog.Ctx(ctx).WherePri(in.Id).Scan(&res); err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("邮件记录"), err)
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
	if err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("邮件记录"), err)
	}
	return
}
