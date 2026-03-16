package systemdto

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
)

// 用户属性查询参数
type UserAttributeQueryInp struct {
	*basedto.PageReq
	UserId    string `json:"userId" dc:"用户ID"`
	AttrGroup string `json:"attrGroup" dc:"属性分组"`
	AttrKey   string `json:"attrKey" dc:"属性键"`
}

// 用户属性列表模型
type UserAttributeListModel struct {
	List []*entity.SysUserAttribute `json:"list" dc:"属性列表"`
}

// 用户属性创建输入参数
type UserAttributeCreateInp struct {
	UserId      string `json:"userId" v:"required" dc:"用户ID"`
	AttrGroup   string `json:"attrGroup" v:"required" dc:"属性分组"`
	AttrKey     string `json:"attrKey" v:"required" dc:"属性键"`
	AttrValue   string `json:"attrValue" dc:"属性值"`
	AttrType    string `json:"attrType" dc:"值类型(string/int/int64/float32/float64/bool/[]string等"`
	Description string `json:"description" dc:"属性描述"`
	Sort        int    `json:"sort" dc:"排序"`
	Remark      string `json:"remark" dc:"备注"`
}

// 用户属性更新输入参数
type UserAttributeUpdateInp struct {
	Id          string  `json:"id" p:"id" v:"required" dc:"属性ID"`
	AttrValue   *string `json:"attrValue" dc:"属性值"`
	AttrType    *string `json:"attrType" dc:"值类型"`
	Description *string `json:"description" dc:"属性描述"`
	Sort        *int    `json:"sort" dc:"排序"`
	Remark      *string `json:"remark" dc:"备注"`
}

// 批量设置用户属性输入参数
type UserAttributeBatchSetInp struct {
	UserId     string                            `json:"userId" v:"required" dc:"用户ID"`
	Attributes map[string]map[string]interface{} `json:"attributes" v:"required" dc:"属性数据 {group: {key: value}}，value支持多种类型"`
}
