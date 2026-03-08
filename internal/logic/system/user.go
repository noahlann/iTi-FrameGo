package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/apidto"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/commondto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/crypto"
	"slices"

	"github.com/gogf/gf/v2/container/glist"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
	"github.com/gogf/gf/v2/util/gutil"
)

type sSysUser struct{}

func NewSysUser() *sSysUser {
	return &sSysUser{}
}

func init() {
	service.RegisterSysUser(NewSysUser())

	// 注册用户加载器到 token 包（用于 Session 懒加载机制）
	token.SetFullUserLoader(func(ctx context.Context, userId string) (*model.FullUserModel, error) {
		return service.SysUser().GetFullUser(ctx, userId, model.FullUserOption{WithAttributes: true})
	})
}

func (s *sSysUser) CheckDuplicated(ctx context.Context, user *systemdto.UserCheckDuplicatedInp) (err error) {
	var (
		cols            = dao.SysUser.Columns()
		userType string = user.Type
	)
	if !gutil.IsEmpty(user.Id) {
		// 编辑
		if gutil.IsEmpty(user.Type) {
			var tmpUser *entity.SysUser
			if err = dao.SysUser.Ctx(ctx).
				Fields(dao.SysUser.Columns().Type).
				WherePri(user.Id).
				Scan(&tmpUser); err != nil {
				return err
			}
			userType = tmpUser.Type
		} else {
			userType = user.Type
		}

	}

	exists, err := dao.SysUser.Ctx(ctx).
		WhereOr(cols.Username, user.Username).
		WhereOr(cols.Email, user.Email).
		WhereOr(cols.Phone, user.Phone).
		Where(cols.Type, userType).
		WherePri(user.Id).
		OmitNilWhere().
		Exist()
	if err != nil {
		return err
	}
	if exists {
		return gerror.NewCode(consts.ErrUserUsernameExists)
	}
	return nil
}

func (s *sSysUser) hashPassword(ctx context.Context, password string) string {
	var pwd string
	if gutil.IsEmpty(password) {
		cfg, err := config.GetAuth(ctx)
		if err != nil {
			pwd = "123456" // 默认密码
		} else {
			pwd = cfg.DefaultPassword
		}
	} else {
		pwd = password
	}
	pwd, _ = crypto.HashPassword(pwd)
	return pwd
}

func (s *sSysUser) Create(ctx context.Context, in *systemdto.UserCreateInp) (err error) {
	user := in.SysUser
	if user.Id != "" {
		user.Id = ""
	}

	// 检查重复性
	if err = s.CheckDuplicated(ctx, &systemdto.UserCheckDuplicatedInp{
		Id:       user.Id,
		Type:     user.Type,
		Username: &user.Username,
		Phone:    &user.Phone,
		Email:    &user.Email,
	}); err != nil {
		return err
	}

	// 设置默认密码
	user.Password = s.hashPassword(ctx, user.Password)

	var userDo *do.SysUser
	if err = gconv.Struct(user, userDo); err != nil {
		return err
	}

	// 事务保证
	return dao.SysUser.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 插入用户数据
		if _, err := dao.SysUser.Ctx(ctx).TX(tx).
			Data(userDo).
			OmitNilData().
			Insert(); err != nil {
			return err
		}
		// 关联关系
		// in.Roles
		var (
			roleIds = in.Roles
			deptIds = in.Depts
			postIds = in.Posts
		)

		// 获取默认配置
		authCfg, err := config.GetAuth(ctx)
		if err == nil {
			if len(roleIds) == 0 {
				roleIds = authCfg.DefaultUserRoleIds
			}
			if len(deptIds) == 0 {
				deptIds = authCfg.DefaultUserDepts
			}
			if len(postIds) == 0 {
				postIds = authCfg.DefaultUserPosts
			}
		}
		userRoles := glist.NewT[*do.SysUserRole]()
		for _, roleId := range roleIds {
			userRoles.PushBack(&do.SysUserRole{
				UserId: userDo.Id,
				RoleId: roleId,
			})
		}
		if _, err = dao.SysUserRole.Ctx(ctx).TX(tx).Data(userRoles).Insert(); err != nil {
			return err
		}
		// in.Depts
		userDepts := glist.NewT[*do.SysUserDept]()
		for _, id := range deptIds {
			userDepts.PushBack(&do.SysUserDept{
				UserId: userDo.Id,
				DeptId: id,
			})
		}
		if _, err = dao.SysUserDept.Ctx(ctx).TX(tx).Data(userDepts).Insert(); err != nil {
			return err
		}
		// in.Posts
		userPosts := glist.NewT[*do.SysUserPost]()
		for _, id := range postIds {
			userPosts.PushBack(&do.SysUserPost{
				UserId: userDo.Id,
				PostId: id,
			})
		}
		if _, err = dao.SysUserPost.Ctx(ctx).TX(tx).Data(userPosts).Insert(); err != nil {
			return err
		}
		return nil
	})
}

func (s *sSysUser) Update(ctx context.Context, in *systemdto.UserUpdateInp) (err error) {
	if in.Id == "" {
		return gerror.NewCode(gcode.CodeInvalidParameter)
	}

	// 检查重复性
	if err = s.CheckDuplicated(ctx, &systemdto.UserCheckDuplicatedInp{
		Id:       in.Id,
		Type:     gconv.String(in.Type),
		Username: in.Username,
		Phone:    in.Phone,
		Email:    in.Email,
	}); err != nil {
		return err
	}

	// 修改密码
	if !gutil.IsEmpty(in.Password) {
		pwd := s.hashPassword(ctx, *in.Password)
		in.Password = &pwd
	}

	var userDo *do.SysUser
	if err = gconv.Struct(in, &userDo); err != nil {
		return
	}

	return dao.SysUser.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 更新用户数据，存在则更新
		if _, err := dao.SysUser.Ctx(ctx).TX(tx).Data(userDo).
			WherePri(userDo.Id).
			OmitNil().
			Update(); err != nil {
			return err
		}

		// 更新关系
		// 旧列表存在但新列表不存在 Delete
		// 新列表存在但旧列表不存在 Insert

		// roles
		if err = s.UpdateUserRoles(ctx, tx, gconv.String(userDo.Id), in.Roles); err != nil {
			return err
		}
		// depts
		if err = s.UpdateUserDepts(ctx, tx, gconv.String(userDo.Id), in.Depts); err != nil {
			return err
		}
		// posts
		if err = s.UpdateUserPosts(ctx, tx, gconv.String(userDo.Id), in.Posts); err != nil {
			return err
		}

		return nil
	})
}

func (s *sSysUser) ListOrPage(ctx context.Context, in *systemdto.SysUserQueryInp) (res *systemdto.UserListModel, totalCount int, err error) {
	var (
		mods = dao.SysUser.Ctx(ctx)
		cols = dao.SysUser.Columns()
	)
	// 过滤Where的 empty 值
	mods = mods.OmitEmptyWhere().OmitNilWhere()
	if in.Keyword != "" {
		// 通过关键字搜索(like) username|phone|email|realname
		if !gutil.IsEmpty(in.Username) {
			mods = mods.WhereOrLike(cols.Username, iorm.Like(in.Username))
		}
		if !gutil.IsEmpty(in.Phone) {
			mods = mods.WhereOrLike(cols.Phone, iorm.Like(in.Phone))
		}
		if !gutil.IsEmpty(in.Email) {
			mods = mods.WhereOrLike(cols.Email, iorm.Like(in.Email))
		}
		if !gutil.IsEmpty(in.Realname) {
			mods = mods.WhereOrLike(cols.Realname, iorm.Like(in.Realname))
		}
	} else {
		// 其它参数
		if !gutil.IsEmpty(in.Username) {
			mods = mods.WhereLike(cols.Username, iorm.Like(in.Username))
		}
		if !gutil.IsEmpty(in.Phone) {
			mods = mods.WhereLike(cols.Phone, iorm.Like(in.Phone))
		}
		if !gutil.IsEmpty(in.Email) {
			mods = mods.WhereLike(cols.Email, iorm.Like(in.Email))
		}
		if !gutil.IsEmpty(in.Realname) {
			mods = mods.WhereLike(cols.Realname, iorm.Like(in.Realname))
		}
	}
	// status|time-range|gender
	mods = mods.Where(cols.Status, *in.Status).
		Where(cols.Gender, in.Gender)
	if len(in.CreatedAt) > 1 {
		mods = mods.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}
	// 是否分页
	var list []*entity.SysUser
	if in.Pagination() {
		err = mods.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mods.Limit(consts.DefaultLimit).Scan(&list)
	}
	res = new(systemdto.UserListModel)
	res.List = list
	return
}

func (s *sSysUser) Delete(ctx context.Context, in *basedto.IdsInp) (err error) {
	return dao.SysUser.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 清理用户关联关系
		if _, err = dao.SysUserRole.Ctx(ctx).TX(tx).
			WhereIn(dao.SysUserRole.Columns().UserId, in.Ids).
			Delete(); err != nil {
			return err
		}
		if _, err = dao.SysUserDept.Ctx(ctx).TX(tx).
			WhereIn(dao.SysUserDept.Columns().UserId, in.Ids).
			Delete(); err != nil {
			return err
		}
		if _, err = dao.SysUserPost.Ctx(ctx).TX(tx).
			WhereIn(dao.SysUserPost.Columns().UserId, in.Ids).
			Delete(); err != nil {
			return err
		}

		// 删除用户
		_, err = dao.SysUser.Ctx(ctx).TX(tx).WhereIn(dao.SysUser.Columns().Id, in.Ids).Delete()
		return err
	})
}

// 重置或修改密码
func (s *sSysUser) ResetOrModifyPassword(ctx context.Context, in *apidto.ResetOrModifyPasswordInp) (newPassword string, err error) {
	// 检查用户存在性
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Scan(&user); err != nil {
		return
	}
	if user == nil {
		return "", gerror.NewCode(consts.ErrUserNotFound)
	}

	if !gutil.IsEmpty(in.Code) {
		// 验证码不为空，则需要进行验证
		if !gutil.IsEmpty(in.Phone) {
			// 手机验证码
			if err = service.SysSms().VerifyCode(ctx, &commondto.VerifySmsCodeInp{
				Event: consts.SmsTemplateResetPwd,
				Phone: *in.Phone,
				Code:  *in.Code,
			}); err != nil {
				return
			}
		} else if !gutil.IsEmpty(in.Email) {
			// 邮箱验证码
			if err = service.SysEms().VerifyCode(ctx, &commondto.VerifyEmsCodeInp{
				Event: consts.SmsTemplateResetPwd,
				Email: *in.Email,
				Code:  *in.Code,
			}); err != nil {
				return
			}
		}
	}
	if !gutil.IsEmpty(in.OldPassword) {
		// 旧密码不为空，则需要进行验证
		if ok, err := crypto.VerifyPassword(*in.OldPassword, user.Password); err != nil {
			return "", err
		} else if !ok {
			return "", gerror.NewCode(consts.ErrUserPasswordErr)
		}
	}
	// 验证码和旧密码同时为空，不允许修改密码
	if gutil.IsEmpty(in.Code) && gutil.IsEmpty(in.OldPassword) {
		return "", gerror.NewCode(gcode.CodeInvalidParameter)
	}
	if gutil.IsEmpty(in.NewPassword) {
		// 自动生成新密码
		newPassword = s.hashPassword(ctx, grand.S(16, true))
	} else {
		newPassword = s.hashPassword(ctx, *in.NewPassword)
	}

	_, err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Data(dao.SysUser.Columns().Password, newPassword).Update()
	return
}

func (s *sSysUser) BindPhone(ctx context.Context, in *apidto.PhoneCodeInp) (err error) {
	// 检查用户存在性
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Scan(&user); err != nil {
		return
	}
	if user == nil {
		return gerror.NewCode(consts.ErrUserNotFound)
	}
	// 检查验证码
	if err = service.SysSms().VerifyCode(ctx, &commondto.VerifySmsCodeInp{
		Event: consts.SmsTemplateResetPwd,
		Phone: in.Phone,
		Code:  in.Code,
	}); err != nil {
		return
	}
	// 检查用户是否已绑定
	if user.Phone != "" {
		return gerror.NewCode(consts.ErrUserPhoneBindExists)
	}
	// 检查是否重复
	if exists, err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Phone, in.Phone).Exist(); err != nil {
		return err
	} else if exists {
		return gerror.NewCode(consts.ErrUserPhoneDuplicated)
	}

	// 修改
	_, err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Data(dao.SysUser.Columns().Phone, in.Phone).Update()
	return
}

func (s *sSysUser) BindEmail(ctx context.Context, in *apidto.EmailCodeInp) (err error) {
	// 检查用户存在性
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Scan(&user); err != nil {
		return
	}
	if user == nil {
		return gerror.NewCode(consts.ErrUserNotFound)
	}
	// 检查验证码
	if err = service.SysEms().VerifyCode(ctx, &commondto.VerifyEmsCodeInp{
		Event: consts.SmsTemplateResetPwd,
		Email: in.Email,
		Code:  in.Code,
	}); err != nil {
		return
	}
	// 检查用户是否已绑定
	if user.Email != "" {
		return gerror.NewCode(consts.ErrUserEmailBindExists)
	}
	// 检查是否重复
	if exists, err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Email, in.Email).Exist(); err != nil {
		return err
	} else if exists {
		return gerror.NewCode(consts.ErrUserEmailDuplicated)
	}

	// 修改
	_, err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Data(dao.SysUser.Columns().Email, in.Email).Update()
	return
}

func (s *sSysUser) BindSocial(ctx context.Context, in *apidto.BindSocialInp) (err error) {
	// 检查用户存在性
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Scan(&user); err != nil {
		return
	}
	if user == nil {
		return gerror.NewCode(consts.ErrUserNotFound)
	}
	// 检查社交账号存在性
	var userSocial *entity.SysUserSocial
	if err = dao.SysUserSocial.Ctx(ctx).
		Where(dao.SysUserSocial.Columns().UserId, in.Id).
		Where(dao.SysUserSocial.Columns().Provider, in.Provider).
		Scan(&userSocial); err != nil {
		return
	}
	if userSocial != nil {
		return gerror.NewCode(consts.ErrUserSocialExists)
	}
	// 社交登录，换取token，获取用户信息，绑定社交信息
	return
}

// 获取完整用户信息
func (s *sSysUser) GetFullUser(ctx context.Context, userOrId any, options ...model.FullUserOption) (ret *model.FullUserModel, err error) {
	ret = new(model.FullUserModel)

	// 解析选项
	opt := model.FullUserOption{}
	if len(options) > 0 {
		opt = options[0]
	}

	switch w := userOrId.(type) {
	case string:
		// 用户主表数据
		err = dao.SysUser.Ctx(ctx).WherePri(w).Scan(&ret)
		if err != nil {
			err = gerror.Wrap(err, "查询用户数据失败")
			return
		}
	case *entity.SysUser:
		gconv.Struct(w, ret)
	}

	// 用户的获取关联关系 dept role

	// 通过 LeftJoin 联表查询角色列表
	// sys_user_role LeftJoin sys_role
	// LeftJoin(table, alias, condition) 三参数形式直接指定表别名
	err = dao.SysUserRole.Ctx(ctx).
		LeftJoin(dao.SysRole.Table(), "r", dao.SysUserRole.Table()+"."+dao.SysUserRole.Columns().RoleId+"=r."+dao.SysRole.Columns().Id).
		Fields("r.*").
		Where(dao.SysUserRole.Columns().UserId, ret.Id).
		Scan(&ret.Roles)
	if err != nil {
		err = gerror.Wrap(err, "查询用户角色信息失败")
		return
	}

	// 通过 LeftJoin 联表查询部门列表
	// sys_user_dept LeftJoin sys_dept
	err = dao.SysUserDept.Ctx(ctx).
		LeftJoin(dao.SysDept.Table(), "d", dao.SysUserDept.Table()+"."+dao.SysUserDept.Columns().DeptId+"=d."+dao.SysDept.Columns().Id).
		Fields("d.*").
		Where(dao.SysUserDept.Columns().UserId, ret.Id).
		Scan(&ret.Depts)
	if err != nil {
		err = gerror.Wrap(err, "查询用户部门信息失败")
		return
	}

	// 通过 LeftJoin 联表查询岗位列表
	// sys_user_post LeftJoin sys_post
	err = dao.SysUserPost.Ctx(ctx).
		LeftJoin(dao.SysPost.Table(), "p", dao.SysUserPost.Table()+"."+dao.SysUserPost.Columns().PostId+"=p."+dao.SysPost.Columns().Id).
		Fields("p.*").
		Where(dao.SysUserPost.Columns().UserId, ret.Id).
		Scan(&ret.Posts)
	if err != nil {
		err = gerror.Wrap(err, "查询用户岗位信息失败")
		return
	}

	// 通过 user_id 联表查询社交列表
	err = dao.SysUserSocial.Ctx(ctx).
		Where(dao.SysUserSocial.Columns().UserId, ret.Id).
		Scan(&ret.Socials)
	if err != nil {
		err = gerror.Wrap(err, "查询用户社交信息失败")
		return
	}

	// 获取用户的所有角色（含继承）
	directRoleIds := make([]string, 0, len(ret.Roles))
	for _, role := range ret.Roles {
		directRoleIds = append(directRoleIds, role.Id)
	}

	// 通过角色继承功能获取所有角色（包括祖先角色）
	allRoles, err := service.SysRole().GetAllRolesByIds(ctx, directRoleIds)
	if err != nil {
		err = gerror.Wrap(err, "查询角色继承信息失败")
		return
	}

	// 构建角色ID列表和角色代码列表
	var roleIds []string
	var roleCodes []string
	for _, role := range allRoles {
		if !slices.Contains(roleIds, role.Id) {
			roleIds = append(roleIds, role.Id)
		}
		if role.Code != "" && !slices.Contains(roleCodes, role.Code) {
			roleCodes = append(roleCodes, role.Code)
		}
	}

	// 更新 ret.Roles 为完整的角色列表（包含继承的角色）
	ret.Roles = allRoles

	// 构建部门ID列表
	var deptIds []string
	for _, dept := range ret.Depts {
		if !slices.Contains(deptIds, dept.Id) {
			deptIds = append(deptIds, dept.Id)
		}
	}
	// 构建岗位ID列表
	var postIds []string
	for _, post := range ret.Posts {
		if !slices.Contains(postIds, post.Id) {
			postIds = append(postIds, post.Id)
		}
	}

	ret.RoleIds = roleIds
	ret.RoleCodes = roleCodes
	ret.DeptIds = deptIds
	ret.PostIds = postIds

	// 可选加载用户属性
	if opt.WithAttributes {
		ret.Attributes, err = service.SysUserAttribute().GetUserAttributes(ctx, ret.Id)
		if err != nil {
			err = gerror.Wrap(err, "查询用户属性信息失败")
			return
		}
	}

	return
}
