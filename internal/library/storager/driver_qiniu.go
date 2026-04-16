package storager

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"iTi-FrameGo/internal/model"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/qiniu/go-sdk/v7/auth"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"iTi-FrameGo/utility/errs"
)

// QiNiuDriver 七牛云对象存储驱动
type QiNiuDriver struct {
	config *model.StorageConfig
	mac    *qbox.Mac
}

type qiniuMultipartUploadState struct {
	UpToken   string `json:"upToken"`
	UpHost    string `json:"upHost"`
	ObjectKey string `json:"objectKey"`
	UploadID  string `json:"uploadId"`
}

// NewQiNiuDriver 创建七牛云驱动
func NewQiNiuDriver(config *model.StorageConfig) (*QiNiuDriver, error) {
	mac := qbox.NewMac(config.QiNiuAccessKey, config.QiNiuSecretKey)
	return &QiNiuDriver{
		config: config,
		mac:    mac,
	}, nil
}

// getStorageRegionConfig 获取存储区域配置
func (d *QiNiuDriver) getStorageRegionConfig() (*storage.Config, error) {
	storageConfig := &storage.Config{
		UseHTTPS:      true,
		UseCdnDomains: false,
	}

	region, err := storage.GetRegion(d.config.QiNiuAccessKey, d.config.QiNiuBucket)
	if err != nil {
		return nil, err
	}
	storageConfig.Region = region

	return storageConfig, nil
}

// PutObject 上传到七牛云
func (d *QiNiuDriver) PutObject(ctx context.Context, reader io.Reader, opts ...PutOption) (objectKey string, err error) {
	options := ApplyPutOptions(opts...)
	objectKey = options.ObjectKey

	putPolicy := storage.PutPolicy{
		Scope: d.config.QiNiuBucket,
	}
	upToken := putPolicy.UploadToken(d.mac)

	storageConfig, err := d.getStorageRegionConfig()
	if err != nil {
		return "", err
	}

	err = storage.NewFormUploader(storageConfig).Put(ctx, &storage.PutRet{}, upToken, objectKey, reader, options.Size, &storage.PutExtra{})
	return
}

// GetObject 获取文件内容（流式）
func (d *QiNiuDriver) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	deadline := time.Now().Add(time.Hour).Unix()
	credentials := auth.New(d.mac.AccessKey, string(d.mac.SecretKey))
	privateURL := storage.MakePrivateURL(credentials, d.config.QiNiuDomain, objectKey, deadline)

	resp, err := g.Client().Get(ctx, privateURL)
	if err != nil {
		return nil, errs.Wrap(ErrDownloadFailed, err)
	}

	return resp.Body, nil
}

// GetObjectURL 获取文件访问URL
func (d *QiNiuDriver) GetObjectURL(ctx context.Context, objectKey string, opts ...GetURLOption) (url string, err error) {
	options := ApplyGetURLOptions(opts...)

	baseURL := d.config.QiNiuDomain + "/" + objectKey

	if options.AccessType == "private" {
		expireSeconds := options.ExpireSeconds
		if expireSeconds <= 0 {
			expireSeconds = 3600
		}
		deadline := time.Now().Add(time.Duration(expireSeconds) * time.Second).Unix()
		credentials := auth.New(d.mac.AccessKey, string(d.mac.SecretKey))
		return storage.MakePrivateURL(credentials, d.config.QiNiuDomain, objectKey, deadline), nil
	}

	return baseURL, nil
}

// DeleteObject 删除文件
func (d *QiNiuDriver) DeleteObject(ctx context.Context, objectKey string) (err error) {
	bucketManager := storage.NewBucketManager(d.mac, nil)
	return bucketManager.Delete(d.config.QiNiuBucket, objectKey)
}

// ObjectExists 检查文件是否存在
func (d *QiNiuDriver) ObjectExists(ctx context.Context, objectKey string) (exists bool, err error) {
	bucketManager := storage.NewBucketManager(d.mac, nil)
	_, err = bucketManager.Stat(d.config.QiNiuBucket, objectKey)
	if err != nil {
		if err.Error() == "no such file or directory" {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetThumbnailURL 获取缩略图URL
func (d *QiNiuDriver) GetThumbnailURL(ctx context.Context, objectKey string, width, height int, opts ...GetURLOption) (url string, err error) {
	baseURL := d.config.QiNiuDomain + "/" + objectKey

	if width > 0 && height > 0 {
		return fmt.Sprintf("%s?imageView2/1/w/%d/h/%d", baseURL, width, height), nil
	} else if width > 0 {
		return fmt.Sprintf("%s?imageView2/1/w/%d", baseURL, width), nil
	} else if height > 0 {
		return fmt.Sprintf("%s?imageView2/1/h/%d", baseURL, height), nil
	}

	return baseURL, nil
}

// InitiateMultipartUpload 初始化分片上传
func (d *QiNiuDriver) InitiateMultipartUpload(ctx context.Context, objectKey string, opts ...PutOption) (*MultipartUpload, error) {
	putPolicy := storage.PutPolicy{
		Scope: d.config.QiNiuBucket + ":" + objectKey,
	}
	upToken := putPolicy.UploadToken(d.mac)
	storageConfig, err := d.getStorageRegionConfig()
	if err != nil {
		return nil, err
	}
	resumeUploader := storage.NewResumeUploaderV2(storageConfig)
	upHost, err := resumeUploader.UpHost(d.config.QiNiuAccessKey, d.config.QiNiuBucket)
	if err != nil {
		return nil, err
	}
	initRet := storage.InitPartsRet{}
	if err = resumeUploader.InitParts(ctx, upToken, upHost, d.config.QiNiuBucket, objectKey, true, &initRet); err != nil {
		return nil, err
	}
	state := qiniuMultipartUploadState{
		UpToken:   upToken,
		UpHost:    upHost,
		ObjectKey: objectKey,
		UploadID:  initRet.UploadID,
	}
	return &MultipartUpload{
		UploadId:       d.encodeUploadId(state),
		ObjectKey:      objectKey,
		ProviderUpload: initRet.UploadID,
	}, nil
}

func (d *QiNiuDriver) CreateDirectMultipartUpload(
	ctx context.Context,
	objectKey string,
	partSize int64,
	totalParts int,
	opts ...PutOption,
) (*DirectMultipartUpload, error) {
	managed, err := d.InitiateMultipartUpload(ctx, objectKey, opts...)
	if err != nil {
		return nil, err
	}
	directUpload, buildErr := d.buildDirectMultipartUpload(ctx, managed.UploadId, partSize, totalParts)
	if buildErr != nil {
		return nil, buildErr
	}
	return directUpload, nil
}

func (d *QiNiuDriver) ResumeDirectMultipartUpload(
	ctx context.Context,
	uploadId string,
	partSize int64,
	totalParts int,
	opts ...PutOption,
) (*DirectMultipartUpload, error) {
	return d.buildDirectMultipartUpload(ctx, uploadId, partSize, totalParts)
}

// UploadPart 上传分片
func (d *QiNiuDriver) UploadPart(ctx context.Context, uploadId string, partNumber int, reader io.Reader, size int64) (*UploadPartResult, error) {
	state, err := d.decodeUploadId(uploadId)
	if err != nil {
		return nil, err
	}
	storageConfig, err := d.getStorageRegionConfig()
	if err != nil {
		return nil, err
	}
	resumeUploader := storage.NewResumeUploaderV2(storageConfig)
	partRet := storage.UploadPartsRet{}
	if err = resumeUploader.UploadParts(
		ctx,
		state.UpToken,
		state.UpHost,
		d.config.QiNiuBucket,
		state.ObjectKey,
		true,
		state.UploadID,
		int64(partNumber),
		"",
		&partRet,
		reader,
		int(size),
	); err != nil {
		return nil, err
	}

	return &UploadPartResult{
		PartNumber: partNumber,
		ETag:       partRet.Etag,
		Size:       size,
	}, nil
}

func (d *QiNiuDriver) ListParts(ctx context.Context, uploadId string) ([]UploadPartResult, error) {
	state, err := d.decodeUploadId(uploadId)
	if err != nil {
		return nil, err
	}
	parts := make([]UploadPartResult, 0)
	partNumberMarker := int64(0)
	for {
		endpoint, endpointErr := d.buildListPartsEndpoint(state, partNumberMarker)
		if endpointErr != nil {
			return nil, endpointErr
		}
		request, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if reqErr != nil {
			return nil, reqErr
		}
		request.Header.Set("Authorization", "UpToken "+state.UpToken)
		response, doErr := http.DefaultClient.Do(request)
		if doErr != nil {
			return nil, doErr
		}
		var listed struct {
			PartNumberMarker int64 `json:"partNumberMarker"`
			Parts            []struct {
				PartNumber int64  `json:"partNumber"`
				Etag       string `json:"etag"`
				Size       int64  `json:"size"`
			} `json:"parts"`
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			response.Body.Close()
			return nil, fmt.Errorf("qiniu list parts failed with status %d", response.StatusCode)
		}
		if err = json.NewDecoder(response.Body).Decode(&listed); err != nil {
			response.Body.Close()
			return nil, err
		}
		response.Body.Close()
		for _, part := range listed.Parts {
			parts = append(parts, UploadPartResult{
				PartNumber: int(part.PartNumber),
				ETag:       part.Etag,
				Size:       part.Size,
			})
		}
		if listed.PartNumberMarker == 0 || listed.PartNumberMarker == partNumberMarker {
			break
		}
		partNumberMarker = listed.PartNumberMarker
	}
	return sortPartsByNumber(parts), nil
}

// CompleteMultipartUpload 完成分片上传
func (d *QiNiuDriver) CompleteMultipartUpload(ctx context.Context, uploadId string, parts []CompletePart) (string, error) {
	state, err := d.decodeUploadId(uploadId)
	if err != nil {
		return "", err
	}
	storageConfig, err := d.getStorageRegionConfig()
	if err != nil {
		return "", err
	}
	resumeUploader := storage.NewResumeUploaderV2(storageConfig)
	progresses := make([]storage.UploadPartInfo, 0, len(parts))
	for _, part := range parts {
		progresses = append(progresses, storage.UploadPartInfo{
			Etag:       part.ETag,
			PartNumber: int64(part.PartNumber),
		})
	}
	ret := storage.PutRet{}
	err = resumeUploader.CompleteParts(ctx, state.UpToken, state.UpHost, &ret, d.config.QiNiuBucket, state.ObjectKey, true, state.UploadID, &storage.RputV2Extra{
		Progresses: progresses,
	})
	if err != nil {
		return "", errs.Wrap(ErrMergeFailed, err)
	}
	return state.ObjectKey, nil
}

// AbortMultipartUpload 取消分片上传
func (d *QiNiuDriver) AbortMultipartUpload(ctx context.Context, uploadId string) error {
	// 七牛云分片上传取消只需让 token 过期，不需要主动操作
	return nil
}

func (d *QiNiuDriver) encodeUploadId(state qiniuMultipartUploadState) string {
	payload, _ := json.Marshal(state)
	return base64.RawURLEncoding.EncodeToString(payload)
}

func (d *QiNiuDriver) decodeUploadId(uploadId string) (qiniuMultipartUploadState, error) {
	var state qiniuMultipartUploadState
	payload, err := base64.RawURLEncoding.DecodeString(uploadId)
	if err != nil {
		return state, err
	}
	if err = json.Unmarshal(payload, &state); err != nil {
		return state, err
	}
	return state, nil
}

func (d *QiNiuDriver) buildDirectMultipartUpload(
	ctx context.Context,
	uploadId string,
	partSize int64,
	totalParts int,
) (*DirectMultipartUpload, error) {
	state, err := d.decodeUploadId(uploadId)
	if err != nil {
		return nil, err
	}
	if totalParts <= 0 {
		totalParts = 1
	}
	encodedObjectKey := base64.URLEncoding.EncodeToString([]byte(state.ObjectKey))
	baseURL := strings.TrimRight(state.UpHost, "/")
	uploadURLs := make([]string, 0, totalParts)
	for partNumber := 1; partNumber <= totalParts; partNumber++ {
		uploadURLs = append(
			uploadURLs,
			fmt.Sprintf(
				"%s/buckets/%s/objects/%s/uploads/%s/%d",
				baseURL,
				d.config.QiNiuBucket,
				encodedObjectKey,
				state.UploadID,
				partNumber,
			),
		)
	}
	uploadedParts, err := d.ListParts(ctx, uploadId)
	if err != nil {
		return nil, err
	}
	return &DirectMultipartUpload{
		UploadId:       uploadId,
		ObjectKey:      state.ObjectKey,
		Provider:       DriverQiNiu,
		ProviderUpload: state.UploadID,
		ChunkSize:      partSize,
		TotalParts:     totalParts,
		UploadURLs:     uploadURLs,
		Headers: map[string]string{
			"Authorization": "UpToken " + state.UpToken,
		},
		Credential: map[string]any{
			"upHost":   state.UpHost,
			"upToken":  state.UpToken,
			"uploadId": state.UploadID,
		},
		UploadedParts: uploadedParts,
	}, nil
}

func (d *QiNiuDriver) buildListPartsEndpoint(state qiniuMultipartUploadState, partNumberMarker int64) (string, error) {
	query := "max-parts=1000"
	if partNumberMarker > 0 {
		query += fmt.Sprintf("&part-number_marker=%d", partNumberMarker)
	}
	return fmt.Sprintf(
		"%s/buckets/%s/objects/%s/uploads/%s?%s",
		strings.TrimRight(state.UpHost, "/"),
		d.config.QiNiuBucket,
		base64.URLEncoding.EncodeToString([]byte(state.ObjectKey)),
		state.UploadID,
		query,
	), nil
}
