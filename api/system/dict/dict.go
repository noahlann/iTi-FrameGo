package dict

import (
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 字典类型列表 ==========

type TypeListReq struct {
	g.Meta `path:"/dict/type/list" method:"get" tags:"Sys-Dict" perm:"system.dict.list" summary:"查询字典类型列表"`
	systemdto.DictTypeQueryInp
}

type TypeListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.DictTypeListModel
}

// ========== 字典类型分页 ==========

type TypePageReq struct {
	g.Meta `path:"/dict/type/page" method:"get" tags:"Sys-Dict" perm:"system.dict.list" summary:"分页查询字典类型列表"`
	systemdto.DictTypeQueryInp
}

type TypePageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.DictTypeListModel
	basedto.PageRes
}

// ========== 字典类型详情 ==========

type TypeDetailReq struct {
	g.Meta `path:"/dict/type/{id}" method:"get" tags:"Sys-Dict" perm:"system.dict.info" summary:"查询字典类型详情"`
	Id     string `json:"id" p:"id" dc:"字典类型ID"`
}

type TypeDetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.DictTypeDetailModel
}

// ========== 创建字典类型 ==========

type TypeCreateReq struct {
	g.Meta `path:"/dict/type" method:"post" tags:"Sys-Dict" perm:"system.dict.add" summary:"创建字典类型"`
	systemdto.DictTypeCreateInp
}

type TypeCreateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新字典类型 ==========

type TypeUpdateReq struct {
	g.Meta `path:"/dict/type/{id}" method:"put" tags:"Sys-Dict" perm:"system.dict.update" summary:"更新字典类型"`
	systemdto.DictTypeUpdateInp
}

type TypeUpdateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 删除字典类型 ==========

type TypeDeleteReq struct {
	g.Meta `path:"/dict/type" method:"delete" tags:"Sys-Dict" perm:"system.dict.delete" summary:"删除字典类型"`
	basedto.IdsInp
}

type TypeDeleteRes struct {
	g.Meta `mime:"application/json"`
}

type TypeDeleteByIdReq struct {
	g.Meta `path:"/dict/type/{id}" method:"delete" tags:"Sys-Dict" perm:"system.dict.delete" summary:"删除单个字典类型"`
	Id     string `json:"id" p:"id" dc:"字典类型ID"`
}

type TypeDeleteByIdRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新字典类型状态 ==========

type TypeStatusReq struct {
	g.Meta `path:"/dict/type/status" method:"put" tags:"Sys-Dict" perm:"system.dict.update" summary:"更新字典类型状态"`
	systemdto.DictTypeStatusInp
}

type TypeStatusRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 字典数据列表 ==========

type DataListReq struct {
	g.Meta `path:"/dict/data/list" method:"get" tags:"Sys-Dict" perm:"system.dict.list" summary:"查询字典数据列表"`
	systemdto.DictDataQueryInp
}

type DataListRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.DictDataListModel
}

// ========== 字典数据分页 ==========

type DataPageReq struct {
	g.Meta `path:"/dict/data/page" method:"get" tags:"Sys-Dict" perm:"system.dict.list" summary:"分页查询字典数据列表"`
	systemdto.DictDataQueryInp
}

type DataPageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.DictDataListModel
	basedto.PageRes
}

// ========== 字典数据详情 ==========

type DataDetailReq struct {
	g.Meta `path:"/dict/data/{id}" method:"get" tags:"Sys-Dict" perm:"system.dict.info" summary:"查询字典数据详情"`
	Id     string `json:"id" p:"id" dc:"字典数据ID"`
}

type DataDetailRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.DictDataDetailModel
}

// ========== 创建字典数据 ==========

type DataCreateReq struct {
	g.Meta `path:"/dict/data" method:"post" tags:"Sys-Dict" perm:"system.dict.add" summary:"创建字典数据"`
	systemdto.DictDataCreateInp
}

type DataCreateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新字典数据 ==========

type DataUpdateReq struct {
	g.Meta `path:"/dict/data/{id}" method:"put" tags:"Sys-Dict" perm:"system.dict.update" summary:"更新字典数据"`
	systemdto.DictDataUpdateInp
}

type DataUpdateRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 删除字典数据 ==========

type DataDeleteReq struct {
	g.Meta `path:"/dict/data" method:"delete" tags:"Sys-Dict" perm:"system.dict.delete" summary:"删除字典数据"`
	basedto.IdsInp
}

type DataDeleteRes struct {
	g.Meta `mime:"application/json"`
}

type DataDeleteByIdReq struct {
	g.Meta `path:"/dict/data/{id}" method:"delete" tags:"Sys-Dict" perm:"system.dict.delete" summary:"删除单个字典数据"`
	Id     string `json:"id" p:"id" dc:"字典数据ID"`
}

type DataDeleteByIdRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新字典数据状态 ==========

type DataStatusReq struct {
	g.Meta `path:"/dict/data/status" method:"put" tags:"Sys-Dict" perm:"system.dict.update" summary:"更新字典数据状态"`
	systemdto.DictDataStatusInp
}

type DataStatusRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 根据类型编码获取字典数据 ==========

type GetDataByTypeCodeReq struct {
	g.Meta   `path:"/dict/data/type/{typeCode}" method:"get" tags:"Sys-Dict" summary:"根据类型编码获取字典数据"`
	TypeCode string `json:"typeCode" p:"typeCode" dc:"类型编码"`
}

type GetDataByTypeCodeRes struct {
	g.Meta `mime:"application/json"`
	List   []*systemdto.DictDataModel `json:"list" dc:"字典数据列表"`
}
