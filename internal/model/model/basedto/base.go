package basedto

import (
	"github.com/gogf/gf/v2/container/gmap"
	"github.com/gogf/gf/v2/os/gtime"
)

// 状态请求
type StatusInp struct {
	Status *int `json:"status" dc:"状态"`
}

// ID请求
type IdInp struct {
	Id any `json:"id" p:"id" dc:"ID" v:"required#validation.id.required"`
}

// IDs请求
type IdsInp struct {
	Ids []any `json:"ids" dc:"ID列表" v:"required#validation.ids.required"`
}

// 创建时间范围
type CreatedAtRangeInp struct {
	CreatedAt []*gtime.Time `json:"createdAt" dc:"创建时间"`
}

// 更新时间范围
type UpdatedAtRangeInp struct {
	UpdatedAt []*gtime.Time `json:"updatedAt" dc:"创建时间"`
}

// 额外数据
type ExtendsVo struct {
	Extends gmap.AnyAnyMap `json:"extends" dc:"额外数据"`
}

// 审计数据，一般放在额外数据中
// extends: {createdByName: "", updatedByName: ""}
type AuditVo struct {
	CreatedByName *string `json:"createdByName" dc:"创建人名称"`
	UpdatedByName *string `json:"updatedByName" dc:"更新人名称"`
}
