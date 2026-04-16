package system

import (
	"context"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/internal/library/iorm/handler"
	"iTi-FrameGo/internal/library/iorm/hook"
	"iTi-FrameGo/internal/library/iplocation"
	"iTi-FrameGo/internal/library/queue"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/authdto"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	entityUtil "iTi-FrameGo/utility/entity"
	"iTi-FrameGo/utility/errs"
	"iTi-FrameGo/utility/excel"
	"iTi-FrameGo/utility/useragent"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysLoginLog struct{}

func NewSysLoginLog() *sSysLoginLog {
	return &sSysLoginLog{}
}

func init() {
	service.RegisterSysLoginLog(NewSysLoginLog())
}

// 登录日志Orm模型
func (s *sSysLoginLog) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.SysLoginLog.Ctx(ctx), option...)
}

// Export 导出登录日志
func (s *sSysLoginLog) Export(ctx context.Context, in *systemdto.LoginLogQueryInp) (err error) {
	list, totalCount, err := s.ListOrPage(ctx, in)
	if err != nil {
		return
	}

	// 字段的排序是依据tags的字段顺序，如果你不想使用默认的排序方式，可以直接定义 tags = []string{"字段名称", "字段名称2", ...}
	tags, err := entityUtil.GetEntityDescTags(systemdto.LoginLogExportModel{})
	if err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("登录日志导出字段"), err)
		return
	}

	var (
		fileName  = g.I18n().Tf(ctx, "sys.login_log.export.file_name", gctx.CtxId(ctx))
		sheetName = g.I18n().Tf(ctx, "sys.login_log.export.sheet_name", totalCount, basedto.CalPageCount(totalCount, in.GetPageSize()), in.Page, len(list))
		exports   []systemdto.LoginLogExportModel
	)

	if err = gconv.Scan(list, &exports); err != nil {
		err = errs.Wrap(ierrs.GenericConvertFailed("登录日志导出数据"), err)
		return
	}

	err = errs.Wrap(ierrs.GenericOperationFailed("登录日志导出"), excel.ExportByStructs(ctx, tags, exports, fileName, sheetName))
	return
}

// 获取登录日志列表
func (s *sSysLoginLog) ListOrPage(ctx context.Context, in *systemdto.LoginLogQueryInp) (list []*systemdto.LoginLogModel, totalCount int, err error) {
	mod := s.Model(ctx)

	// 查询登录时间
	if len(in.LoginAt) == 2 {
		mod = mod.WhereBetween(dao.SysLoginLog.Columns().LoginAt, in.LoginAt[0], in.LoginAt[1])
	}

	// 查询IP地址
	if in.LoginIp != "" {
		mod = mod.Where(dao.SysLoginLog.Columns().LoginIp, in.LoginIp)
	}

	// 登录主体
	if in.Subject != "" {
		mod = mod.WhereLike(dao.SysLoginLog.Columns().Subject, iorm.Like(in.Subject))
	}
	mod = mod.Hook(hook.AreaLabel).OrderDesc(dao.SysLoginLog.Columns().CreatedAt)
	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}
	if err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("登录日志列表"), err)
		return
	}

	for _, v := range list {
		if v.ResponseData.Contains("token") {
			v.ResponseData.Set("token", "******")
		}
		v.Os = useragent.GetOs(v.UserAgent)
		v.Browser = useragent.GetBrowser(v.UserAgent)
		v.SysLogId, err = dao.SysLog.Ctx(ctx).Fields(dao.SysLog.Columns().Id).Where(dao.SysLog.Columns().TraceId, v.TraceId).Value()
		if err != nil {
			return nil, 0, errs.Wrap(ierrs.GenericQueryFailed("关联请求日志"), err)
		}
	}
	return
}

// 删除登录日志
func (s *sSysLoginLog) Delete(ctx context.Context, in *basedto.IdsInp) (err error) {
	_, err = s.Model(ctx).WhereIn(dao.SysLoginLog.Columns().Id, in.Ids).Delete()
	if err != nil {
		err = errs.Wrap(ierrs.GenericDeleteFailed("登录日志"), err)
	}
	return
}

// Clean 清理过期登录日志
func (s *sSysLoginLog) Clean(ctx context.Context, retentionDays int) (err error) {
	if retentionDays <= 0 {
		retentionDays = 180
	}
	expireTime := gtime.Now().AddDate(0, 0, -retentionDays)
	result, err := dao.SysLoginLog.Ctx(ctx).
		Where(dao.SysLoginLog.Columns().CreatedAt+" < ?", expireTime).
		Delete()
	if err != nil {
		return errs.Wrap(ierrs.GenericOperationFailed("登录日志清理"), err)
	}
	affected, _ := result.RowsAffected()
	g.Log().Infof(ctx, "清理登录日志：删除 %d 条过期数据（保留%d天）", affected, retentionDays)
	return nil
}

// Push 推送登录日志
func (s *sSysLoginLog) Push(ctx context.Context, in *systemdto.LoginLogPushInp) {
	if in.Response == nil {
		in.Response = new(authdto.TokenModel)
	}

	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		g.Log().Warningf(ctx, "ctx not http request")
		return
	}

	clientIp := iplocation.GetClientIp(r)
	ipData, err := iplocation.GetLocation(ctx, clientIp)
	if err != nil {
		g.Log().Debugf(ctx, "location.GetLocation clientIp:%v, err:%+v", clientIp, err)
	}

	if ipData == nil {
		ipData = new(iplocation.IpLocationData)
	}

	models := &entity.SysLoginLog{
		UserId:          in.UserId,
		TraceId:         gctx.CtxId(ctx),
		LoginIp:         clientIp,
		LoginAt:         gtime.Now(),
		Subject:         in.Subject,
		LoginMethod:     in.Method,
		PrimaryFactor:   in.PrimaryFactor,
		ProviderKey:     in.ProviderKey,
		Device:          in.Device,
		RiskLevel:       in.RiskLevel,
		ChallengeResult: in.ChallengeResult,
		ProvinceId:      ipData.ProvinceCode,
		CityId:          ipData.CityCode,
		AreaId:          ipData.AreaCode,
		ResponseMessage: g.I18n().T(ctx, "sys.login_log.response.success"),
		UserAgent:       r.UserAgent(),
		ResponseData:    gjson.New(consts.NilJsonToString),
		ErrorData:       gjson.New(consts.NilJsonToString),
	}

	if in.Err != nil {
		models.ResponseMessage = in.Err.Error()
	}

	if in.Response != nil {
		models.ResponseData = gjson.New(in.Response)
	}

	if err = queue.Push(consts.QueueLoginLogTopic, models); err != nil {
		g.Log().Warningf(ctx, "push LoginLog err:%+v, models:%v", err, gjson.New(models).String())
	}
}

// RealWrite 真实写入
func (s *sSysLoginLog) RealWrite(ctx context.Context, models *entity.SysLoginLog) (err error) {
	if models.Id == "" {
		models.Id = guid.S()
	}
	_, err = dao.SysLoginLog.Ctx(ctx).Data(models).OmitEmptyData().Insert()
	if err != nil {
		err = errs.Wrap(ierrs.GenericWriteFailed("登录日志"), err)
	}
	return
}
