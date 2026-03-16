package system

import (
	"context"
	"fmt"
	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/config"
	"iTi-FrameGo/internal/library/contexts"
	"iTi-FrameGo/internal/library/iorm"
	"iTi-FrameGo/internal/library/iorm/handler"
	"iTi-FrameGo/internal/library/iorm/hook"
	"iTi-FrameGo/internal/library/iplocation"
	"iTi-FrameGo/internal/library/queue"
	"iTi-FrameGo/internal/library/routemeta"
	"iTi-FrameGo/internal/library/token"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
	"iTi-FrameGo/internal/model/model/systemdto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/cfg"
	"iTi-FrameGo/utility/errs"
	"iTi-FrameGo/utility/validate"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gmode"
	"github.com/gogf/gf/v2/util/guid"
)

type sSysLog struct{}

func NewSysLog() *sSysLog {
	return &sSysLog{}
}

func init() {
	service.RegisterSysLog(NewSysLog())
}

// Model 请求日志Orm模型
func (s *sSysLog) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.SysLog.Ctx(ctx), option...)
}

// RealWrite 真实写入
func (s *sSysLog) RealWrite(ctx context.Context, log *entity.SysLog) (err error) {
	if log.Id == "" {
		log.Id = guid.S()
	}
	_, err = dao.SysLog.Ctx(ctx).Data(log).Unscoped().OmitEmptyData().Insert()
	if err != nil {
		err = errs.Wrap(ierrs.GenericWriteFailed("请求日志"), err)
	}
	return
}

func (s *sSysLog) Detail(ctx context.Context, in *basedto.IdInp) (res *systemdto.SysLogModel, err error) {
	mod := s.Model(ctx)

	// count, err := service.SysLoginLog().Model(ctx).
	// 	LeftJoinOnFields(dao.SysLog.Table(), dao.SysLoginLog.Columns().ReqId, "=", dao.SysLog.Columns().ReqId).
	// 	WherePrefix(dao.SysLog.Table(), dao.SysLog.Columns().Id, in.Id).Count()
	// if err != nil {
	// 	return nil, err
	// }

	// if count > 0 {
	// 	mod = dao.SysLog.Ctx(ctx)
	// }

	if err = mod.Hook(hook.AreaLabel).WherePri(in.Id).Scan(&res); err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("请求日志详情"), err)
		return
	}

	if res == nil {
		return
	}

	route := routemeta.GetByMethodPath(res.Method, res.Url)
	if route != nil {
		res.Tags = route.Tags
		res.Summary = route.Summary
		res.Description = route.Description
	}

	if cfg.IsDemo(ctx) {
		res.Headers = gjson.New(`{
		   "none": [
		       "` + consts.DemoTips + `"
		   ]
		}`)
	}
	return
}

// 删除请求日志
func (s *sSysLog) Delete(ctx context.Context, in *basedto.IdsInp) (err error) {
	_, err = s.Model(ctx).WhereIn(dao.SysLog.Columns().Id, in.Ids).Delete()
	if err != nil {
		err = errs.Wrap(ierrs.GenericDeleteFailed("请求日志"), err)
	}
	return
}

// Clean 清理过期请求日志
func (s *sSysLog) Clean(ctx context.Context, retentionDays int) (err error) {
	if retentionDays <= 0 {
		retentionDays = 180
	}
	expireTime := gtime.Now().AddDate(0, 0, -retentionDays)
	result, err := dao.SysLog.Ctx(ctx).
		Where(dao.SysLog.Columns().CreatedAt+" < ?", expireTime).
		Delete()
	if err != nil {
		return errs.Wrap(ierrs.GenericOperationFailed("请求日志清理"), err)
	}
	affected, _ := result.RowsAffected()
	g.Log().Infof(ctx, "清理请求日志：删除 %d 条过期数据（保留%d天）", affected, retentionDays)
	return nil
}

// 请求日志列表
func (s *sSysLog) ListOrPage(ctx context.Context, in *systemdto.SysLogQueryInp) (list []*systemdto.SysLogModel, totalCount int, err error) {
	cols := dao.SysLog.Columns()
	mod := s.Model(ctx).FieldsEx(cols.QueryParams, cols.Headers, cols.BodyParams, cols.ResponseData)

	// 访问路径
	if in.Url != "" {
		mod = mod.WhereLike(cols.Url, iorm.Like(in.Url))
	}

	// 链路ID
	if in.TraceId != "" {
		mod = mod.Where(cols.TraceId, in.TraceId)
	}

	// 请求方式
	if in.Method != "" {
		mod = mod.Where(cols.Method, in.Method)
	}

	// 用户
	if in.UserId != "" {
		mod = mod.Where(cols.UserId, in.UserId)
	}

	// 访问IP
	if in.Ip != "" {
		mod = mod.WhereLike(cols.Ip, iorm.Like(in.Ip))
	}

	// 日期范围
	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, gtime.New(in.CreatedAt[0]), gtime.New(in.CreatedAt[1]))
	}

	// 状态码
	if in.ResponseCode != "" {
		mod = mod.Where(cols.ResponseCode, in.ResponseCode)
	}

	// 请求耗时
	if validate.InSlice(consts.HTTPHandlerTimeValues, in.ExecutionTime) {
		mod = mod.Where(gdb.Raw(fmt.Sprintf("(`%s` %v)", cols.ExecutionTime, in.ExecutionTime)))
	}

	// 非生产环境，允许关键词查询日志
	// 生成环境使用需谨慎，日志量大易产生慢日志
	if !gmode.IsProduct() && in.Keyword != "" {
		filterColumns := map[string]string{
			cols.QueryParams:     "LIKE",
			cols.BodyParams:      "LIKE",
			cols.Headers:         "LIKE",
			cols.ErrorData:       "LIKE",
			cols.ResponseMessage: "LIKE",
		}
		mod = iorm.FilterKeywordsWithOr(mod, filterColumns, in.Keyword)
	}

	mod = mod.Hook(hook.AreaLabel).OrderDesc(cols.CreatedAt)
	if in.Pagination() {
		err = mod.Page(in.GetPage(), in.GetPageSize()).ScanAndCount(&list, &totalCount, false)
	} else {
		err = mod.Limit(consts.DefaultLimit).Scan(&list)
	}
	if err != nil {
		err = errs.Wrap(ierrs.GenericQueryFailed("请求日志列表"), err)
		return
	}

	for _, v := range list {
		memberName, err := dao.SysUser.Ctx(ctx).Fields(dao.SysUser.Columns().Realname).WherePri(v.UserId).Value()
		if err != nil {
			err = errs.Wrap(ierrs.GenericQueryFailed("日志关联用户"), err)
			return list, totalCount, err
		}
		v.UserName = memberName.String()

		if v.UserName == "" {
			v.UserName = g.I18n().T(ctx, "sys.log.user.anonymous")
		}

		// 截取请求url路径
		if gstr.Contains(v.Url, "?") {
			v.Url = gstr.StrTillEx(v.Url, "?")
		}

		route := routemeta.GetByMethodPath(v.Method, v.Url)
		if route != nil {
			v.Tags = route.Tags
			v.Summary = route.Summary
			v.Description = route.Description
		}

		if cfg.IsDemo(ctx) {
			v.Headers = gjson.New(`{
			   "none": [
			       "` + consts.DemoTips + `"
			   ]
			}`)
		}
	}
	return
}

// AutoLog 根据配置自动记录请求日志
func (s *sSysLog) AutoLog(ctx context.Context) error {
	return g.Try(ctx, func(ctx context.Context) {
		var err error
		defer func() {
			if err != nil {
				g.Log().Error(ctx, "autoLog err:%+v", err)
			}
		}()

		config, err := config.GetLog(ctx)
		if err != nil {
			return
		}

		if !config.Enabled {
			return
		}

		data := s.AnalysisLog(ctx)

		if ok := validate.InSliceExistStr(config.SkipCode, gconv.String(data.ResponseCode)); ok {
			return
		}

		if config.Queue {
			err = queue.Push(consts.QueueLogTopic, data)
			return
		}

		err = s.RealWrite(ctx, data)
	})
}

// AnalysisLog 解析日志数据
func (s *sSysLog) AnalysisLog(ctx context.Context) *entity.SysLog {
	var (
		mctx            = contexts.Get(ctx)
		response        = mctx.Response
		request         = ghttp.RequestFromCtx(ctx)
		clientIp        = iplocation.GetClientIp(request)
		bodyParams      = gjson.New(consts.NilJsonToString)
		queryParams     = gjson.New(request.URL.Query())
		headers         = gjson.New(consts.NilJsonToString)
		responseData    = gjson.New(consts.NilJsonToString)
		errorData       = gjson.New(consts.NilJsonToString)
		data            *entity.SysLog
		responseCode    int
		responseMessage string
		traceID         string
		timestamp       int64
		executionTime   int64
	)

	// 响应数据
	if response != nil {
		responseCode = response.Code
		responseMessage = response.Message
		traceID = response.TraceID
		timestamp = response.Timestamp
		if len(gconv.String(response.Error)) > 0 {
			errorData = gjson.New(response.Error)
		}
		if len(gconv.String(response.Data)) > 0 {
			responseData = gjson.New(response.Data)
		}
	}

	if timestamp == 0 {
		timestamp = gtime.Timestamp()
	}

	// 请求头
	if reqHeadersBytes, _ := gjson.New(request.Header).MarshalJSON(); len(reqHeadersBytes) > 0 {
		headers = gjson.New(reqHeadersBytes)
	}

	// body参数 会将post的form也一并加入
	if body, ok := mctx.Data["request.body"].(*gjson.Json); ok {
		bodyParams = body
	}

	// post表单
	postForm := gjson.New(gconv.String(request.PostForm)).Map()
	if len(postForm) > 0 {
		for k, v := range postForm {
			bodyParams.MustSet(k, v)
		}
	}

	if bodyParams.IsNil() || len(bodyParams.Map()) == 0 {
		bodyParams = gjson.New(consts.NilJsonToString)
	} else {
		// 隐藏明文显示的密码
		for k := range bodyParams.Map() {
			if gstr.ContainsI(k, "password") {
				bodyParams.MustSet(k, "******")
			}
		}
	}

	ipData, err := iplocation.GetLocation(ctx, clientIp)
	if err != nil {
		g.Log().Debugf(ctx, "location.GetLocation clientIp:%v, err:%+v", clientIp, err)
	}

	if ipData == nil {
		ipData = new(iplocation.IpLocationData)
	}

	// 请求耗时
	if tt, ok := mctx.Data["request.executionTime"].(int64); ok {
		executionTime = tt
	}

	headers.MustAppend("Enter-Time", request.EnterTime.String())

	data = &entity.SysLog{
		Id:              "",
		UserId:          token.UserId(ctx),
		TraceId:         traceID,
		Name:            "",
		Method:          request.Method,
		Url:             request.URL.Path,
		Ip:              clientIp,
		ProvinceId:      ipData.ProvinceCode,
		CityId:          ipData.CityCode,
		AreaId:          ipData.AreaCode,
		UserAgent:       request.Header.Get("User-Agent"),
		Headers:         s.SimplifyHeaderParams(headers),
		QueryParams:     queryParams,
		BodyParams:      bodyParams,
		ResponseCode:    responseCode,
		ResponseMessage: responseMessage,
		ResponseData:    responseData,
		ErrorData:       errorData,
		ExecutionTime:   executionTime,
		Timestamp:       timestamp,
		CreatedAt:       request.EnterTime,
		UpdatedAt:       gtime.Now(),
	}
	return data
}

// SimplifyHeaderParams 过滤掉请求头中的大参数
func (s *sSysLog) SimplifyHeaderParams(data *gjson.Json) *gjson.Json {
	if data == nil || data.IsNil() {
		return data
	}
	var filters = []string{"Accept", "Authorization", "Cookie"}
	for _, filter := range filters {
		v := data.Get(filter)
		if len(v.String()) > 128 {
			data.MustRemove(filter)
		}
	}
	return data
}
