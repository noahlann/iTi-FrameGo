package api

import (
	"context"
	"io"
	"mime/multipart"

	"iTi-FrameGo/api/api/common"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/model/model/commondto"
	"iTi-FrameGo/internal/service"
	httpx "iTi-FrameGo/utility/http"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerCommon) ObjectUpload(ctx context.Context, req *common.ObjectUploadReq) (res *common.ObjectUploadRes, err error) {
	files := make([]*multipart.FileHeader, 0, len(req.Contents))
	for _, content := range req.Contents {
		if content == nil || content.FileHeader == nil {
			continue
		}
		files = append(files, content.FileHeader)
	}
	model, err := service.Nos().UploadObjects(ctx, files, &commondto.NosObjectUploadInp{
		Driver:      req.Driver,
		VirtualPath: req.VirtualPath,
		Tags:        req.Tags,
		Visibility:  req.Visibility,
	})
	if err != nil {
		return nil, err
	}
	return &common.ObjectUploadRes{NosObjectUploadModel: model}, nil
}

func (c *ControllerCommon) ObjectOverwrite(ctx context.Context, req *common.ObjectOverwriteReq) (res *common.ObjectOverwriteRes, err error) {
	if req.Content == nil || req.Content.FileHeader == nil {
		return nil, gerror.NewCode(ierrs.ErrNosContentRequired)
	}
	item, err := service.Nos().OverwriteObject(ctx, req.ObjectId, req.Content.FileHeader)
	if err != nil {
		return nil, err
	}
	return &common.ObjectOverwriteRes{NosObjectUploadItem: item}, nil
}

func (c *ControllerCommon) MultipartInitiate(ctx context.Context, req *common.MultipartInitiateReq) (res *common.MultipartInitiateRes, err error) {
	model, err := service.Nos().InitiateMultipart(ctx, &req.NosMultipartInitiateInp)
	if err != nil {
		return nil, err
	}
	return &common.MultipartInitiateRes{NosMultipartInitiateModel: model}, nil
}

func (c *ControllerCommon) MultipartUploadPart(ctx context.Context, req *common.MultipartUploadPartReq) (res *common.MultipartUploadPartRes, err error) {
	var content []byte
	if req.Content != nil {
		reader, openErr := req.Content.Open()
		if openErr != nil {
			return nil, openErr
		}
		defer reader.Close()
		content, err = io.ReadAll(reader)
		if err != nil {
			return nil, err
		}
	} else {
		content = ghttp.RequestFromCtx(ctx).GetBody()
	}
	if len(content) == 0 {
		return nil, gerror.NewCode(ierrs.ErrNosContentRequired)
	}
	model, err := service.Nos().UploadMultipartPart(ctx, &commondto.NosMultipartUploadPartInp{UploadId: req.UploadId, PartNumber: req.PartNumber, Size: req.Size}, content)
	if err != nil {
		return nil, err
	}
	return &common.MultipartUploadPartRes{NosMultipartUploadPartModel: model}, nil
}

func (c *ControllerCommon) MultipartProgress(ctx context.Context, req *common.MultipartProgressReq) (res *common.MultipartProgressRes, err error) {
	progress, err := service.Nos().GetMultipartProgress(ctx, req.UploadId)
	if err != nil {
		return nil, err
	}
	return &common.MultipartProgressRes{UploadId: req.UploadId, Progress: progress}, nil
}

func (c *ControllerCommon) MultipartComplete(ctx context.Context, req *common.MultipartCompleteReq) (res *common.MultipartCompleteRes, err error) {
	model, err := service.Nos().CompleteMultipart(ctx, &commondto.NosMultipartCompleteInp{UploadId: req.UploadId})
	if err != nil {
		return nil, err
	}
	return &common.MultipartCompleteRes{NosMultipartCompleteModel: model}, nil
}

func (c *ControllerCommon) MultipartAbort(ctx context.Context, req *common.MultipartAbortReq) (res *common.MultipartAbortRes, err error) {
	if err = service.Nos().AbortMultipart(ctx, req.UploadId); err != nil {
		return nil, err
	}
	return &common.MultipartAbortRes{}, nil
}

func (c *ControllerCommon) ObjectPreview(ctx context.Context, req *common.ObjectPreviewReq) (res *common.ObjectPreviewRes, err error) {
	r := ghttp.RequestFromCtx(ctx)
	content, object, blob, err := service.Nos().GetObjectContent(ctx, req.ObjectId, req.VersionNo)
	if err != nil {
		return nil, err
	}
	filename := object.Name
	if object.Ext != "" {
		filename += "." + object.Ext
	}
	httpx.SetFileHeaders(r, filename, blob.MimeType, false)
	r.Response.Write(content)
	return
}

func (c *ControllerCommon) ObjectDownload(ctx context.Context, req *common.ObjectDownloadReq) (res *common.ObjectDownloadRes, err error) {
	r := ghttp.RequestFromCtx(ctx)
	content, object, blob, err := service.Nos().GetObjectContent(ctx, req.ObjectId, req.VersionNo)
	if err != nil {
		return nil, err
	}
	filename := req.Filename
	if filename == "" {
		filename = object.Name
		if object.Ext != "" {
			filename += "." + object.Ext
		}
	}
	httpx.SetDownloadHeaders(r, filename, blob.MimeType)
	r.Response.Write(content)
	return
}

func (c *ControllerCommon) ObjectThumbnail(ctx context.Context, req *common.ObjectThumbnailReq) (res *common.ObjectThumbnailRes, err error) {
	r := ghttp.RequestFromCtx(ctx)
	thumbnail, mimeType, object, blob, err := service.Nos().GetObjectThumbnail(ctx, req.ObjectId, req.VersionNo, req.Width, req.Height, req.Quality)
	if err != nil {
		return nil, err
	}
	filename := object.Name
	if object.Ext != "" {
		filename += "." + object.Ext
	}
	if mimeType == "" {
		mimeType = blob.MimeType
	}
	httpx.SetImageHeaders(r, filename, mimeType)
	r.Response.Write(thumbnail)
	return
}

func (c *ControllerCommon) ObjectURL(ctx context.Context, req *common.ObjectURLReq) (res *common.ObjectURLRes, err error) {
	model, err := service.Nos().GetObjectURL(ctx, &commondto.NosObjectURLInp{ObjectId: req.ObjectId, VersionNo: req.VersionNo, AccessType: req.AccessType, ExpireSeconds: req.ExpireSeconds})
	if err != nil {
		return nil, err
	}
	return &common.ObjectURLRes{NosObjectURLModel: model}, nil
}

func (c *ControllerCommon) ShareAccess(ctx context.Context, req *common.ShareAccessReq) (res *common.ShareAccessRes, err error) {
	model, err := service.Nos().AccessShare(ctx, req.ShareCode, req.Password)
	if err != nil {
		return nil, err
	}
	return &common.ShareAccessRes{NosShareAccessModel: model}, nil
}
