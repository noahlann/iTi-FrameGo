package systemdto

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/utility/tree"
)

// 部门查询参数
type DeptQueryInp struct {
	*basedto.PageReq
	basedto.StatusInp
	Keyword  string `json:"keyword" dc:"关键字（部门名称）"`
	Name     string `json:"name" dc:"部门名称"`
	Pid      string `json:"pid" dc:"父部门ID"`
	LeaderId string `json:"leaderId" dc:"负责人ID"`
	basedto.CreatedAtRangeInp
}

// 部门列表模型
type DeptListModel struct {
	List []*entity.SysDept `json:"list"`
}

// 部门详情模型
type DeptDetailModel struct {
	*entity.SysDept
	ParentName string `json:"parentName" dc:"父部门名称"`
	LeaderName string `json:"leaderName" dc:"负责人姓名"`
	UserCount  int    `json:"userCount" dc:"部门人数"`
}

// 部门树节点模型
type DeptTreeNode struct {
	*tree.Node
	Sort       int    `json:"sort" dc:"排序"`
	Status     int    `json:"status" dc:"状态"`
	LeaderId   string `json:"leaderId" dc:"负责人ID"`
	LeaderName string `json:"leaderName" dc:"负责人姓名"`
}

// 创建部门输入参数
type DeptCreateInp struct {
	Pid      string `json:"pid" dc:"父部门ID"`
	Name     string `json:"name" v:"required|length:1,50" dc:"部门名称"`
	LeaderId string `json:"leaderId" dc:"负责人ID"`
	Sort     int    `json:"sort" dc:"排序"`
	Status   *int   `json:"status" dc:"状态：0-禁用 1-启用"`
	Desc     string `json:"desc" dc:"描述"`
}

// 更新部门输入参数
type DeptUpdateInp struct {
	Id       string  `json:"id" p:"id" v:"required" dc:"部门ID"`
	Pid      *string `json:"pid" dc:"父部门ID"`
	Name     *string `json:"name" v:"length:1,50" dc:"部门名称"`
	LeaderId *string `json:"leaderId" dc:"负责人ID"`
	Sort     *int    `json:"sort" dc:"排序"`
	basedto.StatusInp
	Desc *string `json:"desc" dc:"描述"`
}

// 部门状态更新输入
type DeptStatusInp struct {
	basedto.IdInp
	basedto.StatusInp
}
