package systemdto

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"

	"github.com/gogf/gf/v2/encoding/gjson"
)

// 菜单查询参数
type MenuQueryInp struct {
	*basedto.PageReq
	basedto.StatusInp
	Keyword  string `json:"keyword" dc:"关键字（菜单名称）"`
	Name     string `json:"name" dc:"菜单名称"`
	Type     string `json:"type" dc:"菜单类型：menu-菜单，button-按钮"`
	Pid      string `json:"pid" dc:"父菜单ID"`
	AuthCode string `json:"authCode" dc:"权限编码"`
	basedto.CreatedAtRangeInp
}

// 菜单列表模型
type MenuListModel struct {
	List []*entity.SysMenu `json:"list" dc:"列表"`
}

// 菜单详情模型
type MenuDetailModel struct {
	*entity.SysMenu
	ParentName string `json:"parentName" dc:"父菜单名称"`
}

// 菜单树节点模型
type MenuTreeNode struct {
	Id        string          `json:"id"`
	ParentId  string          `json:"parentId"`
	Name      string          `json:"name"`
	Type      string          `json:"type" dc:"菜单类型"`
	Path      string          `json:"path" dc:"路径"`
	Component string          `json:"component" dc:"组件"`
	AuthCode  string          `json:"authCode" dc:"权限编码"`
	Sort      int             `json:"sort" dc:"排序"`
	Status    int             `json:"status" dc:"状态"`
	Metadata  *gjson.Json     `json:"metadata" dc:"元数据"`
	Children  []*MenuTreeNode `json:"children"`
}

// 创建菜单输入参数
type MenuCreateInp struct {
	Pid       string      `json:"pid" dc:"父菜单ID"`
	Name      string      `json:"name" v:"required|length:1,50" dc:"菜单名称"`
	Type      string      `json:"type" v:"required|in:menu,button" dc:"菜单类型：menu-菜单，button-按钮"`
	Path      string      `json:"path" dc:"路径"`
	Component string      `json:"component" dc:"组件"`
	Redirect  string      `json:"redirect" dc:"跳转"`
	AuthCode  string      `json:"authCode" dc:"权限编码"`
	Sort      int         `json:"sort" dc:"排序"`
	Metadata  *gjson.Json `json:"metadata" dc:"元数据（图标、是否隐藏等）"`
	Status    *int        `json:"status" dc:"状态：0-禁用 1-启用"`
	Remark    string      `json:"remark" dc:"备注"`
}

// 更新菜单输入参数
type MenuUpdateInp struct {
	Id        string      `json:"id" p:"id" dc:"菜单ID"`
	Pid       *string     `json:"pid" dc:"父菜单ID"`
	Name      *string     `json:"name" v:"length:1,50" dc:"菜单名称"`
	Type      *string     `json:"type" v:"in:menu,button" dc:"菜单类型"`
	Path      *string     `json:"path" dc:"路径"`
	Component *string     `json:"component" dc:"组件"`
	Redirect  *string     `json:"redirect" dc:"跳转"`
	AuthCode  *string     `json:"authCode" dc:"权限编码"`
	Sort      *int        `json:"sort" dc:"排序"`
	Metadata  *gjson.Json `json:"metadata" dc:"元数据"`
	basedto.StatusInp
	Remark *string `json:"remark" dc:"备注"`
}

// 菜单状态更新输入
type MenuStatusInp struct {
	basedto.IdInp
	basedto.StatusInp
}

// 菜单重复检查输入
type MenuCheckDuplicatedInp struct {
	Id   string `json:"id" dc:"菜单ID（编辑时传入）"`
	Name string `json:"name" dc:"菜单名称"`
	Path string `json:"path" dc:"路由路径"`
}

// 用户菜单树查询参数
type UserMenuTreeInp struct {
	UserId string `json:"userId" dc:"用户ID（为空则获取当前登录用户）"`
}
