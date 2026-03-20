package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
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
	"iTi-FrameGo/utility/errs"
	"slices"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
	"github.com/gogf/gf/v2/util/guid"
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
		cols     = dao.SysUser.Columns()
		userType = user.Type
	)
	if gutil.IsEmpty(userType) {
		userType = consts.DefaultUserType
	}
	if !gutil.IsEmpty(user.Id) {
		if gutil.IsEmpty(user.Type) {
			var tmpUser *entity.SysUser
			if err = dao.SysUser.Ctx(ctx).
				Fields(cols.Type).
				WherePri(user.Id).
				Scan(&tmpUser); err != nil {
				return errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
			}
			if tmpUser != nil {
				userType = tmpUser.Type
			}
		}
	}

	checkExists := func(field string, value *string) (bool, error) {
		if value == nil || gutil.IsEmpty(*value) {
			return false, nil
		}
		m := dao.SysUser.Ctx(ctx).Where(cols.Type, userType).Where(field, *value)
		if !gutil.IsEmpty(user.Id) {
			m = m.WhereNot(cols.Id, user.Id)
		}
		return m.Exist()
	}

	if exists, err := checkExists(cols.Username, user.Username); err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
	} else if exists {
		return errs.New(ierrs.ErrUserUsernameExists)
	}
	if exists, err := checkExists(cols.Phone, user.Phone); err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
	} else if exists {
		return errs.New(ierrs.ErrUserPhoneDuplicated)
	}
	if exists, err := checkExists(cols.Email, user.Email); err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
	} else if exists {
		return errs.New(ierrs.ErrUserEmailDuplicated)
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
	if user.Id == "" {
		user.Id = guid.S()
	}
	if user.Type == "" {
		user.Type = consts.DefaultUserType
	}

	// 检查重复性
	if err = s.CheckDuplicated(ctx, &systemdto.UserCheckDuplicatedInp{
		Id:       user.Id,
		Type:     user.Type,
		Username: &user.Username,
		Phone:    &user.Phone,
		Email:    &user.Email,
	}); err != nil {
		return errs.WrapIfNoCode(ierrs.GenericCreateFailed("用户"), err)
	}

	// 设置默认密码
	user.Password = s.hashPassword(ctx, user.Password)

	var userDo *do.SysUser
	if err = gconv.Struct(user, &userDo); err != nil {
		return errs.Wrap(ierrs.GenericConvertFailed("用户数据"), err)
	}

	// 事务保证
	return dao.SysUser.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 插入用户数据
		if _, err := dao.SysUser.Ctx(ctx).TX(tx).
			Data(userDo).
			OmitNilData().
			Insert(); err != nil {
			return errs.Wrap(ierrs.GenericCreateFailed("用户"), err)
		}

		roleIds, deptIds, postIds := s.resolveUserRelationIDs(ctx, in.Roles, in.Depts, in.Posts)
		if err = s.applyUserRelations(ctx, tx, user.Id, roleIds, deptIds, postIds); err != nil {
			return errs.WrapIfNoCode(ierrs.GenericCreateFailed("用户"), err)
		}
		return nil
	})
}

func (s *sSysUser) Update(ctx context.Context, in *systemdto.UserUpdateInp) (err error) {
	if in.Id == "" {
		return errs.New(ierrs.ErrUserIdRequired)
	}

	// 检查重复性
	if err = s.CheckDuplicated(ctx, &systemdto.UserCheckDuplicatedInp{
		Id:       in.Id,
		Type:     gconv.String(in.Type),
		Username: in.Username,
		Phone:    in.Phone,
		Email:    in.Email,
	}); err != nil {
		return errs.WrapIfNoCode(ierrs.GenericUpdateFailed("用户"), err)
	}

	// 修改密码
	if !gutil.IsEmpty(in.Password) {
		pwd := s.hashPassword(ctx, *in.Password)
		in.Password = &pwd
	}

	var userDo *do.SysUser
	if err = gconv.Struct(in, &userDo); err != nil {
		return errs.Wrap(ierrs.GenericConvertFailed("用户数据"), err)
	}

	return dao.SysUser.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 更新用户数据，存在则更新
		if _, err := dao.SysUser.Ctx(ctx).TX(tx).Data(userDo).
			WherePri(userDo.Id).
			OmitNil().
			Update(); err != nil {
			return errs.Wrap(ierrs.GenericUpdateFailed("用户"), err)
		}

		// 更新关系
		// 旧列表存在但新列表不存在 Delete
		// 新列表存在但旧列表不存在 Insert

		// roles
		if err = s.UpdateUserRoles(ctx, tx, gconv.String(userDo.Id), in.Roles); err != nil {
			return errs.WrapIfNoCode(ierrs.GenericUpdateFailed("用户"), err)
		}
		// depts
		if err = s.UpdateUserDepts(ctx, tx, gconv.String(userDo.Id), in.Depts); err != nil {
			return errs.WrapIfNoCode(ierrs.GenericUpdateFailed("用户"), err)
		}
		// posts
		if err = s.UpdateUserPosts(ctx, tx, gconv.String(userDo.Id), in.Posts); err != nil {
			return errs.WrapIfNoCode(ierrs.GenericUpdateFailed("用户"), err)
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
	mods = mods.Where(cols.Status, gconv.Int(in.Status)).
		Where(cols.Gender, in.Gender)
	if len(in.CreatedAt) > 1 {
		mods = mods.WhereBetween(cols.CreatedAt, in.CreatedAt[0], in.CreatedAt[1])
	}
	mods = mods.OmitNilWhere()
	// 是否分页
	var list []*entity.SysUser
	if in.Pagination() {
		err = mods.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mods.Limit(consts.DefaultLimit).Scan(&list)
	}
	if err != nil {
		return nil, 0, errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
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
			return errs.Wrap(ierrs.GenericDeleteFailed("用户"), err)
		}
		if _, err = dao.SysUserDept.Ctx(ctx).TX(tx).
			WhereIn(dao.SysUserDept.Columns().UserId, in.Ids).
			Delete(); err != nil {
			return errs.Wrap(ierrs.GenericDeleteFailed("用户"), err)
		}
		if _, err = dao.SysUserPost.Ctx(ctx).TX(tx).
			WhereIn(dao.SysUserPost.Columns().UserId, in.Ids).
			Delete(); err != nil {
			return errs.Wrap(ierrs.GenericDeleteFailed("用户"), err)
		}

		// 删除用户
		_, err = dao.SysUser.Ctx(ctx).TX(tx).WhereIn(dao.SysUser.Columns().Id, in.Ids).Delete()
		if err != nil {
			return errs.Wrap(ierrs.GenericDeleteFailed("用户"), err)
		}
		return nil
	})
}

// 重置或修改密码
func (s *sSysUser) ResetOrModifyPassword(ctx context.Context, in *apidto.ResetOrModifyPasswordInp) (newPassword string, err error) {
	// 检查用户存在性
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Scan(&user); err != nil {
		return "", errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
	}
	if user == nil {
		return "", errs.New(ierrs.ErrUserNotFound)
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
			return "", errs.Wrap(ierrs.GenericUpdateFailed("用户密码"), err)
		} else if !ok {
			return "", errs.New(ierrs.ErrUserPasswordErr)
		}
	}
	// 验证码和旧密码同时为空，不允许修改密码
	if gutil.IsEmpty(in.Code) && gutil.IsEmpty(in.OldPassword) {
		return "", errs.New(ierrs.ErrUserPasswordVerifyReq)
	}
	if gutil.IsEmpty(in.NewPassword) {
		// 自动生成新密码
		newPassword = s.hashPassword(ctx, grand.S(16, true))
	} else {
		newPassword = s.hashPassword(ctx, *in.NewPassword)
	}

	_, err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Data(dao.SysUser.Columns().Password, newPassword).Update()
	if err != nil {
		return "", errs.Wrap(ierrs.GenericUpdateFailed("用户密码"), err)
	}
	return
}

func (s *sSysUser) BindPhone(ctx context.Context, in *apidto.PhoneCodeInp) (err error) {
	// 检查用户存在性
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Scan(&user); err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
	}
	if user == nil {
		return errs.New(ierrs.ErrUserNotFound)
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
		return errs.New(ierrs.ErrUserPhoneBindExists)
	}
	// 检查是否重复
	if exists, err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Phone, in.Phone).Exist(); err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
	} else if exists {
		return errs.New(ierrs.ErrUserPhoneDuplicated)
	}

	// 修改
	_, err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Data(dao.SysUser.Columns().Phone, in.Phone).Update()
	if err != nil {
		return errs.Wrap(ierrs.GenericUpdateFailed("用户手机号绑定"), err)
	}
	return
}

func (s *sSysUser) BindEmail(ctx context.Context, in *apidto.EmailCodeInp) (err error) {
	// 检查用户存在性
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Scan(&user); err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
	}
	if user == nil {
		return errs.New(ierrs.ErrUserNotFound)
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
		return errs.New(ierrs.ErrUserEmailBindExists)
	}
	// 检查是否重复
	if exists, err := dao.SysUser.Ctx(ctx).Where(dao.SysUser.Columns().Email, in.Email).Exist(); err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
	} else if exists {
		return errs.New(ierrs.ErrUserEmailDuplicated)
	}

	// 修改
	_, err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Data(dao.SysUser.Columns().Email, in.Email).Update()
	if err != nil {
		return errs.Wrap(ierrs.GenericUpdateFailed("用户邮箱绑定"), err)
	}
	return
}

func (s *sSysUser) BindSocial(ctx context.Context, in *apidto.BindSocialInp) (err error) {
	// 检查用户存在性
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Scan(&user); err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
	}
	if user == nil {
		return errs.New(ierrs.ErrUserNotFound)
	}
	// 检查社交账号存在性
	var userSocial *entity.SysUserSocial
	if err = dao.SysUserSocial.Ctx(ctx).
		Where(dao.SysUserSocial.Columns().UserId, in.Id).
		Where(dao.SysUserSocial.Columns().Provider, in.Provider).
		Scan(&userSocial); err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("用户社交账号"), err)
	}
	if userSocial != nil {
		return errs.New(ierrs.ErrUserSocialExists)
	}
	// 社交登录，换取token，获取用户信息，绑定社交信息
	return gerror.NewCode(gcode.CodeNotImplemented)
}

func (s *sSysUser) UnbindSocial(ctx context.Context, in *apidto.UnbindSocialInp) (err error) {
	var user *entity.SysUser
	if err = dao.SysUser.Ctx(ctx).WherePri(in.Id).Scan(&user); err != nil {
		return errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
	}
	if user == nil {
		return errs.New(ierrs.ErrUserNotFound)
	}
	_, err = dao.SysUserSocial.Ctx(ctx).
		Where(dao.SysUserSocial.Columns().UserId, in.Id).
		Where(dao.SysUserSocial.Columns().Provider, in.Provider).
		Delete()
	if err != nil {
		return errs.Wrap(ierrs.GenericDeleteFailed("用户社交账号"), err)
	}
	return nil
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
			err = errs.Wrap(ierrs.GenericQueryFailed("用户"), err)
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
		err = errs.Wrap(ierrs.GenericQueryFailed("用户角色"), err)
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
		err = errs.Wrap(ierrs.GenericQueryFailed("用户部门"), err)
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
		err = errs.Wrap(ierrs.GenericQueryFailed("用户岗位"), err)
		return
	}

	// 通过 user_id 联表查询社交列表
	err = dao.SysUserSocial.Ctx(ctx).
		Where(dao.SysUserSocial.Columns().UserId, ret.Id).
		Scan(&ret.Socials)
	if err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("用户社交账号"), err)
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
		err = errs.Wrap(ierrs.GenericQueryFailed("用户角色继承关系"), err)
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

	if len(roleIds) > 0 {
		var roleMenus []*entity.SysRoleMenu
		if err = dao.SysRoleMenu.Ctx(ctx).
			WhereIn(dao.SysRoleMenu.Columns().RoleId, roleIds).
			Scan(&roleMenus); err != nil {
			err = errs.Wrap(ierrs.GenericQueryFailed("用户菜单"), err)
			return
		}

		menuIds := make([]string, 0, len(roleMenus))
		menuIdSet := make(map[string]struct{})
		for _, roleMenu := range roleMenus {
			if roleMenu == nil || roleMenu.MenuId == "" {
				continue
			}
			if _, ok := menuIdSet[roleMenu.MenuId]; ok {
				continue
			}
			menuIdSet[roleMenu.MenuId] = struct{}{}
			menuIds = append(menuIds, roleMenu.MenuId)
		}

		if len(menuIds) > 0 {
			if err = dao.SysMenu.Ctx(ctx).
				WhereIn(dao.SysMenu.Columns().Id, menuIds).
				Where(dao.SysMenu.Columns().Status, consts.StatusEnabled).
				Order(dao.SysMenu.Columns().Sort + " ASC," + dao.SysMenu.Columns().CreatedAt + " DESC").
				Scan(&ret.Menus); err != nil {
				err = errs.Wrap(ierrs.GenericQueryFailed("用户菜单"), err)
				return
			}
		}
	}

	// 可选加载用户属性
	if opt.WithAttributes {
		ret.Attributes, err = service.SysUserAttribute().GetUserAttributes(ctx, ret.Id)
		if err != nil {
			err = errs.Wrap(ierrs.GenericQueryFailed("用户属性"), err)
			return
		}
	}

	return
}
