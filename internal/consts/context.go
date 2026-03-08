package consts

type CtxKey string

const (
	ContextHttpKey     CtxKey = "httpContext" // http自定义上下文变量
	ContextKeyCronArgs CtxKey = "cronArgs"    // 定时任务参数
	ContextKeyCronSn   CtxKey = "cronSn"      // 定时任务序列号
)
