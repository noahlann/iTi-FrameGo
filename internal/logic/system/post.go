package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysPost struct{}

func NewSysPost() *sSysPost {
	return &sSysPost{}
}

func init() {
	service.RegisterSysPost(NewSysPost())
}

// ListOrPage 获取岗位列表或分页
func (s *sSysPost) ListOrPage(ctx context.Context, in *systemdto.PostQueryInp) (list []*entity.SysPost, totalCount int, err error) {
	mod := dao.SysPost.Ctx(ctx)
	cols := dao.SysPost.Columns()

	// 关键字搜索
	if in.Keyword != "" {
		mod = mod.WhereLike(cols.Name, iorm.Like(in.Keyword))
	}

	// 岗位名称
	if in.Name != "" {
		mod = mod.WhereLike(cols.Name, iorm.Like(in.Name))
	}

	// 状态
	if in.Status != nil {
		mod = mod.Where(cols.Status, *in.Status)
	}

	// 创建时间范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, gtime.New(in.CreatedAt[0]), gtime.New(in.CreatedAt[1]))
	}

	// 排序
	mod = mod.Order(cols.Sort + " ASC," + cols.CreatedAt + " DESC")

	// 分页或列表
	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}
	if err != nil {
		return nil, 0, errs.Wrap(ierrs.ErrSysPostQueryFailed, err)
	}

	return
}

// Detail 获取岗位详情
func (s *sSysPost) Detail(ctx context.Context, id string) (res *systemdto.PostDetailModel, err error) {
	var post *entity.SysPost
	err = dao.SysPost.Ctx(ctx).WherePri(id).Scan(&post)
	if err != nil {
		return nil, errs.Wrap(ierrs.ErrSysPostQueryFailed, err)
	}
	if post == nil {
		return nil, errs.New(ierrs.ErrSysPostNotFound)
	}

	res = &systemdto.PostDetailModel{
		SysPost: post,
	}

	// 统计岗位人数
	count, _ := dao.SysUserPost.Ctx(ctx).Where(dao.SysUserPost.Columns().PostId, id).Count()
	res.UserCount = count

	return
}

// Create 创建岗位
func (s *sSysPost) Create(ctx context.Context, in *systemdto.PostCreateInp) error {
	// 检查岗位名称是否重复
	exists, err := dao.SysPost.Ctx(ctx).
		Where(dao.SysPost.Columns().Name, in.Name).
		Exist()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysPostNameCheckFailed, err)
	}
	if exists {
		return errs.New(ierrs.ErrSysPostNameExists)
	}

	// 构建岗位数据
	post := &do.SysPost{
		Id:     guid.S(),
		Name:   in.Name,
		Sort:   in.Sort,
		Status: consts.StatusEnabled,
		Desc:   in.Desc,
	}

	if in.Status != nil {
		post.Status = in.Status
	}

	// 插入数据
	_, err = dao.SysPost.Ctx(ctx).Data(post).Insert()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysPostCreateFailed, err)
	}

	return nil
}

// Update 更新岗位
func (s *sSysPost) Update(ctx context.Context, in *systemdto.PostUpdateInp) error {
	// 检查岗位是否存在
	exists, err := dao.SysPost.Ctx(ctx).WherePri(in.Id).Exist()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysPostCheckFailed, err)
	}
	if !exists {
		return errs.New(ierrs.ErrSysPostNotFound)
	}

	// 检查岗位名称是否重复
	if in.Name != nil {
		exists, err := dao.SysPost.Ctx(ctx).
			Where(dao.SysPost.Columns().Name, *in.Name).
			WhereNot(dao.SysPost.Columns().Id, in.Id).
			Exist()
		if err != nil {
			return errs.Wrap(ierrs.ErrSysPostNameCheckFailed, err)
		}
		if exists {
			return errs.New(ierrs.ErrSysPostNameExists)
		}
	}

	// 更新岗位
	_, err = dao.SysPost.Ctx(ctx).Data(in).WherePri(in.Id).OmitNil().Update()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysPostUpdateFailed, err)
	}
	return nil
}

// Delete 删除岗位
func (s *sSysPost) Delete(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return errs.New(ierrs.ErrSysPostDeleteSelectionReq)
	}

	return dao.SysPost.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, id := range ids {
			// 检查是否有用户
			hasUsers, err := dao.SysUserPost.Ctx(ctx).
				Where(dao.SysUserPost.Columns().PostId, id).
				Exist()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysPostUsersCheckFailed, err)
			}
			if hasUsers {
				return errs.New(ierrs.ErrSysPostUsersExists)
			}

			// 删除岗位
			_, err = dao.SysPost.Ctx(ctx).TX(tx).WherePri(id).Delete()
			if err != nil {
				return errs.Wrap(ierrs.ErrSysPostDeleteFailed, err)
			}
		}
		return nil
	})
}

// Status 更新岗位状态
func (s *sSysPost) Status(ctx context.Context, in *systemdto.PostStatusInp) error {
	_, err := dao.SysPost.Ctx(ctx).
		Data(dao.SysPost.Columns().Status, in.Status).
		WherePri(in.Id).
		Update()
	if err != nil {
		return errs.Wrap(ierrs.ErrSysPostStatusUpdateFailed, err)
	}
	return nil
}
