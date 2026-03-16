package area

import (
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 地区列表 ==========

type ListReq struct {
	g.Meta `path:"/area/list" method:"get" tags:"Sys-Area" summary:"查询地区列表"`
	systemdto.AreaQueryInp
}

type ListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.AreaListModel
}

// ========== 地区详情 ==========

type DetailReq struct {
	g.Meta `path:"/area/{id}" method:"get" tags:"Sys-Area" summary:"查询地区详情"`
	Id     int64 `json:"id" p:"id" v:"required" dc:"地区ID"`
}

type DetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.AreaDetailModel
}

// ========== 地区树 ==========

type TreeReq struct {
	g.Meta `path:"/area/tree" method:"get" tags:"Sys-Area" summary:"获取地区树"`
	Pid    *int64 `json:"pid" dc:"父地区ID（为空则获取全部）"`
}

type TreeRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.AreaTreeNode `json:"list" dc:"地区树"`
}

// ========== 根据父ID获取子地区 ==========

type GetByPidReq struct {
	g.Meta `path:"/area/children/{pid}" method:"get" tags:"Sys-Area" summary:"根据父ID获取子地区"`
	Pid    int64 `json:"pid" p:"pid" dc:"父地区ID，0表示获取省级"`
}

type GetByPidRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.AreaListModel
}

// ========== 地区级联选择器 ==========

type CascaderReq struct {
	g.Meta `path:"/area/cascader" method:"get" tags:"Sys-Area" summary:"获取地区级联选择器数据"`
}

type CascaderRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.AreaCascaderModel `json:"list" dc:"地区级联数据"`
}
