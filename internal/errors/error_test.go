package errors_test

import (
	"context"
	"fmt"
	ierrs "iTi-FrameGo/internal/errors"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/i18n/gi18n"
	"github.com/gogf/gf/v2/util/gconv"
)

func TestError(t *testing.T) {
	fn := func() error {
		return gerror.NewCode(ierrs.ErrDB)
	}
	err := fn()
	gi18n.SetLanguage("zh-CN")
	tt := g.I18n()

	g.Dump(tt.T(context.Background(), "1000"))
	g.Dump(tt.T(context.Background(), err.Error()))

	if e, ok := err.(*gerror.Error); ok {
		fmt.Println(gconv.String(e.Code().Code()))
		g.Dump(tt.T(context.Background(), gconv.String(e.Code().Code())))
	}
}
