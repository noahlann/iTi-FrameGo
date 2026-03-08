package cfg

import (
	"context"
	"testing"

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

func TestMergeWithDefaults(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		type TestStruct struct {
			Name    string `json:"name" d:"default_name"`
			Age     int    `json:"age" d:"18"`
			Enabled bool   `json:"enabled" d:"true"`
		}

		ctx := context.Background()
		ts := &TestStruct{}

		// 部分字段有值
		dbConfig := g.Map{
			"name": "custom_name",
		}

		err := MergeWithDefaults(ctx, dbConfig, ts)
		t.AssertNil(err)
		t.Assert(ts.Name, "custom_name")
		t.Assert(ts.Age, 18)       // 使用默认值
		t.Assert(ts.Enabled, true) // 使用默认值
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
		t.Assert(len(defaults), 3)
		t.Assert(defaults["name"], "default_name")
		t.Assert(defaults["age"], "18")
		t.Assert(defaults["enabled"], "true")
		_, ok := defaults["noTag"]
		t.Assert(ok, false)
	})
}
