package systemdto

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
)

// 岗位查询参数
type PostQueryInp struct {
	*basedto.PageReq
	basedto.StatusInp
	Keyword string `json:"keyword" dc:"关键字（岗位名称）"`
	Name    string `json:"name" dc:"岗位名称"`
	basedto.CreatedAtRangeInp
}

// 岗位列表模型
type PostListModel struct {
	List []*entity.SysPost `json:"list"`
}

// 岗位详情模型
type PostDetailModel struct {
	*entity.SysPost
	UserCount int `json:"userCount" dc:"岗位人数"`
}

// 创建岗位输入参数
type PostCreateInp struct {
	Name   string `json:"name" v:"required|length:1,50" dc:"岗位名称"`
	Sort   int    `json:"sort" dc:"排序"`
	Status *int   `json:"status" dc:"状态：0-禁用 1-启用"`
	Desc   string `json:"desc" dc:"描述"`
}

// 更新岗位输入参数
type PostUpdateInp struct {
	Id   string  `json:"id" p:"id" v:"required" dc:"岗位ID"`
	Name *string `json:"name" v:"length:1,50" dc:"岗位名称"`
	Sort *int    `json:"sort" dc:"排序"`
	basedto.StatusInp
	Desc *string `json:"desc" dc:"描述"`
}

// 岗位状态更新输入
type PostStatusInp struct {
	basedto.IdInp
	basedto.StatusInp
}
