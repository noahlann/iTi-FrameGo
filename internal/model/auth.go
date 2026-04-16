package model

import (
	"encoding/json"
	"iTi-FrameGo/internal/model/entity"

	"github.com/gogf/gf/v2/container/gmap"
	"github.com/gogf/gf/v2/os/gtime"
)

// FullUserOption 获取完整用户信息的选项
type FullUserOption struct {
	WithAttributes bool `json:"withAttributes" dc:"是否包含用户属性"`
}

// 完整用户信息，包括关联关系
type FullUserModel struct {
	*entity.SysUser
	Attributes *gmap.Map   `json:"attributes,omitempty" dc:"用户属性"`
	LoginAt    *gtime.Time `json:"loginAt" dc:"登录时间"`
	TenantId   string      `json:"tenantId" dc:"租户ID"`
	HomePath   string      `json:"homePath" dc:"首页路径"`
	IsSuper    bool        `json:"isSuper" dc:"是否为超级管理员"`

	// 关联关系
	Socials  []*entity.SysUserSocial  `json:"socials" dc:"社交账号"`
	Passkeys []*entity.SysUserPasskey `json:"passkeys" dc:"通行密钥"`
	Roles    []*entity.SysRole        `json:"roles" dc:"角色"`
	Depts    []*entity.SysDept        `json:"depts" dc:"部门"`
	Posts    []*entity.SysPost        `json:"posts" dc:"岗位"`

	// 间接关联
	Menus []*entity.SysMenu `json:"-" dc:"菜单"`

	// 提取的关键关联信息
	RoleIds     []string `json:"roleIds" dc:"角色ID列表"`
	RoleCodes   []string `json:"roleCodes" dc:"角色代码列表"`
	DeptIds     []string `json:"deptIds" dc:"部门ID列表"`
	PostIds     []string `json:"postIds" dc:"岗位ID列表"`
	Permissions []string `json:"permissions" dc:"权限码列表"`
}

// MarshalJSON 自定义 JSON 序列化，自动过滤敏感字段
func (m FullUserModel) MarshalJSON() ([]byte, error) {
	m.SysUser.Password = "****"
	// m.SysUser.Phone = ""

	type Alias FullUserModel
	return json.Marshal((Alias)(m))
}
