package systemdto

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
)

// ========== 字典类型 ==========

// 字典类型查询参数
type DictTypeQueryInp struct {
	*basedto.PageReq
	basedto.StatusInp
	Keyword string `json:"keyword" dc:"关键字（名称/编码）"`
	Name    string `json:"name" dc:"类型名称"`
	Code    string `json:"code" dc:"类型编码"`
	basedto.CreatedAtRangeInp
}

// 字典类型列表模型
type DictTypeListModel struct {
	List []*entity.SysDictType `json:"list" dc:"列表"`
}

// 字典类型详情模型
type DictTypeDetailModel struct {
	*entity.SysDictType
	DataCount int `json:"dataCount" dc:"字典数据数量"`
}

// 创建字典类型输入参数
type DictTypeCreateInp struct {
	Name    string `json:"name" v:"required|length:1,50" dc:"类型名称"`
	Code    string `json:"code" v:"required|length:1,50" dc:"类型编码"`
	I18NKey string `json:"i18nKey" dc:"国际化键"`
	Sort    int    `json:"sort" dc:"排序"`
	Status  *int   `json:"status" dc:"状态：0-禁用 1-启用"`
	Desc    string `json:"desc" dc:"描述"`
}

// 更新字典类型输入参数
type DictTypeUpdateInp struct {
	Id      string  `json:"id" p:"id" dc:"字典类型ID"`
	Name    *string `json:"name" v:"length:1,50" dc:"类型名称"`
	Code    *string `json:"code" v:"length:1,50" dc:"类型编码"`
	I18nKey *string `json:"i18nKey" dc:"国际化键"`
	Sort    *int    `json:"sort" dc:"排序"`
	basedto.StatusInp
	Desc *string `json:"desc" dc:"描述"`
}

// 字典类型状态更新输入
type DictTypeStatusInp struct {
	basedto.IdInp
	basedto.StatusInp
}

// ========== 字典数据 ==========

// 字典数据查询参数
type DictDataQueryInp struct {
	*basedto.PageReq
	basedto.StatusInp
	TypeCode  string `json:"typeCode" dc:"类型编码"`
	Keyword   string `json:"keyword" dc:"关键字（标签/值）"`
	Label     string `json:"label" dc:"标签"`
	Value     string `json:"value" dc:"值"`
	IsDefault *bool  `json:"isDefault" dc:"是否默认"`
	basedto.CreatedAtRangeInp
}

// 字典数据列表模型
type DictDataListModel struct {
	List []*entity.SysDictData `json:"list" dc:"列表"`
}

// 字典数据详情模型
type DictDataDetailModel struct {
	*entity.SysDictData
	TypeName string `json:"typeName" dc:"字典类型名称"`
}

// 创建字典数据输入参数
type DictDataCreateInp struct {
	TypeCode  string `json:"typeCode" v:"required" dc:"类型编码"`
	Label     string `json:"label" v:"required|length:1,50" dc:"标签"`
	I18NKey   string `json:"i18nKey" dc:"国际化键"`
	Value     string `json:"value" v:"required|length:1,100" dc:"值"`
	ValueType string `json:"valueType" dc:"值类型：string,int,uint,bool,datetime,date"`
	ListClass string `json:"listClass" dc:"回显样式"`
	IsDefault bool   `json:"isDefault" dc:"是否为系统默认"`
	Sort      int    `json:"sort" dc:"排序"`
	Status    *int   `json:"status" dc:"状态：0-禁用 1-启用"`
	Desc      string `json:"desc" dc:"描述"`
}

// 更新字典数据输入参数
type DictDataUpdateInp struct {
	Id        string  `json:"id" p:"id" dc:"字典数据ID"`
	TypeCode  *string `json:"typeCode" dc:"类型编码"`
	Label     *string `json:"label" v:"length:1,50" dc:"标签"`
	I18nKey   *string `json:"i18nKey" dc:"国际化键"`
	Value     *string `json:"value" v:"length:1,100" dc:"值"`
	ValueType *string `json:"valueType" dc:"值类型"`
	ListClass *string `json:"listClass" dc:"回显样式"`
	IsDefault *bool   `json:"isDefault" dc:"是否为系统默认"`
	Sort      *int    `json:"sort" dc:"排序"`
	basedto.StatusInp
	Desc *string `json:"desc" dc:"描述"`
}

// 字典数据状态更新输入
type DictDataStatusInp struct {
	basedto.IdInp
	basedto.StatusInp
}

// 根据类型编码获取字典数据
type GetDictDataByTypeCodeInp struct {
	TypeCode string `json:"typeCode" v:"required" dc:"类型编码"`
}

// 字典数据输出模型（前端使用）
type DictDataModel struct {
	Label     string `json:"label" dc:"标签"`
	I18nKey   string `json:"i18nKey,omitempty" dc:"国际化键"`
	Value     any    `json:"value" dc:"值"`
	ListClass string `json:"listClass" dc:"回显样式"`
	IsDefault bool   `json:"isDefault" dc:"是否默认"`
}
