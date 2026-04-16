package types

import (
	"testing"

	"iTi-FrameGo/internal/consts"
)

func TestConvertJSONArray(t *testing.T) {
	converted := Convert(`[{"key":"github","enabled":true}]`, consts.TypeJSONArray)
	items, ok := converted.([]any)
	if !ok {
		t.Fatalf("expected []any, got %T", converted)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	first, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("expected first item to be map[string]any, got %T", items[0])
	}
	if first["key"] != "github" {
		t.Fatalf("unexpected key: %#v", first["key"])
	}
}
