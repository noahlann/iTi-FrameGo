package middleware

import (
	"iTi-FrameGo/internal/library/response"
	"iTi-FrameGo/internal/library/routemeta"
	"iTi-FrameGo/utility/validate"
	"reflect"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"
)

// PreFilter 请求输入预处理
func (s *sMiddleware) PreFilter(r *ghttp.Request) {
	router := routemeta.GetRequestRoute(r)
	if router == nil {
		r.Middleware.Next()
		return
	}

	funcInfo := router.Handler.Info
	if funcInfo.Type.NumIn() != 2 {
		r.Middleware.Next()
		return
	}

	inputType := funcInfo.Type.In(1)
	var inputObject reflect.Value
	if inputType.Kind() == reflect.Ptr {
		inputObject = reflect.New(inputType.Elem())
	} else {
		inputObject = reflect.New(inputType.Elem()).Elem()
	}

	if err := r.Parse(inputObject.Interface()); err != nil {
		response.Exit(r, err)
		return
	}

	if _, ok := inputObject.Interface().(validate.Filter); !ok {
		r.Middleware.Next()
		return
	}

	if err := validate.PreFilter(r.Context(), inputObject.Interface()); err != nil {
		response.Exit(r, err)
		return
	}

	r.SetParamMap(gconv.Map(inputObject.Interface()))
	r.Middleware.Next()
}
