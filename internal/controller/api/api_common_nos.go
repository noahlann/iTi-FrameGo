package api

import (
	"context"
	"mime/multipart"

	"iTi-FrameGo/api/api/common"
	ierrs "iTi-FrameGo/internal/errors"
	"iTi-FrameGo/internal/model/model/commondto"
	"iTi-FrameGo/internal/service"
	"iTi-FrameGo/utility/errs"
	httpx "iTi-FrameGo/utility/http"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerCommon) ObjectUpload(ctx context.Context, req *common.ObjectUploadReq) (res *common.ObjectUploadRes, err error) {
	files := collectUploadedFileHeaders(req.File, req.Files)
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

func (c *ControllerCommon) ObjectUploadPreflight(ctx context.Context, req *common.ObjectUploadPreflightReq) (res *common.ObjectUploadPreflightRes, err error) {
	model, err := service.Nos().PreflightObjectUpload(ctx, &req.NosObjectPreflightInp)
	if err != nil {
		return nil, err
	}
	return &common.ObjectUploadPreflightRes{NosObjectPreflightModel: model}, nil
}

func (c *ControllerCommon) ObjectOverwrite(ctx context.Context, req *common.ObjectOverwriteReq) (res *common.ObjectOverwriteRes, err error) {
	if req.File == nil || req.File.FileHeader == nil {
		return nil, gerror.NewCode(ierrs.ErrNosFileRequired)
	}
	item, err := service.Nos().OverwriteObject(ctx, req.ObjectId, req.File.FileHeader)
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

func (c *ControllerCommon) UploadContent(ctx context.Context, req *common.UploadContentReq) (res *common.UploadContentRes, err error) {
	if req == nil || req.File == nil || req.File.FileHeader == nil {
		return nil, gerror.NewCode(ierrs.ErrNosFileRequired)
	}
	model, err := service.Nos().UploadSessionContent(ctx, req.UploadId, req.File.FileHeader)
	if err != nil {
		return nil, err
	}
	return &common.UploadContentRes{NosMultipartCompleteModel: model}, nil
}

func (c *ControllerCommon) StreamUploadContent(ctx context.Context, req *common.StreamUploadContentReq) (res *common.StreamUploadContentRes, err error) {
	r := ghttp.RequestFromCtx(ctx)
	if r == nil || r.Request == nil || r.Request.Body == nil {
		return nil, gerror.NewCode(ierrs.ErrNosFileRequired)
	}
	size, err := resolveStreamUploadSize(0, r.Request.ContentLength)
	if err != nil {
		return nil, err
	}
	model, err := service.Nos().UploadSessionContentStream(
		ctx,
		req.UploadId,
		r.Request.Body,
		size,
		r.GetHeader("Content-Type"),
	)
	if err != nil {
		return nil, err
	}
	return &common.StreamUploadContentRes{NosMultipartCompleteModel: model}, nil
}

func (c *ControllerCommon) MultipartUploadPart(ctx context.Context, req *common.MultipartUploadPartReq) (res *common.MultipartUploadPartRes, err error) {
	if req == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	if req.File == nil || req.File.FileHeader == nil {
		return nil, gerror.NewCode(ierrs.ErrNosFileRequired)
	}
	model, err := service.Nos().UploadMultipartPart(ctx, &commondto.NosMultipartUploadPartInp{
		UploadId:   req.UploadId,
		PartNumber: req.PartNumber,
		Size:       req.Size,
		Sha256:     req.Sha256,
	}, req.File.FileHeader)
	if err != nil {
		return nil, err
	}
	return &common.MultipartUploadPartRes{NosMultipartUploadPartModel: model}, nil
}

func (c *ControllerCommon) StreamMultipartUploadPart(ctx context.Context, req *common.StreamMultipartUploadPartReq) (res *common.StreamMultipartUploadPartRes, err error) {
	if req == nil {
		return nil, gerror.NewCode(ierrs.ErrNosParameterInvalid)
	}
	r := ghttp.RequestFromCtx(ctx)
	if r == nil || r.Request == nil || r.Request.Body == nil {
		return nil, gerror.NewCode(ierrs.ErrNosFileRequired)
	}
	size := req.Size
	size, err = resolveStreamUploadSize(size, r.Request.ContentLength)
	if err != nil {
		return nil, err
	}
	model, err := service.Nos().UploadMultipartPartStream(
		ctx,
		&commondto.NosMultipartUploadPartInp{
			UploadId:   req.UploadId,
			PartNumber: req.PartNumber,
			Size:       size,
			Sha256:     req.Sha256,
		},
		r.Request.Body,
		size,
	)
	if err != nil {
		return nil, err
	}
	return &common.StreamMultipartUploadPartRes{NosMultipartUploadPartModel: model}, nil
}

func (c *ControllerCommon) MultipartProgress(ctx context.Context, req *common.MultipartProgressReq) (res *common.MultipartProgressRes, err error) {
	progress, err := service.Nos().GetMultipartProgress(ctx, req.UploadId)
	if err != nil {
		return nil, err
	}
	return &common.MultipartProgressRes{UploadId: req.UploadId, Progress: progress}, nil
}

func (c *ControllerCommon) MultipartComplete(ctx context.Context, req *common.MultipartCompleteReq) (res *common.MultipartCompleteRes, err error) {
	model, err := service.Nos().CompleteMultipart(ctx, &commondto.NosMultipartCompleteInp{UploadId: req.UploadId, Parts: req.Parts})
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

func collectUploadedFileHeaders(file *ghttp.UploadFile, files ghttp.UploadFiles) []*multipart.FileHeader {
	headers := make([]*multipart.FileHeader, 0, len(files)+1)
	if file != nil && file.FileHeader != nil {
		headers = append(headers, file.FileHeader)
	}
	for _, item := range files {
		if item == nil || item.FileHeader == nil {
			continue
		}
		headers = append(headers, item.FileHeader)
	}
	return headers
}

func resolveStreamUploadSize(explicitSize, contentLength int64) (int64, error) {
	if explicitSize > 0 {
		return explicitSize, nil
	}
	if contentLength > 0 {
		return contentLength, nil
	}
	return 0, errs.New(ierrs.ErrNosParameterInvalid, "stream upload requires a positive size or Content-Length")
}
