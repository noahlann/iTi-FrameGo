package systemdto

import (
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"

	"github.com/gogf/gf/v2/os/gtime"
)

// 用户查询参数
type SysUserQueryInp struct {
	*basedto.PageReq
	basedto.StatusInp
	Keyword  string        `json:"keyword" dc:"关键字"`
	Username string        `json:"username" dc:"用户名"`
	Phone    string        `json:"phone" dc:"手机号码"`
	Email    string        `json:"email" dc:"邮箱"`
	Realname string        `json:"realname" dc:"真实姓名"`
	DeptId   string        `json:"deptId" dc:"部门ID"`
	RoleId   string        `json:"roleId" dc:"角色ID"`
	PostId   string        `json:"postId" dc:"岗位ID"`
	Gender   consts.Gender `json:"gender" dc:"性别"`
	basedto.CreatedAtRangeInp
}

// 用户列表模型
type UserListModel struct {
	List []*entity.SysUser `json:"list" dc:"列表"`
}

func (u *UserListModel) Sensitive() *UserListModel {
	for _, tmp := range u.List {
		tmp.Password = "****"
	}
	return u
}

// 检查用户是否重复输入参数
type UserCheckDuplicatedInp struct {
	Id       string  `json:"id" dc:"主键ID，编辑时必填"`
	Type     string  `json:"type" v:"required" dc:"用户类型"`
	Username *string `json:"username" dc:"用户名"`
	Phone    *string `json:"phone" dc:"手机号码"`
	Email    *string `json:"email" dc:"邮箱"`
}

// 创建用户输入参数
type UserCreateInp struct {
	*entity.SysUser
	// 关联关系
	Roles []string `json:"roles" dc:"角色ID列表"`
	Depts []string `json:"depts" dc:"部门ID列表"`
	Posts []string `json:"posts" dc:"岗位ID列表"`
}

// 编辑用户输入参数
type UserUpdateInp struct {
	Id       string  `json:"id" p:"id" dc:"主键ID"`
	Type     *string `json:"type"         dc:"用户类型"`
	Username *string `json:"username"     dc:"用户名"`
	Phone    *string `json:"phone"        dc:"手机号码"`
	Email    *string `json:"email"        dc:"邮箱"`
	Password *string `json:"password"     dc:"密码"`
	Realname *string `json:"realname"     dc:"真实姓名"`
	Avatar   *string `json:"avatar"       dc:"头像"`
	Gender   *string `json:"gender"       dc:"性别"`
	basedto.StatusInp
	Desc   *string `json:"desc"         dc:"描述"`
	Remark *string `json:"remark"       dc:"备注"`
	// 关联关系
	Roles []string `json:"roles" dc:"角色ID列表"`
	Depts []string `json:"depts" dc:"部门ID列表"`
	Posts []string `json:"posts" dc:"岗位ID列表"`
}

type UserVo struct {
	Id        string      `json:"id"         description:"主键ID"`
	Type      string      `json:"type"       description:"用户类型"`
	Username  string      `json:"username"   description:"用户名"`
	Phone     string      `json:"phone"      description:"手机号码"`
	Email     string      `json:"email"      description:"邮箱"`
	Realname  string      `json:"realname"   description:"真实姓名"`
	Avatar    string      `json:"avatar"     description:"头像"`
	Gender    string      `json:"gender"     description:"性别"`
	Status    int         `json:"status"     description:"状态：0-禁用 1-启用"`
	CreatedAt *gtime.Time `json:"createdAt"  description:"创建时间"`
	UpdatedAt *gtime.Time `json:"updatedAt"  description:"更新时间"`
	Desc      string      `json:"desc"       description:"描述"`
	Remark    string      `json:"remark"     description:"备注"`
	// 额外数据
	basedto.ExtendsVo
	// Password  string      `json:"password"  orm:"password"   description:"密码"`
}
