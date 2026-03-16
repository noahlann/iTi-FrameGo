package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/util/guid"
)

type sSysSmsLog struct{}

func NewSysSmsLog() *sSysSmsLog {
	return &sSysSmsLog{}
}

func init() {
	service.RegisterSysSmsLog(NewSysSmsLog())
}

// 修改/新增
func (s *sSysSmsLog) CreateOrEdit(ctx context.Context, in *entity.SysSmsLog) (err error) {
	if in.Ip == "" {
		err = errs.New(ierrs.GenericParameterRequired("IP"))
		return
	}

	// 修改
	if in.Id != "" {
		if _, err = dao.SysSmsLog.Ctx(ctx).WherePri(in.Id).Data(in).Update(); err != nil {
			err = errs.Wrap(ierrs.GenericUpdateFailed("短信记录"), err)
			return
		}
	}

	// 新增
	in.Id = guid.S()
	if _, err = dao.SysSmsLog.Ctx(ctx).Data(in).OmitEmptyData().Insert(); err != nil {
		err = errs.Wrap(ierrs.GenericCreateFailed("短信记录"), err)
	}
	return
}

// 删除
func (s *sSysSmsLog) Delete(ctx context.Context, in *basedto.IdsInp) (err error) {
	if _, err = dao.SysSmsLog.Ctx(ctx).WhereIn(dao.SysSmsLog.Columns().Id, in.Ids).Delete(); err != nil {
		err = errs.Wrap(ierrs.GenericDeleteFailed("短信记录"), err)
	}
	return
}

// 获取指定字典类型信息
func (s *sSysSmsLog) Detail(ctx context.Context, in *basedto.IdInp) (res *entity.SysSmsLog, err error) {
	if err = dao.SysSmsLog.Ctx(ctx).WherePri(in.Id).Scan(&res); err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("短信记录"), err)
		return
	}
	return
}

// 获取列表
func (s *sSysSmsLog) ListOrPage(ctx context.Context, in *systemdto.SmsLogQueryInp) (list []*entity.SysSmsLog, totalCount int, err error) {
	mod := dao.SysSmsLog.Ctx(ctx)
	cols := dao.SysSmsLog.Columns()

	if in.Phone != "" {
		mod = mod.WhereLike(cols.Phone, iorm.Like(in.Phone))
	}

	if in.Ip != "" {
		mod = mod.Where(cols.Ip, in.Ip)
	}

	if in.Event != "" {
		mod = mod.Where(cols.Event, in.Event)
	}

	if in.Status != nil {
		mod = mod.Where(cols.Status, *in.Status)
	}

	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}
	mod = mod.OrderDesc(cols.CreatedAt)

	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}
	if err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("短信记录"), err)
	}
	return
}
