package config

import (
	"iTi-FrameGo/internal/model/model/systemdto"

	"github.com/gogf/gf/v2/frame/g"
)

// ========== 配置列表 ==========

type ListReq struct {
	g.Meta `path:"/config/list" method:"get" tags:"系统配置" summary:"配置列表"`
	systemdto.ConfigListInp
}
type ListRes struct {
	*systemdto.ConfigListModel
}

type PageReq struct {
	g.Meta `path:"/config/page" method:"get" tags:"系统配置" summary:"配置分页"`
	systemdto.ConfigListInp
}

type PageRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.ConfigListModel
}

// ========== 配置详情 ==========

type DetailReq struct {
	g.Meta `path:"/config/detail" method:"get" tags:"系统配置" summary:"配置详情"`
	systemdto.ConfigDetailInp
}
type DetailRes struct {
	*systemdto.ConfigItem
}

type DetailByIdReq struct {
	g.Meta `path:"/config/{id}" method:"get" tags:"系统配置" summary:"RESTful 配置详情"`
	Id     string `json:"id" p:"id"`
}

type DetailByIdRes struct {
	g.Meta `mime:"application/json"`
	*systemdto.ConfigItem
}

// ========== 创建配置 ==========

type CreateReq struct {
	g.Meta `path:"/config/create" method:"post" tags:"系统配置" summary:"创建配置"`
	systemdto.ConfigCreateInp
}
type CreateRes struct{}

type CreateRestReq struct {
	g.Meta `path:"/config" method:"post" tags:"系统配置" summary:"RESTful 创建配置"`
	systemdto.ConfigCreateInp
}

type CreateRestRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 更新配置 ==========

type UpdateReq struct {
	g.Meta `path:"/config/update" method:"put" tags:"系统配置" summary:"更新配置"`
	systemdto.ConfigUpdateInp
}
type UpdateRes struct{}

type UpdateByIdReq struct {
	g.Meta `path:"/config/{id}" method:"put" tags:"系统配置" summary:"RESTful 更新配置"`
	Id     string `json:"id" p:"id"`
	systemdto.ConfigUpdateInp
}

type UpdateByIdRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 删除配置 ==========

type DeleteReq struct {
	g.Meta `path:"/config/delete" method:"delete" tags:"系统配置" summary:"删除配置"`
	systemdto.ConfigDeleteInp
}
type DeleteRes struct{}

type DeleteByIdReq struct {
	g.Meta `path:"/config/{id}" method:"delete" tags:"系统配置" summary:"RESTful 删除配置"`
	Id     string `json:"id" p:"id"`
}

type DeleteByIdRes struct {
	g.Meta `mime:"application/json"`
}

// ========== 批量重置为默认值 ==========

type ResetReq struct {
	g.Meta `path:"/config/reset" method:"post" tags:"系统配置" summary:"重置为默认值"`
	systemdto.ConfigResetInp
}
type ResetRes struct{}

// ========== 配置分组列表 ==========

type GroupListReq struct {
	g.Meta `path:"/config/group/list" method:"get" tags:"系统配置" summary:"配置分组列表"`
}
type GroupListRes struct {
	*systemdto.ConfigGroupListModel
}

// ========== 按分组获取配置 ==========

type GetByGroupReq struct {
	g.Meta `path:"/config/group/{group}" method:"get" tags:"系统配置" summary:"获取指定分组配置"`
	systemdto.GetConfigInp
}
type GetByGroupRes struct {
	*systemdto.GetConfigModel
}

// ========== 按分组更新配置 ==========

type UpdateByGroupReq struct {
	g.Meta `path:"/config/group/{group}" method:"put" tags:"系统配置" summary:"更新指定分组配置"`
	systemdto.UpdateConfigInp
}
type UpdateByGroupRes struct{}

// ========== 同步配置 ==========

type SyncReq struct {
	g.Meta `path:"/config/sync" method:"post" tags:"系统配置" summary:"同步配置到内存"`
	systemdto.ConfigSyncInp
}
type SyncRes struct{}

// ========== 导出配置 ==========

type ExportReq struct {
	g.Meta `path:"/config/export" method:"get" tags:"系统配置" summary:"导出配置"`
	systemdto.ConfigExportInp
}
type ExportRes struct {
	*systemdto.ConfigExportModel
}

// ========== 导入配置 ==========

type ImportReq struct {
	g.Meta `path:"/config/import" method:"post" tags:"系统配置" summary:"导入配置"`
	systemdto.ConfigImportInp
}
type ImportRes struct{}
