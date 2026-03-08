package systemdto

import (
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/internal/model/model/basedto"
)

// 日志查询参数
type SysLogQueryInp struct {
	*basedto.PageReq
	TraceId       string  `json:"TraceId"          dc:"链路ID"`
	UserId        string  `json:"userId"       dc:"用户ID"`
	ExecutionTime string  `json:"executionTime"     dc:"执行耗时"`
	Method        string  `json:"method"         dc:"请求方式"`
	Url           string  `json:"url"            dc:"请求路径"`
	Ip            string  `json:"ip"             dc:"访问IP"`
	ResponseCode  string  `json:"responseCode"      dc:"状态码"`
	CreatedAt     []int64 `json:"createdAt"      dc:"创建时间"`
	Keyword       string  `json:"keyword"        dc:"关键词"`
}

// 日志返回模型
type SysLogModel struct {
	entity.SysLog
	UserName    string `json:"userName"`
	Region      string `json:"region"`
	AreaLabel   string `json:"areaLabel"    dc:"城市标签"`
	Tags        string `json:"tags"         dc:"接口所属的标签，用于接口分类"`
	Summary     string `json:"summary"      dc:"接口/参数概要描述"`
	Description string `json:"description"  dc:"接口/参数详细描述"`
}
