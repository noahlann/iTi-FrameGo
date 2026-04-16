package cfg

import (
	"context"
	"testing"

	"iTi-FrameGo/internal/consts"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/test/gtest"
)

func TestFillStructDefaults(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		type TestStruct struct {
			Name    string   `json:"name" d:"default_name"`
			Age     int      `json:"age" d:"18"`
			Enabled bool     `json:"enabled" d:"true"`
			Tags    []string `json:"tags" d:"tag1,tag2"`
		}

		ctx := context.Background()
		ts := &TestStruct{}

		err := FillStructDefaults(ctx, ts)
		t.AssertNil(err)
		t.Assert(ts.Name, "default_name")
		t.Assert(ts.Age, 18)
		t.Assert(ts.Enabled, true)
		t.Assert(len(ts.Tags), 2)
	})
}

func TestFillStructDefaultsPointerChain(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		type TestStruct struct {
			Name    string `json:"name" d:"default_name"`
			Enabled bool   `json:"enabled" d:"true"`
		}

		ctx := context.Background()
		var ts *TestStruct

		err := FillStructDefaults(ctx, &ts)
		t.AssertNil(err)
		t.AssertNE(ts, nil)
		t.Assert(ts.Name, "default_name")
		t.Assert(ts.Enabled, true)
	})
}

func TestMergeWithDefaults(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		type TestStruct struct {
			Name    string `json:"name" d:"default_name"`
			Age     int    `json:"age" d:"18"`
			Enabled bool   `json:"enabled" d:"true"`
		}

		ctx := context.Background()
		ts := &TestStruct{}

		dbConfig := g.Map{
			"name": "custom_name",
		}

		err := MergeWithDefaults(ctx, dbConfig, ts)
		t.AssertNil(err)
		t.Assert(ts.Name, "custom_name")
		t.Assert(ts.Age, 18)
		t.Assert(ts.Enabled, true)
	})
}

func TestMergeWithDefaultsPointerChain(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		type TestStruct struct {
			Name    string `json:"name" d:"default_name"`
			Age     int    `json:"age" d:"18"`
			Enabled bool   `json:"enabled" d:"true"`
		}

		ctx := context.Background()
		var ts *TestStruct

		dbConfig := g.Map{
			"name": "custom_name",
		}

		err := MergeWithDefaults(ctx, dbConfig, &ts)
		t.AssertNil(err)
		t.AssertNE(ts, nil)
		t.Assert(ts.Name, "custom_name")
		t.Assert(ts.Age, 18)
		t.Assert(ts.Enabled, true)
	})
}

func TestExtractDefaultsFromStruct(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		type TestStruct struct {
			Name    string `json:"name" d:"default_name"`
			Age     int    `json:"age" d:"18"`
			Enabled bool   `json:"enabled" d:"true"`
			NoTag   string `json:"noTag"`
		}

		ctx := context.Background()
		ts := &TestStruct{}

		defaults, err := ExtractDefaultsFromStruct(ctx, ts)
		t.AssertNil(err)
		t.Assert(len(defaults), 4)
		t.Assert(defaults["name"], "default_name")
		t.Assert(defaults["age"], "18")
		t.Assert(defaults["enabled"], "true")
		t.Assert(defaults["noTag"], "")
	})
}

func TestExtractDefaultsFromStructPointerChain(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		type TestStruct struct {
			Name string `json:"name" d:"default_name"`
			Age  int    `json:"age" d:"18"`
		}

		ctx := context.Background()
		var ts *TestStruct

		defaults, err := ExtractDefaultsFromStruct(ctx, &ts)
		t.AssertNil(err)
		t.Assert(len(defaults), 2)
		t.Assert(defaults["name"], "default_name")
		t.Assert(defaults["age"], "18")
	})
}

func TestExtractDefaultsFromStructEmptyDefault(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		type TestStruct struct {
			Ids []string `json:"ids" d:"[]"`
		}

		ctx := context.Background()
		defaults, err := ExtractDefaultsFromStruct(ctx, &TestStruct{})
		t.AssertNil(err)
		t.Assert(len(defaults), 1)
		t.Assert(defaults["ids"], "[]")
	})
}

func TestExtractDefaultConfigItemsFromStruct(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		type Template struct {
			Key string `json:"key"`
		}
		type Nested struct {
			Enabled bool `json:"enabled" legacy:"nestedEnabled" d:"true"`
		}
		type TestStruct struct {
			Age      int         `json:"age" d:"18"`
			Enabled  bool        `json:"enabled" d:"true"`
			Tags     []string    `json:"tags" d:"[\"tag1\",\"tag2\"]"`
			Ids      []string    `json:"ids" d:"[]"`
			Nested   *Nested     `json:"nested" d:""`
			Template []*Template `json:"template" d:"[]"`
			NoTag    string      `json:"noTag"`
		}

		ctx := context.Background()
		items, err := ExtractDefaultConfigItemsFromStruct(ctx, &TestStruct{})
		t.AssertNil(err)
		t.Assert(len(items), 7)

		itemMap := make(map[string]DefaultConfigItem, len(items))
		for _, item := range items {
			itemMap[item.Key] = item
		}

		t.Assert(itemMap["age"].Type, consts.TypeInt)
		t.Assert(itemMap["enabled"].Type, consts.TypeBool)
		t.Assert(itemMap["tags"].Type, consts.TypeSliceString)
		t.Assert(itemMap["ids"].Type, consts.TypeSliceString)
		t.Assert(itemMap["nested.enabled"].Type, consts.TypeBool)
		t.Assert(itemMap["nested.enabled"].LegacyKey, "nestedEnabled")
		t.Assert(itemMap["template"].Type, consts.TypeJSONArray)
		t.Assert(itemMap["ids"].DefaultValue, "[]")
		t.Assert(itemMap["noTag"].DefaultValue, "")
	})
}
