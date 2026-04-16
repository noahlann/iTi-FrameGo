package social

import (
	"iTi-FrameGo/internal/consts"
)

func init() {
	Register(&qqConnector{})
	Register(&wechatOAConnector{})
	Register(&wechatMiniAppPhoneConnector{})
	Register(&dingTalkConnector{})
	Register(&alipayMiniAppPhoneConnector{})
	_ = consts.SocialProviderAlipayMiniPhone
}
