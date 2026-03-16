package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/internal/library/iplocation"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"
	"iTi-FrameGo/utility/util"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysBlackList struct {
	sync.RWMutex
	list map[string]struct{}
}

func NewSysBlackList() *sSysBlackList {
	return &sSysBlackList{
		list: make(map[string]struct{}),
	}
}

func init() {
	service.RegisterSysBlackList(NewSysBlackList())
}

// Edit 修改/新增
func (s *sSysBlackList) CreateOrEdit(ctx context.Context, in *entity.SysBlacklist) (err error) {
	if in.Ip == "" {
		err = errs.New(ierrs.GenericParameterRequired("IP"))
		return
	}

	// 修改
	if in.Id != "" {
		_, err = dao.SysBlacklist.Ctx(ctx).
			WherePri(in.Id).
			Data(in).
			Update()
		if err != nil {
			err = errs.Wrap(ierrs.GenericUpdateFailed("黑名单"), err)
		}
		return
	}

	// 新增
	in.Id = guid.S()
	_, err = dao.SysBlacklist.Ctx(ctx).Data(in).OmitEmptyData().Insert()
	if err != nil {
		err = errs.Wrap(ierrs.GenericCreateFailed("黑名单"), err)
	}
	return
}

// Delete 删除
func (s *sSysBlackList) Delete(ctx context.Context, in *basedto.IdsInp) (err error) {
	_, err = dao.SysBlacklist.Ctx(ctx).WhereIn(dao.SysBlacklist.Columns().Id, in.Ids).Delete()
	if err != nil {
		err = errs.Wrap(ierrs.GenericDeleteFailed("黑名单"), err)
	}
	return
}

// Status 更新状态
func (s *sSysBlackList) Status(ctx context.Context, in *systemdto.BlacklistStatusInp) (err error) {
	// 修改
	_, err = dao.SysBlacklist.Ctx(ctx).WherePri(in.Id).Data(dao.SysBlacklist.Columns().Status, in.Status).Update()
	if err != nil {
		err = errs.Wrap(ierrs.GenericUpdateFailed("黑名单状态"), err)
	}
	return
}

// 获取指定信息
func (s *sSysBlackList) Detail(ctx context.Context, in *basedto.IdInp) (res *entity.SysBlacklist, err error) {
	err = dao.SysBlacklist.Ctx(ctx).WherePri(in.Id).Scan(&res)
	if err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("黑名单详情"), err)
		return
	}
	if res == nil {
		err = errs.New(ierrs.ErrSysBlacklistNotFound)
	}
	return
}

// List 获取列表
func (s *sSysBlackList) ListOrPage(ctx context.Context, in *systemdto.BlacklistListInp) (list []*entity.SysBlacklist, totalCount int, err error) {
	mod := dao.SysBlacklist.Ctx(ctx)
	cols := dao.SysBlacklist.Columns()

	if in.Ip != "" {
		mod = mod.WhereLike(cols.Ip, iorm.Like(in.Ip))
	}

	if in.Desc != "" {
		mod = mod.WhereLike(cols.Desc, iorm.Like(in.Desc))
	}

	if in.Status != nil {
		mod = mod.Where(cols.Status, *in.Status)
	}

	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, gtime.New(in.CreatedAt[0]), gtime.New(in.CreatedAt[1]))
	}
	mod = mod.OrderDesc(cols.CreatedAt)
	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}
	if err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("黑名单列表"), err)
	}
	return
}

// Load 加载黑名单
func (s *sSysBlackList) Load(ctx context.Context) {
	s.RLock()
	defer s.RUnlock()

	s.list = make(map[string]struct{})

	array, err := dao.SysBlacklist.Ctx(ctx).
		Fields(dao.SysBlacklist.Columns().Ip).
		Where(dao.SysBlacklist.Columns().Status, consts.StatusEnabled).
		Array()
	if err != nil {
		g.Log().Errorf(ctx, "load blacklist fail:%+v", err)
		return
	}

	for _, v := range array {
		list := util.IpFilterStrategy(v.String())
		if len(list) > 0 {
			for k := range list {
				s.list[k] = struct{}{}
			}
		}
	}
}

// VerifyRequest 验证请求的访问IP是否在黑名单，如果存在则返回错误
func (s *sSysBlackList) VerifyRequest(r *ghttp.Request) (err error) {
	if len(s.list) == 0 {
		return
	}

	if _, ok := s.list[iplocation.GetClientIp(r)]; ok {
		err = errs.New(ierrs.ErrSysBlacklistBlocked)
		return
	}
	return
}
