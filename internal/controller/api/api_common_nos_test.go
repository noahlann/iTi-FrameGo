package api

import (
	"mime/multipart"
	"testing"

	ierrs "iTi-FrameGo/internal/errors"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

func TestCollectUploadedFileHeadersKeepsFileBeforeFiles(t *testing.T) {
	t.Parallel()

	single := &ghttp.UploadFile{
		FileHeader: &multipart.FileHeader{Filename: "single.txt"},
	}
	multiple := ghttp.UploadFiles{
		&ghttp.UploadFile{
			FileHeader: &multipart.FileHeader{Filename: "first.txt"},
		},
		nil,
		&ghttp.UploadFile{
			FileHeader: &multipart.FileHeader{Filename: "second.txt"},
		},
	}

	headers := collectUploadedFileHeaders(single, multiple)
	if len(headers) != 3 {
		t.Fatalf("expected 3 headers, got %d", len(headers))
	}
	if headers[0].Filename != "single.txt" {
		t.Fatalf("expected single file first, got %q", headers[0].Filename)
	}
	if headers[1].Filename != "first.txt" || headers[2].Filename != "second.txt" {
		t.Fatalf("unexpected files order: %+v", []string{headers[1].Filename, headers[2].Filename})
	}
}

func TestCollectUploadedFileHeadersSkipsEmptyItems(t *testing.T) {
	t.Parallel()

	headers := collectUploadedFileHeaders(nil, ghttp.UploadFiles{
		nil,
		&ghttp.UploadFile{},
		&ghttp.UploadFile{
			FileHeader: &multipart.FileHeader{Filename: "valid.txt"},
		},
	})
	if len(headers) != 1 {
		t.Fatalf("expected 1 valid header, got %d", len(headers))
	}
	if headers[0].Filename != "valid.txt" {
		t.Fatalf("expected valid file header, got %q", headers[0].Filename)
	}
}

func TestResolveStreamUploadSize(t *testing.T) {
	t.Parallel()

	if size, err := resolveStreamUploadSize(128, -1); err != nil || size != 128 {
		t.Fatalf("expected explicit size to win, size=%d err=%v", size, err)
	}
	if size, err := resolveStreamUploadSize(0, 256); err != nil || size != 256 {
		t.Fatalf("expected content length to be used, size=%d err=%v", size, err)
	}
	if _, err := resolveStreamUploadSize(0, 0); err == nil {
		t.Fatal("expected missing stream size to fail")
	} else if code := gerror.Code(err); code == nil || code.Code() != ierrs.ErrNosParameterInvalid.Code() {
		t.Fatalf("expected parameter invalid code, got %v", err)
	}
}
