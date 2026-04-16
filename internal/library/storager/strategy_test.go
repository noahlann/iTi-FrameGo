package storager

import (
	"bytes"
	"context"
	"testing"
)

func TestUploadManagedPartRejectsConflictingFingerprint(t *testing.T) {
	t.Parallel()

	manager := newBootstrapManager(context.Background())
	upload, err := manager.InitiateManagedMultipartUpload(
		context.Background(),
		"nos/blob/test-fingerprint.txt",
		2,
		DriverLocal,
		WithObjectKey("nos/blob/test-fingerprint.txt"),
	)
	if err != nil {
		t.Fatalf("initiate multipart upload failed: %v", err)
	}
	t.Cleanup(func() {
		_ = manager.AbortManagedMultipartUpload(context.Background(), upload.UploadId)
	})

	content := []byte("same part")
	if _, err = manager.UploadManagedPart(
		context.Background(),
		upload.UploadId,
		1,
		bytes.NewReader(content),
		int64(len(content)),
		"fingerprint-a",
	); err != nil {
		t.Fatalf("first upload failed: %v", err)
	}

	if _, err = manager.UploadManagedPart(
		context.Background(),
		upload.UploadId,
		1,
		bytes.NewReader(content),
		int64(len(content)),
		"fingerprint-b",
	); err == nil {
		t.Fatal("expected conflicting fingerprint upload to fail")
	}
}

func TestResolveUploadExecutionPlanAutoStrategyByDriver(t *testing.T) {
	t.Parallel()

	manager := newBootstrapManager(context.Background())
	cases := map[string]string{
		DriverOss:    MultipartStrategyNative,
		DriverCos:    MultipartStrategyNative,
		DriverMinio:  MultipartStrategyNative,
		DriverQiNiu:  MultipartStrategyNative,
		DriverUCloud: MultipartStrategyLocalSpool,
	}

	for driverName, wantStrategy := range cases {
		plan, err := manager.ResolveUploadExecutionPlan(driverName, 200*MiB, UploadModeMultipart)
		if err != nil {
			t.Fatalf("resolve upload execution plan failed for %s: %v", driverName, err)
		}
		if plan.MultipartStrategy != wantStrategy {
			t.Fatalf("unexpected strategy for %s: got=%s want=%s", driverName, plan.MultipartStrategy, wantStrategy)
		}
	}
}

func TestShouldUseMultipartUsesStrictGreaterThanThreshold(t *testing.T) {
	t.Parallel()

	manager := newBootstrapManager(context.Background())
	manager.config.MultipartThreshold = 100 * MiB
	manager.config.CosThreshold = 50 * MiB

	if manager.ShouldUseMultipart(DriverOss, 100*MiB) {
		t.Fatal("expected size == threshold not to use multipart")
	}
	if !manager.ShouldUseMultipart(DriverOss, 100*MiB+1) {
		t.Fatal("expected size > threshold to use multipart")
	}
	if manager.EffectiveMultipartThreshold(DriverCos) != 50*MiB {
		t.Fatalf("expected driver override threshold, got %d", manager.EffectiveMultipartThreshold(DriverCos))
	}
	if !manager.ShouldUseMultipart(DriverCos, 100*MiB) {
		t.Fatal("expected driver override threshold to trigger multipart")
	}
}
