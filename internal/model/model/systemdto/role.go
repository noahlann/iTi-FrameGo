package systemdto

import (
	"iTi-FrameGo/internal/model"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/utility/tree"

	"github.com/gogf/gf/v2/encoding/gjson"
)

// 角色查询参数
type RoleQueryInp struct {
	*basedto.PageReq
	basedto.StatusInp
	Keyword  string `json:"keyword" dc:"关键字（名称/编码）"`
	Name     string `json:"name" dc:"角色名称"`
	Code     string `json:"code" dc:"角色编码"`
	ParentId string `json:"parentId" dc:"父角色ID"`
	basedto.CreatedAtRangeInp
}

// 角色列表模型
type RoleListModel struct {
	List []*entity.SysRole `json:"list" dc:"列表"`
}

// 角色详情模型
type RoleDetailModel struct {
	*entity.SysRole
	ParentName string `json:"parentName" dc:"父角色名称"`
}

// 角色授权详情模型
type RoleAuthorizationDetailModel struct {
	RoleId         string                    `json:"roleId" dc:"角色ID"`
	RoleName       string                    `json:"roleName" dc:"角色名称"`
	RoleCode       string                    `json:"roleCode" dc:"角色编码"`
	ParentId       string                    `json:"parentId" dc:"父角色ID"`
	ParentName     string                    `json:"parentName" dc:"父角色名称"`
	Status         int                       `json:"status" dc:"状态"`
	UpdatedAt      string                    `json:"updatedAt" dc:"更新时间"`
	MenuIds        []string                  `json:"menuIds" dc:"菜单ID列表"`
	DataScope      string                    `json:"dataScope" dc:"数据权限范围"`
	DataScopeValue map[string]any            `json:"dataScopeValue" dc:"数据权限范围扩展配置"`
	ResourceGrants []model.RoleResourceGrant `json:"resourceGrants" dc:"资源权限授权列表"`
}

// 角色树节点模型
type RoleTreeNode struct {
	*tree.Node
	Code           string      `json:"code" dc:"角色编码"`
	Sort           int         `json:"sort" dc:"排序"`
	Status         int         `json:"status" dc:"状态"`
	DataScope      string      `json:"dataScope" dc:"数据权限范围"`
	DataScopeValue *gjson.Json `json:"dataScopeValue" dc:"数据权限范围扩展配置"`
}

type RoleResourceGrantDTO = model.RoleResourceGrant

// 创建角色输入参数
type RoleCreateInp struct {
	ParentId       string      `json:"parentId" dc:"父角色ID"`
	Name           string      `json:"name" v:"required|length:1,50" dc:"角色名称"`
	Code           string      `json:"code" v:"required|length:1,50" dc:"角色编码"`
	DataScope      string      `json:"dataScope" dc:"数据权限范围：all-全部，custom-自定义，dept-本部门，dept_and_child-本部门及子部门，self-仅本人"`
	DataScopeValue *gjson.Json `json:"dataScopeValue" dc:"数据权限范围扩展配置"`
	Sort           int         `json:"sort" dc:"排序"`
	Status         *int        `json:"status" dc:"状态：0-禁用 1-启用"`
	Desc           string      `json:"desc" dc:"描述"`
	Remark         string      `json:"remark" dc:"备注"`
}

// 更新角色输入参数
type RoleUpdateInp struct {
	Id             string      `json:"id" p:"id" dc:"角色ID"`
	ParentId       *string     `json:"parentId" dc:"父角色ID"`
	Name           *string     `json:"name" v:"length:1,50" dc:"角色名称"`
	Code           *string     `json:"code" v:"length:1,50" dc:"角色编码"`
	DataScope      *string     `json:"dataScope" dc:"数据权限范围"`
	DataScopeValue *gjson.Json `json:"dataScopeValue" dc:"数据权限范围扩展配置"`
	Sort           *int        `json:"sort" dc:"排序"`
	basedto.StatusInp
	Desc   *string `json:"desc" dc:"描述"`
	Remark *string `json:"remark" dc:"备注"`
}

// 角色菜单更新输入参数
type RoleMenusUpdateInp struct {
	Id      string   `json:"id" p:"id" dc:"角色ID"`
	MenuIds []string `json:"menuIds" dc:"菜单ID列表"`
}

// 角色数据范围更新输入参数
type RoleDataScopeUpdateInp struct {
	Id             string      `json:"id" p:"id" dc:"角色ID"`
	DataScope      string      `json:"dataScope" v:"required|in:all,dept,dept_and_sub,self,custom" dc:"数据权限范围"`
	DataScopeValue *gjson.Json `json:"dataScopeValue" dc:"数据权限范围扩展配置"`
}

// 角色资源授权更新输入参数
type RoleResourceGrantsUpdateInp struct {
	Id             string                 `json:"id" p:"id" dc:"角色ID"`
	ResourceGrants []RoleResourceGrantDTO `json:"resourceGrants" dc:"资源权限授权列表"`
}

// 角色状态更新输入
type RoleStatusInp struct {
	basedto.IdInp
	basedto.StatusInp
}

// 检查角色编码是否重复
type RoleCheckCodeInp struct {
	Id   string `json:"id" dc:"角色ID（编辑时传入）"`
	Code string `json:"code" v:"required" dc:"角色编码"`
}
