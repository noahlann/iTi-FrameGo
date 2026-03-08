package hook

import (
	"iTi-FrameGo/internal/library/iorm/iaudit"

	"github.com/gogf/gf/v2/database/gdb"
)

// Option 预处理选项
type Option struct {
	DateTimeAudit bool // 时间日期审计 （created_at,updated_at）
	IdentityAudit bool // 身份审计 （created_by,updated_by）
}

// DefaultOption 默认预处理选项
var DefaultOption = &Option{
	DateTimeAudit: true,
	IdentityAudit: true,
}

func Model(m *gdb.Model, opt ...*Option) *gdb.Model {
	var option *Option
	if len(opt) > 0 {
		option = opt[0]
	} else {
		option = DefaultOption
	}
	if option.DateTimeAudit {
		m = m.Hook(iaudit.IdentityHook)
	}
	if option.IdentityAudit {
		// m = m.Hook()
	}
	return m
}
