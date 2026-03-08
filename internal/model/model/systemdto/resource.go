package systemdto

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
)

// 资源查询参数
type ResourceQueryInp struct {
	*basedto.PageReq
	basedto.StatusInp
	Keyword  string `json:"keyword" dc:"关键字（权限码/路径/描述）"`
	Code     string `json:"code" dc:"权限码"`
	Module   string `json:"module" dc:"模块名称"`
	Resource string `json:"resource" dc:"资源名称"`
	Action   string `json:"action" dc:"操作名称"`
	Path     string `json:"path" dc:"路由路径"`
	Method   string `json:"method" dc:"HTTP方法"`
	Source   string `json:"source" dc:"来源：api-接口自动收集，manual-手动维护"`
	Tags     string `json:"tags" dc:"标签"`
	basedto.CreatedAtRangeInp
}

// 资源列表模型
type ResourceListModel struct {
	List []*entity.SysResources `json:"list"`
}

// 资源详情模型
type ResourceDetailModel struct {
	*entity.SysResources
	RoleCount int `json:"roleCount" dc:"关联角色数量"`
}

// 创建资源输入参数
type ResourceCreateInp struct {
	Code     string `json:"code" v:"required|length:1,100" dc:"权限码，格式：{模块}:{资源}:{操作}"`
	Module   string `json:"module" v:"required|length:1,50" dc:"模块名称"`
	Resource string `json:"resource" v:"required|length:1,50" dc:"资源名称"`
	Action   string `json:"action" v:"required|length:1,50" dc:"操作名称"`
	Path     string `json:"path" dc:"路由路径"`
	Method   string `json:"method" dc:"HTTP方法"`
	Summary  string `json:"summary" dc:"接口描述"`
	Tags     string `json:"tags" dc:"标签"`
	Status   *int   `json:"status" dc:"状态：0-禁用 1-启用"`
	Source   string `json:"source" dc:"来源：api-接口自动收集，manual-手动维护"`
}

// 更新资源输入参数
type ResourceUpdateInp struct {
	Id       string  `json:"id" v:"required" dc:"资源ID"`
	Code     *string `json:"code" v:"length:1,100" dc:"权限码"`
	Module   *string `json:"module" v:"length:1,50" dc:"模块名称"`
	Resource *string `json:"resource" v:"length:1,50" dc:"资源名称"`
	Action   *string `json:"action" v:"length:1,50" dc:"操作名称"`
	Path     *string `json:"path" dc:"路由路径"`
	Method   *string `json:"method" dc:"HTTP方法"`
	Summary  *string `json:"summary" dc:"接口描述"`
	Tags     *string `json:"tags" dc:"标签"`
	basedto.StatusInp
	Source *string `json:"source" dc:"来源"`
}

// 资源状态更新输入
type ResourceStatusInp struct {
	basedto.IdInp
	basedto.StatusInp
}

// 同步资源输入参数
type ResourceSyncInp struct {
	Source string `json:"source" dc:"来源标识"`
}

// 资源分组模型
type ResourceGroupModel struct {
	Module    string                 `json:"module" dc:"模块名称"`
	Resources []*entity.SysResources `json:"resources" dc:"资源列表"`
}

// 检查资源编码是否重复
type ResourceCheckCodeInp struct {
	Id   string `json:"id" dc:"资源ID（编辑时传入）"`
	Code string `json:"code" v:"required" dc:"权限码"`
}
