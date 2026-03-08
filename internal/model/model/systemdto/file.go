package systemdto

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"

	"github.com/gogf/gf/v2/os/gtime"
)

// ========== 文件列表 ==========

// FileQueryInp 文件列表查询
type FileQueryInp struct {
	*basedto.PageReq
	basedto.Sorters
	basedto.StatusInp
	basedto.CreatedAtRangeInp
	Filename  string `json:"filename" dc:"文件名（模糊搜索）"`
	Driver    string `json:"driver" dc:"存储驱动"`
	Kind      string `json:"kind" dc:"文件类型"`
	Extension string `json:"extension" dc:"扩展名"`
	CreatedBy string `json:"createdBy" dc:"创建人ID"`
}

// FileListModel 文件列表输出
type FileListModel struct {
	List []*FileItem `json:"list"`
}

// FileItem 文件项
type FileItem struct {
	Id        string      `json:"id"`
	Filename  string      `json:"filename"`
	FilePath  string      `json:"filePath"`
	Url       string      `json:"url"`
	FileHash  string      `json:"fileHash"`
	MimeType  string      `json:"mimeType"`
	FileSize  int64       `json:"fileSize"`
	Extension string      `json:"extension"`
	Kind      string      `json:"kind"`
	Driver    string      `json:"driver"`
	Status    int         `json:"status"`
	CreatedBy string      `json:"createdBy"`
	UpdatedBy string      `json:"updatedBy"`
	CreatedAt *gtime.Time `json:"createdAt"`
	UpdatedAt *gtime.Time `json:"updatedAt"`
	Remark    string      `json:"remark"`
}

// ========== 文件详情 ==========

// FileDetailInp 文件详情
type FileDetailInp struct {
	Id string `json:"id" v:"required#文件ID不能为空"`
}

// FileDetailModel 文件详情输出
type FileDetailModel struct {
	*entity.SysFile
	Url          string `json:"url"`
	FileSizeText string `json:"fileSizeText"`
	CreatorName  string `json:"creatorName"`
	UpdaterName  string `json:"updaterName"`
}

// ========== 文件更新 ==========

// FileUpdateInp 更新文件
type FileUpdateInp struct {
	Id     string `json:"id" v:"required#文件ID不能为空"`
	Remark string `json:"remark" dc:"备注"`
	basedto.StatusInp
}

// ========== 文件删除 ==========

// FileDeleteInp 删除文件（复用 basedto.IdsInp）
type FileDeleteInp = basedto.IdsInp

// ========== 文件统计 ==========

// FileStatsModel 文件统计
type FileStatsModel struct {
	TotalCount  int64         `json:"totalCount" dc:"总文件数"`
	TotalSize   int64         `json:"totalSize" dc:"总大小（字节）"`
	DriverStats []*DriverStat `json:"driverStats" dc:"按驱动统计"`
	KindStats   []*KindStat   `json:"kindStats" dc:"按类型统计"`
}

// DriverStat 驱动统计
type DriverStat struct {
	Driver string `json:"driver"`
	Count  int64  `json:"count"`
	Size   int64  `json:"size"`
}

// KindStat 类型统计
type KindStat struct {
	Kind  string `json:"kind"`
	Count int64  `json:"count"`
	Size  int64  `json:"size"`
}
