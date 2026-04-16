package nos

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"iTi-FrameGo/internal/consts"
	"iTi-FrameGo/internal/dao"
	"iTi-FrameGo/internal/library/storager"
	"iTi-FrameGo/internal/model/do"
	"iTi-FrameGo/internal/model/entity"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/util/guid"
)

func TestNormalizeSha256(t *testing.T) {
	t.Parallel()

	value, err := normalizeSha256("  AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA  ")
	if err != nil {
		t.Fatalf("expected valid sha256, got error: %v", err)
	}
	if value != "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Fatalf("unexpected normalized sha256: %s", value)
	}

	empty, err := normalizeSha256("")
	if err != nil {
		t.Fatalf("expected empty sha256 to pass, got error: %v", err)
	}
	if empty != "" {
		t.Fatalf("expected empty sha256, got %q", empty)
	}

	if _, err = normalizeSha256("abc123"); err == nil {
		t.Fatal("expected invalid sha256 length to fail")
	}
}

func TestBuildUploadedChunkIndexes(t *testing.T) {
	t.Parallel()

	progress := &storager.UploadProgress{
		UploadedParts: []storager.UploadPartResult{
			{PartNumber: 3},
			{PartNumber: 1},
			{PartNumber: 1},
			{PartNumber: 2},
		},
	}
	got := buildUploadedChunkIndexes(progress)
	want := []int{0, 1, 2}
	if len(got) != len(want) {
		t.Fatalf("unexpected chunk count: got=%v want=%v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("unexpected chunk indexes: got=%v want=%v", got, want)
		}
	}
}

func TestResolveMultipartChunkSize(t *testing.T) {
	t.Parallel()

	if got := resolveMultipartChunkSize(8, 1024, 4); got != 8 {
		t.Fatalf("expected explicit chunk size to win, got %d", got)
	}
	if got := resolveMultipartChunkSize(0, 1024, 1); got != 1024 {
		t.Fatalf("expected single-part chunk size to equal file size, got %d", got)
	}
	if got := resolveMultipartChunkSize(0, 1025, 4); got != 257 {
		t.Fatalf("expected computed chunk size 257, got %d", got)
	}
}

func TestNormalizeObjectURLAccessType(t *testing.T) {
	t.Parallel()

	if got := normalizeObjectURLAccessType("public", "public"); got != "public" {
		t.Fatalf("expected public visibility to keep public access, got %q", got)
	}
	if got := normalizeObjectURLAccessType("public", "private"); got != "private" {
		t.Fatalf("expected private visibility to force private access, got %q", got)
	}
	if got := normalizeObjectURLAccessType("private", "public"); got != "private" {
		t.Fatalf("expected explicit private access to be preserved, got %q", got)
	}
}

func TestDuplicatedBlobRequiresObject(t *testing.T) {
	t.Parallel()

	blob := &entity.NosBlob{Id: "blob-1"}
	if duplicatedBlob(blob, nil) {
		t.Fatal("expected blob without object context not to be treated as duplicated")
	}
	if !duplicatedBlob(blob, &entity.NosObject{CurrentBlobId: "blob-1"}) {
		t.Fatal("expected matching object blob to be treated as duplicated")
	}
	if duplicatedBlob(blob, &entity.NosObject{CurrentBlobId: "blob-2"}) {
		t.Fatal("expected different object blob not to be treated as duplicated")
	}
}

func TestIsReusableUploadSessionMode(t *testing.T) {
	t.Parallel()

	directSession := &nosUploadSession{UploadMode: storager.UploadModeDirectMultipart}
	relayStreamSession := &nosUploadSession{
		UploadMode:     storager.UploadModeRelayChunked,
		RelayTransport: storager.RelayTransportStream,
	}
	relayFormSession := &nosUploadSession{
		UploadMode:     storager.UploadModeRelayChunked,
		RelayTransport: storager.RelayTransportFormData,
	}

	if !isReusableUploadSessionMode(directSession, storager.UploadTransportDirect, nil) {
		t.Fatal("expected explicit direct mode to reuse direct session")
	}
	if isReusableUploadSessionMode(relayStreamSession, storager.UploadTransportDirect, nil) {
		t.Fatal("expected explicit direct mode not to reuse relay session")
	}
	if !isReusableUploadSessionMode(relayStreamSession, storager.UploadTransportRelayStream, nil) {
		t.Fatal("expected relay-stream mode to reuse relay stream session")
	}
	if isReusableUploadSessionMode(relayFormSession, storager.UploadTransportRelayStream, nil) {
		t.Fatal("expected relay-stream mode not to reuse relay form session")
	}
	if !isReusableUploadSessionMode(relayFormSession, storager.UploadTransportAuto, nil) {
		t.Fatal("expected auto mode to reuse compatible relay session")
	}
}

func TestFindBlobBySha256IgnoresUnverifiedBlob(t *testing.T) {
	ctx := context.Background()
	service := New()
	sum := sha256.Sum256([]byte(guid.S()))
	shaValue := hex.EncodeToString(sum[:])
	unverifiedBlobID := guid.S()
	verifiedBlobID := guid.S()
	unverifiedStorageID := guid.S()
	verifiedStorageID := guid.S()

	t.Cleanup(func() {
		_, _ = dao.NosBlobStorage.Ctx(ctx).WhereIn(dao.NosBlobStorage.Columns().Id, []string{unverifiedStorageID, verifiedStorageID}).Delete()
		_, _ = dao.NosBlob.Ctx(ctx).WhereIn(dao.NosBlob.Columns().Id, []string{unverifiedBlobID, verifiedBlobID}).Delete()
	})

	if _, err := dao.NosBlob.Ctx(ctx).Data(do.NosBlob{
		Id:           unverifiedBlobID,
		Sha256:       shaValue,
		HashVerified: 0,
		Size:         1,
		Ext:          "txt",
		Kind:         "other",
		MimeType:     "text/plain",
		Status:       consts.StatusEnabled,
		CreatedBy:    "test",
	}).Insert(); err != nil {
		t.Fatalf("insert unverified blob failed: %v", err)
	}
	if _, err := dao.NosBlobStorage.Ctx(ctx).Data(do.NosBlobStorage{
		Id:          unverifiedStorageID,
		BlobId:      unverifiedBlobID,
		Driver:      storager.DriverLocal,
		Bucket:      "test",
		StorageKey:  "nos/test/" + strings.Repeat("u", 8),
		RealPath:    "",
		StorageMeta: gjson.New("{}"),
		IsPrimary:   1,
		Status:      consts.StatusEnabled,
	}).Insert(); err != nil {
		t.Fatalf("insert unverified storage failed: %v", err)
	}

	blob, storage, err := service.findBlobBySha256(ctx, shaValue)
	if err != nil {
		t.Fatalf("findBlobBySha256 failed: %v", err)
	}
	if blob != nil || storage != nil {
		t.Fatal("expected unverified blob to be ignored")
	}

	if _, err = dao.NosBlob.Ctx(ctx).Data(do.NosBlob{
		Id:           verifiedBlobID,
		Sha256:       shaValue,
		HashVerified: 1,
		Size:         1,
		Ext:          "txt",
		Kind:         "other",
		MimeType:     "text/plain",
		Status:       consts.StatusEnabled,
		CreatedBy:    "test",
	}).Insert(); err != nil {
		t.Fatalf("insert verified blob failed: %v", err)
	}
	if _, err = dao.NosBlobStorage.Ctx(ctx).Data(do.NosBlobStorage{
		Id:          verifiedStorageID,
		BlobId:      verifiedBlobID,
		Driver:      storager.DriverLocal,
		Bucket:      "test",
		StorageKey:  "nos/test/" + strings.Repeat("v", 8),
		RealPath:    "",
		StorageMeta: gjson.New("{}"),
		IsPrimary:   1,
		Status:      consts.StatusEnabled,
	}).Insert(); err != nil {
		t.Fatalf("insert verified storage failed: %v", err)
	}

	blob, storage, err = service.findBlobBySha256(ctx, shaValue)
	if err != nil {
		t.Fatalf("findBlobBySha256 after verified insert failed: %v", err)
	}
	if blob == nil || storage == nil {
		t.Fatal("expected verified blob to be returned")
	}
	if blob.Id != verifiedBlobID {
		t.Fatalf("expected verified blob id %s, got %s", verifiedBlobID, blob.Id)
	}
}
