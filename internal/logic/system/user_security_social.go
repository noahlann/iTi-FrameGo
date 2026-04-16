package system

import (
	"context"
	"iTi-FrameGo/internal/dao"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/library/social"
	"iTi-FrameGo/internal/model/entity"
	"iTi-FrameGo/utility/errs"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
)

func (s *sSysUser) bindSocialAccount(ctx context.Context, userID string, result *social.Result) error {
	if result == nil || result.Principal == nil {
		return errs.New(ierrs.ErrAuthSocialProviderInvalid)
	}
	record := &entity.SysUserSocial{
		Id:           guid.S(),
		UserId:       userID,
		ProviderKey:  result.Principal.ProviderKey,
		ProviderType: result.Principal.ProviderType,
		AppId:        result.Principal.AppID,
		Subject:      result.Principal.Subject,
		OpenId:       result.Principal.OpenID,
		UnionId:      result.Principal.UnionID,
		Status:       1,
		BoundAt:      gtime.Now(),
		LastLoginAt:  gtime.Now(),
		CreatedAt:    gtime.Now(),
		UpdatedAt:    gtime.Now(),
	}
	if result.Profile != nil {
		record.Nickname = result.Profile.Nickname
		record.Avatar = result.Profile.Avatar
		record.ProfileJson = gjson.New(result.Profile)
	}
	if result.Claims != nil {
		record.ClaimsJson = gjson.New(result.Claims)
	}
	_, err := dao.SysUserSocial.Ctx(ctx).Data(record).Insert()
	return errs.Wrap(ierrs.ErrDB, err)
}
