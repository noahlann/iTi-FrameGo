// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysFile is the golang structure for table sys_file.
type SysFile struct {
	Id         string      `json:"id"         orm:"id"          description:"主键ID"`
	Filename   string      `json:"filename"   orm:"filename"    description:"原始文件名"`
	FilePath   string      `json:"filePath"   orm:"file_path"   description:"文件路径"`
	Url        string      `json:"url"        orm:"url"         description:"文件访问地址"`
	FileHash   string      `json:"fileHash"   orm:"file_hash"   description:"Hash值"`
	FileKey    string      `json:"fileKey"    orm:"file_key"    description:"文件Key（hash+扩展名）"`
	MimeType   string      `json:"mimeType"   orm:"mime_type"   description:"扩展类型"`
	FileSize   int64       `json:"fileSize"   orm:"file_size"   description:"文件大小(bytes)"`
	Extension  string      `json:"extension"  orm:"extension"   description:"扩展名"`
	Kind       string      `json:"kind"       orm:"kind"        description:"上传类型"`
	Driver     string      `json:"driver"     orm:"driver"      description:"存储驱动 local:本地 aliyun:阿里云oss tencent:腾讯云oss等"`
	DriverInfo *gjson.Json `json:"driverInfo" orm:"driver_info" description:"驱动数据"`
	Metadata   *gjson.Json `json:"metadata"   orm:"metadata"    description:"元数据"`
	Status     int         `json:"status"     orm:"status"      description:"状态：0-禁用 1-启用"`
	CreatedBy  string      `json:"createdBy"  orm:"created_by"  description:"创建人ID"`
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:"创建时间"`
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  description:"更新时间"`
	UpdatedBy  string      `json:"updatedBy"  orm:"updated_by"  description:"更新人ID"`
	Remark     string      `json:"remark"     orm:"remark"      description:"备注"`
}
