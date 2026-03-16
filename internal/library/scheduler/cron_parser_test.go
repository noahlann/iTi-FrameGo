package scheduler

import (
	"testing"
	"time"
)

func TestNextFireTime(t *testing.T) {
	after := time.Date(2026, 3, 12, 10, 5, 0, 0, time.UTC)
	next, err := NextFireTime("*/15 * * * *", after)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := time.Date(2026, 3, 12, 10, 15, 0, 0, time.UTC)
	if !next.Equal(expected) {
		t.Fatalf("unexpected next time: got %v want %v", next, expected)
	}
}

func TestNextFireTimeInTZ(t *testing.T) {
	after := time.Date(2026, 3, 11, 23, 30, 0, 0, time.UTC)
	next, err := NextFireTimeInTZ("0 9 * * *", after, "Asia/Shanghai")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedUTC := time.Date(2026, 3, 12, 1, 0, 0, 0, time.UTC)
	if !next.In(time.UTC).Equal(expectedUTC) {
		t.Fatalf("unexpected next time in UTC: got %v want %v", next.In(time.UTC), expectedUTC)
	}
}

func TestParseCronInvalid(t *testing.T) {
	if _, err := ParseCron("invalid"); err == nil {
		t.Fatal("expected parse error")
	}
}
