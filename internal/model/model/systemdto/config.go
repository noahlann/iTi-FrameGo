package systemdto

import (
	"iTi-FrameGo/internal/model/model/basedto"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ========== 配置列表 ==========

// ConfigListInp 配置列表查询
type ConfigListInp struct {
	*basedto.PageReq
	basedto.Sorters
	basedto.StatusInp
	Group string `json:"group" dc:"配置分组"`
	Key   string `json:"key" dc:"配置键名（模糊搜索）"`
	Name  string `json:"name" dc:"配置名称（模糊搜索）"`
}

// ConfigListModel 配置列表输出
type ConfigListModel struct {
	basedto.PageRes
	List []*ConfigItem `json:"list"`
}

// ConfigItem 配置项
type ConfigItem struct {
	Id           string      `json:"id"`
	Group        string      `json:"group"`
	Name         string      `json:"name"`
	Type         string      `json:"type"`
	Key          string      `json:"key"`
	Value        string      `json:"value"`
	DefaultValue string      `json:"defaultValue"`
	Sort         int         `json:"sort"`
	Desc         string      `json:"desc"`
	Status       int         `json:"status"`
	IsDefault    bool        `json:"isDefault"`
	CreatedAt    *gtime.Time `json:"createdAt"`
	UpdatedAt    *gtime.Time `json:"updatedAt"`
}

// ========== 配置详情 ==========

// ConfigDetailInp 配置详情
type ConfigDetailInp struct {
	Id string `json:"id" v:"required#validation.config.id.required"`
}

// ========== 配置创建 ==========

// ConfigCreateInp 创建配置
type ConfigCreateInp struct {
	Group        string `json:"group" v:"required#validation.config.group.required"`
	Name         string `json:"name" v:"required#validation.config.name.required"`
	Type         string `json:"type" v:"required#validation.config.type.required"`
	Key          string `json:"key" v:"required#validation.config.key.required"`
	Value        string `json:"value"`
	DefaultValue string `json:"defaultValue"`
	Sort         int    `json:"sort" d:"0"`
	Desc         string `json:"desc"`
	basedto.StatusInp
	IsDefault bool `json:"isDefault" d:"false"`
}

// ========== 配置更新 ==========

// ConfigUpdateInp 更新配置
type ConfigUpdateInp struct {
	Id           string `json:"id" v:"required#validation.config.id.required"`
	Name         string `json:"name"`
	Value        string `json:"value"`
	DefaultValue string `json:"defaultValue"`
	Sort         int    `json:"sort"`
	Desc         string `json:"desc"`
	basedto.StatusInp
}

// ========== 配置删除 ==========

// ConfigDeleteInp 删除配置（复用 basedto.IdsInp）
type ConfigDeleteInp = basedto.IdsInp

// ========== 配置重置 ==========

// ConfigResetInp 重置为默认值（复用 basedto.IdsInp）
type ConfigResetInp = basedto.IdsInp

// ========== 配置分组 ==========

// ConfigGroupListModel 配置分组列表
type ConfigGroupListModel struct {
	List []*ConfigGroup `json:"list"`
}

// ConfigGroup 配置分组
type ConfigGroup struct {
	Group string `json:"group"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// ========== 按分组获取/更新配置 ==========

// GetConfigInp 获取指定分组的配置
type GetConfigInp struct {
	Group string `json:"group" p:"group" v:"required#validation.config.group.required"`
}

// GetConfigModel 配置输出
type GetConfigModel struct {
	List g.Map `json:"list"`
}

// UpdateConfigInp 更新指定分组的配置
type UpdateConfigInp struct {
	Group string `json:"group" p:"group" v:"required#validation.config.group.required"`
	List  g.Map  `json:"list" v:"required#validation.config.data.required"`
}

// ========== 配置同步 ==========

// ConfigSyncInp 同步配置
type ConfigSyncInp struct {
	Groups []string `json:"groups" dc:"要同步的分组，为空则同步全部"`
}

// ========== 配置导入导出 ==========

// ConfigExportInp 导出配置
type ConfigExportInp struct {
	Group string `json:"group" p:"group" v:"required#validation.config.group.required"`
}

// ConfigExportModel 导出配置输出
type ConfigExportModel struct {
	Group string `json:"group"`
	Data  g.Map  `json:"data"`
}

// ConfigImportInp 导入配置
type ConfigImportInp struct {
	Group    string `json:"group" v:"required#validation.config.group.required"`
	Data     g.Map  `json:"data" v:"required#validation.config.data.required"`
	Override bool   `json:"override" d:"false" dc:"是否覆盖已存在的配置"`
}

// ========== 批量创建配置（用于自动初始化） ==========

// ConfigBatchCreateInp 批量创建配置
type ConfigBatchCreateInp struct {
	Group   string            `json:"group" v:"required#validation.config.group.required"`
	Configs map[string]string `json:"configs" v:"required#validation.config.data.required"`
}
