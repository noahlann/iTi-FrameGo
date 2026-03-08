// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package system

import (
	"context"

	"iTi-FrameGo/api/system/area"
	"iTi-FrameGo/api/system/audit"
	"iTi-FrameGo/api/system/blacklist"
	"iTi-FrameGo/api/system/config"
	"iTi-FrameGo/api/system/dept"
	"iTi-FrameGo/api/system/dict"
	"iTi-FrameGo/api/system/event"
	"iTi-FrameGo/api/system/file"
	"iTi-FrameGo/api/system/log"
	"iTi-FrameGo/api/system/menu"
	"iTi-FrameGo/api/system/post"
	"iTi-FrameGo/api/system/resource"
	"iTi-FrameGo/api/system/role"
	"iTi-FrameGo/api/system/user"
)

type ISystemArea interface {
	List(ctx context.Context, req *area.ListReq) (res *area.ListRes, err error)
	Detail(ctx context.Context, req *area.DetailReq) (res *area.DetailRes, err error)
	Tree(ctx context.Context, req *area.TreeReq) (res *area.TreeRes, err error)
	GetByPid(ctx context.Context, req *area.GetByPidReq) (res *area.GetByPidRes, err error)
	Cascader(ctx context.Context, req *area.CascaderReq) (res *area.CascaderRes, err error)
}

type ISystemAudit interface {
	List(ctx context.Context, req *audit.ListReq) (res *audit.ListRes, err error)
	Page(ctx context.Context, req *audit.PageReq) (res *audit.PageRes, err error)
	Detail(ctx context.Context, req *audit.DetailReq) (res *audit.DetailRes, err error)
	Stats(ctx context.Context, req *audit.StatsReq) (res *audit.StatsRes, err error)
	Export(ctx context.Context, req *audit.ExportReq) (res *audit.ExportRes, err error)
	Delete(ctx context.Context, req *audit.DeleteReq) (res *audit.DeleteRes, err error)
}

type ISystemBlacklist interface {
	List(ctx context.Context, req *blacklist.ListReq) (res *blacklist.ListRes, err error)
	Page(ctx context.Context, req *blacklist.PageReq) (res *blacklist.PageRes, err error)
	Detail(ctx context.Context, req *blacklist.DetailReq) (res *blacklist.DetailRes, err error)
	CreateOrEdit(ctx context.Context, req *blacklist.CreateOrEditReq) (res *blacklist.CreateOrEditRes, err error)
	Delete(ctx context.Context, req *blacklist.DeleteReq) (res *blacklist.DeleteRes, err error)
	Status(ctx context.Context, req *blacklist.StatusReq) (res *blacklist.StatusRes, err error)
}

type ISystemConfig interface {
	List(ctx context.Context, req *config.ListReq) (res *config.ListRes, err error)
	Detail(ctx context.Context, req *config.DetailReq) (res *config.DetailRes, err error)
	Create(ctx context.Context, req *config.CreateReq) (res *config.CreateRes, err error)
	Update(ctx context.Context, req *config.UpdateReq) (res *config.UpdateRes, err error)
	Delete(ctx context.Context, req *config.DeleteReq) (res *config.DeleteRes, err error)
	Reset(ctx context.Context, req *config.ResetReq) (res *config.ResetRes, err error)
	GroupList(ctx context.Context, req *config.GroupListReq) (res *config.GroupListRes, err error)
	GetByGroup(ctx context.Context, req *config.GetByGroupReq) (res *config.GetByGroupRes, err error)
	UpdateByGroup(ctx context.Context, req *config.UpdateByGroupReq) (res *config.UpdateByGroupRes, err error)
	Sync(ctx context.Context, req *config.SyncReq) (res *config.SyncRes, err error)
	Export(ctx context.Context, req *config.ExportReq) (res *config.ExportRes, err error)
	Import(ctx context.Context, req *config.ImportReq) (res *config.ImportRes, err error)
}

type ISystemDept interface {
	List(ctx context.Context, req *dept.ListReq) (res *dept.ListRes, err error)
	Page(ctx context.Context, req *dept.PageReq) (res *dept.PageRes, err error)
	Detail(ctx context.Context, req *dept.DetailReq) (res *dept.DetailRes, err error)
	Create(ctx context.Context, req *dept.CreateReq) (res *dept.CreateRes, err error)
	Update(ctx context.Context, req *dept.UpdateReq) (res *dept.UpdateRes, err error)
	Delete(ctx context.Context, req *dept.DeleteReq) (res *dept.DeleteRes, err error)
	Tree(ctx context.Context, req *dept.TreeReq) (res *dept.TreeRes, err error)
	Status(ctx context.Context, req *dept.StatusReq) (res *dept.StatusRes, err error)
}

type ISystemDict interface {
	TypeList(ctx context.Context, req *dict.TypeListReq) (res *dict.TypeListRes, err error)
	TypePage(ctx context.Context, req *dict.TypePageReq) (res *dict.TypePageRes, err error)
	TypeDetail(ctx context.Context, req *dict.TypeDetailReq) (res *dict.TypeDetailRes, err error)
	TypeCreate(ctx context.Context, req *dict.TypeCreateReq) (res *dict.TypeCreateRes, err error)
	TypeUpdate(ctx context.Context, req *dict.TypeUpdateReq) (res *dict.TypeUpdateRes, err error)
	TypeDelete(ctx context.Context, req *dict.TypeDeleteReq) (res *dict.TypeDeleteRes, err error)
	TypeStatus(ctx context.Context, req *dict.TypeStatusReq) (res *dict.TypeStatusRes, err error)
	DataList(ctx context.Context, req *dict.DataListReq) (res *dict.DataListRes, err error)
	DataPage(ctx context.Context, req *dict.DataPageReq) (res *dict.DataPageRes, err error)
	DataDetail(ctx context.Context, req *dict.DataDetailReq) (res *dict.DataDetailRes, err error)
	DataCreate(ctx context.Context, req *dict.DataCreateReq) (res *dict.DataCreateRes, err error)
	DataUpdate(ctx context.Context, req *dict.DataUpdateReq) (res *dict.DataUpdateRes, err error)
	DataDelete(ctx context.Context, req *dict.DataDeleteReq) (res *dict.DataDeleteRes, err error)
	DataStatus(ctx context.Context, req *dict.DataStatusReq) (res *dict.DataStatusRes, err error)
	GetDataByTypeCode(ctx context.Context, req *dict.GetDataByTypeCodeReq) (res *dict.GetDataByTypeCodeRes, err error)
}

type ISystemEvent interface {
	List(ctx context.Context, req *event.ListReq) (res *event.ListRes, err error)
	Page(ctx context.Context, req *event.PageReq) (res *event.PageRes, err error)
	Detail(ctx context.Context, req *event.DetailReq) (res *event.DetailRes, err error)
	HandleList(ctx context.Context, req *event.HandleListReq) (res *event.HandleListRes, err error)
	HandlePage(ctx context.Context, req *event.HandlePageReq) (res *event.HandlePageRes, err error)
	Stats(ctx context.Context, req *event.StatsReq) (res *event.StatsRes, err error)
	Retry(ctx context.Context, req *event.RetryReq) (res *event.RetryRes, err error)
	BatchRetry(ctx context.Context, req *event.BatchRetryReq) (res *event.BatchRetryRes, err error)
	Metrics(ctx context.Context, req *event.MetricsReq) (res *event.MetricsRes, err error)
	RegisteredEvents(ctx context.Context, req *event.RegisteredEventsReq) (res *event.RegisteredEventsRes, err error)
	Delete(ctx context.Context, req *event.DeleteReq) (res *event.DeleteRes, err error)
}

type ISystemFile interface {
	Detail(ctx context.Context, req *file.DetailReq) (res *file.DetailRes, err error)
	List(ctx context.Context, req *file.ListReq) (res *file.ListRes, err error)
	Page(ctx context.Context, req *file.PageReq) (res *file.PageRes, err error)
	Update(ctx context.Context, req *file.UpdateReq) (res *file.UpdateRes, err error)
	Delete(ctx context.Context, req *file.DeleteReq) (res *file.DeleteRes, err error)
	Stats(ctx context.Context, req *file.StatsReq) (res *file.StatsRes, err error)
}

type ISystemLog interface {
	EmsLogList(ctx context.Context, req *log.EmsLogListReq) (res *log.EmsLogListRes, err error)
	EmsLogPage(ctx context.Context, req *log.EmsLogPageReq) (res *log.EmsLogPageRes, err error)
	EmsLogDetail(ctx context.Context, req *log.EmsLogDetailReq) (res *log.EmsLogDetailRes, err error)
	EmsLogDelete(ctx context.Context, req *log.EmsLogDeleteReq) (res *log.EmsLogDeleteRes, err error)
	AccessLogList(ctx context.Context, req *log.AccessLogListReq) (res *log.AccessLogListRes, err error)
	AccessLogPage(ctx context.Context, req *log.AccessLogPageReq) (res *log.AccessLogPageRes, err error)
	AccessLogDetail(ctx context.Context, req *log.AccessLogDetailReq) (res *log.AccessLogDetailRes, err error)
	AccessLogDelete(ctx context.Context, req *log.AccessLogDeleteReq) (res *log.AccessLogDeleteRes, err error)
	LoginLogList(ctx context.Context, req *log.LoginLogListReq) (res *log.LoginLogListRes, err error)
	LoginLogPage(ctx context.Context, req *log.LoginLogPageReq) (res *log.LoginLogPageRes, err error)
	LoginLogDelete(ctx context.Context, req *log.LoginLogDeleteReq) (res *log.LoginLogDeleteRes, err error)
	LoginLogExport(ctx context.Context, req *log.LoginLogExportReq) (res *log.LoginLogExportRes, err error)
	SmsLogList(ctx context.Context, req *log.SmsLogListReq) (res *log.SmsLogListRes, err error)
	SmsLogPage(ctx context.Context, req *log.SmsLogPageReq) (res *log.SmsLogPageRes, err error)
	SmsLogDetail(ctx context.Context, req *log.SmsLogDetailReq) (res *log.SmsLogDetailRes, err error)
	SmsLogDelete(ctx context.Context, req *log.SmsLogDeleteReq) (res *log.SmsLogDeleteRes, err error)
}

type ISystemMenu interface {
	List(ctx context.Context, req *menu.ListReq) (res *menu.ListRes, err error)
	Page(ctx context.Context, req *menu.PageReq) (res *menu.PageRes, err error)
	Detail(ctx context.Context, req *menu.DetailReq) (res *menu.DetailRes, err error)
	Create(ctx context.Context, req *menu.CreateReq) (res *menu.CreateRes, err error)
	Update(ctx context.Context, req *menu.UpdateReq) (res *menu.UpdateRes, err error)
	Delete(ctx context.Context, req *menu.DeleteReq) (res *menu.DeleteRes, err error)
	Tree(ctx context.Context, req *menu.TreeReq) (res *menu.TreeRes, err error)
	UserMenuTree(ctx context.Context, req *menu.UserMenuTreeReq) (res *menu.UserMenuTreeRes, err error)
	Status(ctx context.Context, req *menu.StatusReq) (res *menu.StatusRes, err error)
}

type ISystemPost interface {
	List(ctx context.Context, req *post.ListReq) (res *post.ListRes, err error)
	Page(ctx context.Context, req *post.PageReq) (res *post.PageRes, err error)
	Detail(ctx context.Context, req *post.DetailReq) (res *post.DetailRes, err error)
	Create(ctx context.Context, req *post.CreateReq) (res *post.CreateRes, err error)
	Update(ctx context.Context, req *post.UpdateReq) (res *post.UpdateRes, err error)
	Delete(ctx context.Context, req *post.DeleteReq) (res *post.DeleteRes, err error)
	Status(ctx context.Context, req *post.StatusReq) (res *post.StatusRes, err error)
}

type ISystemResource interface {
	List(ctx context.Context, req *resource.ListReq) (res *resource.ListRes, err error)
	Page(ctx context.Context, req *resource.PageReq) (res *resource.PageRes, err error)
	Detail(ctx context.Context, req *resource.DetailReq) (res *resource.DetailRes, err error)
	Create(ctx context.Context, req *resource.CreateReq) (res *resource.CreateRes, err error)
	Update(ctx context.Context, req *resource.UpdateReq) (res *resource.UpdateRes, err error)
	Delete(ctx context.Context, req *resource.DeleteReq) (res *resource.DeleteRes, err error)
	Sync(ctx context.Context, req *resource.SyncReq) (res *resource.SyncRes, err error)
	Group(ctx context.Context, req *resource.GroupReq) (res *resource.GroupRes, err error)
	Status(ctx context.Context, req *resource.StatusReq) (res *resource.StatusRes, err error)
	CheckCode(ctx context.Context, req *resource.CheckCodeReq) (res *resource.CheckCodeRes, err error)
}

type ISystemRole interface {
	List(ctx context.Context, req *role.ListReq) (res *role.ListRes, err error)
	Page(ctx context.Context, req *role.PageReq) (res *role.PageRes, err error)
	Detail(ctx context.Context, req *role.DetailReq) (res *role.DetailRes, err error)
	Create(ctx context.Context, req *role.CreateReq) (res *role.CreateRes, err error)
	Update(ctx context.Context, req *role.UpdateReq) (res *role.UpdateRes, err error)
	Delete(ctx context.Context, req *role.DeleteReq) (res *role.DeleteRes, err error)
	Tree(ctx context.Context, req *role.TreeReq) (res *role.TreeRes, err error)
	Status(ctx context.Context, req *role.StatusReq) (res *role.StatusRes, err error)
	CheckCode(ctx context.Context, req *role.CheckCodeReq) (res *role.CheckCodeRes, err error)
}

type ISystemUser interface {
	Detail(ctx context.Context, req *user.DetailReq) (res *user.DetailRes, err error)
	List(ctx context.Context, req *user.ListReq) (res *user.ListRes, err error)
	Page(ctx context.Context, req *user.PageReq) (res *user.PageRes, err error)
	Create(ctx context.Context, req *user.CreateReq) (res *user.CreateRes, err error)
	Update(ctx context.Context, req *user.UpdateReq) (res *user.UpdateRes, err error)
	Delete(ctx context.Context, req *user.DeleteReq) (res *user.DeleteRes, err error)
	CheckDuplicated(ctx context.Context, req *user.CheckDuplicatedReq) (res *user.CheckDuplicatedRes, err error)
	AttributeList(ctx context.Context, req *user.AttributeListReq) (res *user.AttributeListRes, err error)
	AttributePage(ctx context.Context, req *user.AttributePageReq) (res *user.AttributePageRes, err error)
	AttributeCreate(ctx context.Context, req *user.AttributeCreateReq) (res *user.AttributeCreateRes, err error)
	AttributeUpdate(ctx context.Context, req *user.AttributeUpdateReq) (res *user.AttributeUpdateRes, err error)
	AttributeDelete(ctx context.Context, req *user.AttributeDeleteReq) (res *user.AttributeDeleteRes, err error)
	AttributeGetByUser(ctx context.Context, req *user.AttributeGetByUserReq) (res *user.AttributeGetByUserRes, err error)
	AttributeGetByGroup(ctx context.Context, req *user.AttributeGetByGroupReq) (res *user.AttributeGetByGroupRes, err error)
	AttributeGetGroups(ctx context.Context, req *user.AttributeGetGroupsReq) (res *user.AttributeGetGroupsRes, err error)
	AttributeBatchSet(ctx context.Context, req *user.AttributeBatchSetReq) (res *user.AttributeBatchSetRes, err error)
}
