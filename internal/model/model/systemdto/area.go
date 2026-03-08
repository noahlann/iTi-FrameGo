package systemdto

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/utility/tree"
)

// 地区查询参数
type AreaQueryInp struct {
	Keyword string `json:"keyword" dc:"关键字（标题/拼音）"`
	Title   string `json:"title" dc:"标题"`
	Pid     *int64 `json:"pid" dc:"父ID"`
	Level   *int   `json:"level" dc:"层级：1-省，2-市，3-区"`
	Status  *int   `json:"status" dc:"状态：0-禁用 1-启用"`
}

// 地区列表模型
type AreaListModel struct {
	List []*entity.SysArea `json:"list"`
}

// 地区详情模型
type AreaDetailModel struct {
	*entity.SysArea
	ParentName string `json:"parentName" dc:"父地区名称"`
	ChildCount int    `json:"childCount" dc:"子地区数量"`
}

// 地区树节点模型
type AreaTreeNode struct {
	*tree.Node
	Pinyin string `json:"pinyin" dc:"拼音"`
	Lng    string `json:"lng" dc:"经度"`
	Lat    string `json:"lat" dc:"纬度"`
	Level  int    `json:"level" dc:"层级"`
	Sort   int    `json:"sort" dc:"排序"`
	Status int    `json:"status" dc:"状态"`
}

// 根据父ID获取子地区
type GetAreaByPidInp struct {
	Pid int64 `json:"pid" dc:"父ID，0表示获取省级"`
}

// 地区级联选择器数据模型
type AreaCascaderModel struct {
	Value    int64                    `json:"value" dc:"地区ID"`
	Label    string                   `json:"label" dc:"地区名称"`
	Children []*AreaCascaderModel     `json:"children,omitempty" dc:"子地区"`
}

