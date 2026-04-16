package storager

import (
	"bytes"
	"context"
	"sync"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
)

func TestUploadManagedPartIsIdempotentForSamePartNumber(t *testing.T) {
	t.Parallel()

	manager := newBootstrapManager(context.Background())
	upload, err := manager.InitiateManagedMultipartUpload(
		context.Background(),
		"nos/blob/test-idempotent.txt",
		2,
		DriverLocal,
		WithObjectKey("nos/blob/test-idempotent.txt"),
	)
	if err != nil {
		t.Fatalf("initiate multipart upload failed: %v", err)
	}
	t.Cleanup(func() {
		_ = manager.AbortManagedMultipartUpload(context.Background(), upload.UploadId)
	})

	content := []byte("hello multipart")
	first, err := manager.UploadManagedPart(
		context.Background(),
		upload.UploadId,
		1,
		bytes.NewReader(content),
		int64(len(content)),
	)
	if err != nil {
		t.Fatalf("first upload failed: %v", err)
	}

	second, err := manager.UploadManagedPart(
		context.Background(),
		upload.UploadId,
		1,
		bytes.NewReader(content),
		int64(len(content)),
	)
	if err != nil {
		t.Fatalf("duplicate upload should be idempotent, got %v", err)
	}

	if second.Part.PartNumber != first.Part.PartNumber {
		t.Fatalf("expected part number %d, got %d", first.Part.PartNumber, second.Part.PartNumber)
	}
	if second.Progress != first.Progress {
		t.Fatalf("expected progress %v, got %v", first.Progress, second.Progress)
	}
	if len(second.WaitParts) != len(first.WaitParts) {
		t.Fatalf("expected wait parts length %d, got %d", len(first.WaitParts), len(second.WaitParts))
	}
}

func TestUploadManagedPartConcurrentOrderAndComplete(t *testing.T) {
	t.Parallel()

	manager := newBootstrapManager(context.Background())
	upload, err := manager.InitiateManagedMultipartUpload(
		context.Background(),
		"nos/blob/test-concurrent.txt",
		3,
		DriverLocal,
		WithObjectKey("nos/blob/test-concurrent.txt"),
	)
	if err != nil {
		t.Fatalf("initiate multipart upload failed: %v", err)
	}
	t.Cleanup(func() {
		_ = manager.AbortManagedMultipartUpload(context.Background(), upload.UploadId)
	})

	parts := []string{"hello ", "multipart ", "world"}
	var wg sync.WaitGroup
	errCh := make(chan error, len(parts))
	for index, content := range parts {
		wg.Add(1)
		go func(partNumber int, value string) {
			defer wg.Done()
			_, uploadErr := manager.UploadManagedPart(
				context.Background(),
				upload.UploadId,
				partNumber,
				bytes.NewReader([]byte(value)),
				int64(len(value)),
			)
			errCh <- uploadErr
		}(index+1, content)
	}
	wg.Wait()
	close(errCh)

	for uploadErr := range errCh {
		if uploadErr != nil {
			t.Fatalf("concurrent upload failed: %v", uploadErr)
		}
	}

	objectKey, err := manager.CompleteManagedMultipartUpload(context.Background(), upload.UploadId)
	if err != nil {
		t.Fatalf("complete multipart upload failed: %v", err)
	}

	reader, err := manager.Get(DriverLocal).GetObject(context.Background(), objectKey)
	if err != nil {
		t.Fatalf("get merged object failed: %v", err)
	}
	defer reader.Close()

	merged := new(bytes.Buffer)
	if _, err = merged.ReadFrom(reader); err != nil {
		t.Fatalf("read merged object failed: %v", err)
	}
	if got, want := merged.String(), "hello multipart world"; got != want {
		t.Fatalf("expected merged content %q, got %q", want, got)
	}
}

func TestCompleteManagedMultipartUploadRejectsMissingParts(t *testing.T) {
	t.Parallel()

	manager := newBootstrapManager(context.Background())
	upload, err := manager.InitiateManagedMultipartUpload(
		context.Background(),
		"nos/blob/test-missing.txt",
		2,
		DriverLocal,
		WithObjectKey("nos/blob/test-missing.txt"),
	)
	if err != nil {
		t.Fatalf("initiate multipart upload failed: %v", err)
	}
	t.Cleanup(func() {
		_ = manager.AbortManagedMultipartUpload(context.Background(), upload.UploadId)
	})

	_, err = manager.UploadManagedPart(
		context.Background(),
		upload.UploadId,
		1,
		bytes.NewReader([]byte("hello")),
		5,
	)
	if err != nil {
		t.Fatalf("upload part failed: %v", err)
	}

	_, err = manager.CompleteManagedMultipartUpload(context.Background(), upload.UploadId)
	if err == nil {
		t.Fatal("expected complete multipart upload to fail when parts are missing")
	}
	if code := gerror.Code(err).Code(); code != CodeMergeFailed {
		t.Fatalf("expected merge failed code %d, got %d (%v)", CodeMergeFailed, code, err)
	}
}
