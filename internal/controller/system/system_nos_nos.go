package system

import (
	"context"

	"iTi-FrameGo/api/system/nos"
	"iTi-FrameGo/internal/service"
)

func (c *ControllerNos) Rename(ctx context.Context, req *nos.RenameReq) (res *nos.RenameRes, err error) {
	err = service.SysNos().Rename(ctx, &req.NosObjectRenameInp)
	return &nos.RenameRes{}, err
}

func (c *ControllerNos) Delete(ctx context.Context, req *nos.DeleteReq) (res *nos.DeleteRes, err error) {
	err = service.SysNos().Delete(ctx, &req.NosObjectDeleteInp)
	return &nos.DeleteRes{}, err
}

func (c *ControllerNos) UpdateVirtualPath(ctx context.Context, req *nos.UpdateVirtualPathReq) (res *nos.UpdateVirtualPathRes, err error) {
	err = service.SysNos().UpdateVirtualPath(ctx, &req.NosObjectVirtualPathInp)
	return &nos.UpdateVirtualPathRes{}, err
}

func (c *ControllerNos) UpdateTags(ctx context.Context, req *nos.UpdateTagsReq) (res *nos.UpdateTagsRes, err error) {
	err = service.SysNos().UpdateTags(ctx, &req.NosObjectTagsInp)
	return &nos.UpdateTagsRes{}, err
}

func (c *ControllerNos) VersionList(ctx context.Context, req *nos.VersionListReq) (res *nos.VersionListRes, err error) {
	model, err := service.SysNos().VersionList(ctx, &req.NosRevisionQueryInp)
	if err != nil {
		return nil, err
	}
	return &nos.VersionListRes{NosRevisionListModel: model}, nil
}

func (c *ControllerNos) RestoreVersion(ctx context.Context, req *nos.RestoreVersionReq) (res *nos.RestoreVersionRes, err error) {
	err = service.SysNos().RestoreVersion(ctx, &req.NosRevisionRestoreInp)
	return &nos.RestoreVersionRes{}, err
}

func (c *ControllerNos) CreateShare(ctx context.Context, req *nos.CreateShareReq) (res *nos.CreateShareRes, err error) {
	model, err := service.SysNos().CreateShare(ctx, &req.NosShareCreateInp)
	if err != nil {
		return nil, err
	}
	return &nos.CreateShareRes{NosShareModel: model}, nil
}

func (c *ControllerNos) RevokeShare(ctx context.Context, req *nos.RevokeShareReq) (res *nos.RevokeShareRes, err error) {
	err = service.SysNos().RevokeShare(ctx, &req.NosShareRevokeInp)
	return &nos.RevokeShareRes{}, err
}

func (c *ControllerNos) CreateMigrationTask(ctx context.Context, req *nos.CreateMigrationTaskReq) (res *nos.CreateMigrationTaskRes, err error) {
	model, err := service.SysNos().CreateMigrationTask(ctx, &req.NosMigrationTaskCreateInp)
	if err != nil {
		return nil, err
	}
	return &nos.CreateMigrationTaskRes{NosMigrationTaskModel: model}, nil
}

func (c *ControllerNos) GetMigrationTask(ctx context.Context, req *nos.GetMigrationTaskReq) (res *nos.GetMigrationTaskRes, err error) {
	model, err := service.SysNos().GetMigrationTask(ctx, &req.NosMigrationTaskDetailInp)
	if err != nil {
		return nil, err
	}
	return &nos.GetMigrationTaskRes{NosMigrationTaskDetailModel: model}, nil
}

func (c *ControllerNos) RetryMigrationTask(ctx context.Context, req *nos.RetryMigrationTaskReq) (res *nos.RetryMigrationTaskRes, err error) {
	err = service.SysNos().RetryMigrationTask(ctx, &req.NosMigrationTaskActionInp)
	return &nos.RetryMigrationTaskRes{}, err
}

func (c *ControllerNos) CancelMigrationTask(ctx context.Context, req *nos.CancelMigrationTaskReq) (res *nos.CancelMigrationTaskRes, err error) {
	err = service.SysNos().CancelMigrationTask(ctx, &req.NosMigrationTaskActionInp)
	return &nos.CancelMigrationTaskRes{}, err
}
