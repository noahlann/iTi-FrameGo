package dept

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 部门列表 ==========

type ListReq struct {
	g.Meta `path:"/dept/list" method:"get" tags:"Sys-Dept" perm:"system.dept.list" summary:"查询部门列表"`
	systemdto.DeptQueryInp
}

type ListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.DeptListModel
}

// ========== 部门分页 ==========

type PageReq struct {
	g.Meta `path:"/dept/page" method:"get" tags:"Sys-Dept" perm:"system.dept.list" summary:"分页查询部门列表"`
	systemdto.DeptQueryInp
}

type PageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.DeptListModel
	basedto.PageRes
}

// ========== 部门详情 ==========

type DetailReq struct {
	g.Meta `path:"/dept/{id}" method:"get" tags:"Sys-Dept" perm:"system.dept.info" summary:"查询部门详情"`
	Id     string `json:"id" p:"id" dc:"部门ID"`
}

type DetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.DeptDetailModel
}

// ========== 创建部门 ==========

type CreateReq struct {
	g.Meta `path:"/dept" method:"post" tags:"Sys-Dept" perm:"system.dept.add" summary:"创建部门"`
	systemdto.DeptCreateInp
}

type CreateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新部门 ==========

type UpdateReq struct {
	g.Meta `path:"/dept/{id}" method:"put" tags:"Sys-Dept" perm:"system.dept.update" summary:"更新部门"`
	systemdto.DeptUpdateInp
}

type UpdateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 删除部门 ==========

type DeleteReq struct {
	g.Meta `path:"/dept" method:"delete" tags:"Sys-Dept" perm:"system.dept.delete" summary:"删除部门"`
	basedto.IdsInp
}

type DeleteRes struct {
	g.Meta `mime:"application/json"`
}

type DeleteByIdReq struct {
	g.Meta `path:"/dept/{id}" method:"delete" tags:"Sys-Dept" perm:"system.dept.delete" summary:"删除单个部门"`
	Id     string `json:"id" p:"id" dc:"部门ID"`
}

type DeleteByIdRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 部门树 ==========

type TreeReq struct {
	g.Meta `path:"/dept/tree" method:"get" tags:"Sys-Dept" perm:"system.dept.list" summary:"获取部门树"`
	Pid    string `json:"pid" dc:"父部门ID（为空则获取全部）"`
}

type TreeRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.DeptTreeNode `json:"list" dc:"部门树"`
}

// ========== 更新部门状态 ==========

type StatusReq struct {
	g.Meta `path:"/dept/status" method:"put" tags:"Sys-Dept" perm:"system.dept.update" summary:"更新部门状态"`
	systemdto.DeptStatusInp
}

type StatusRes struct {
	g.Meta `mime:"application/json"`
}
