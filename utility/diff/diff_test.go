package diff

import (
	"testing"

	"github.com/gogf/gf/v2/test/gtest"
)

func TestCompare(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		oldValue := map[string]any{
			"name": "张三",
			"age":  20,
			"city": "北京",
		}

		newValue := map[string]any{
			"name":  "李四",
			"age":   20,
			"email": "test@example.com",
		}

		diffJson, err := Compare(oldValue, newValue)
		t.AssertNil(err)
		t.AssertNE(diffJson, nil)

		formatted := Format(diffJson)
		t.AssertNE(formatted, "")
		t.Log("差异内容：\n", formatted)
	})
}

func TestCompareAndFormat(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		oldValue := []string{"admin", "user"}
		newValue := []string{"admin", "editor", "viewer"}

		diffJson, formatted, err := CompareAndFormat(oldValue, newValue)
		t.AssertNil(err)
		t.AssertNE(diffJson, nil)
		t.AssertNE(formatted, "")
		t.Log("差异内容：\n", formatted)
	})
}

func TestCompareNil(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		diffJson, err := Compare(nil, nil)
		t.AssertNil(err)
		t.AssertNE(diffJson, nil)

		formatted := Format(diffJson)
		t.AssertEQ(formatted, "")
	})
}

func TestCompareStruct(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		type User struct {
			Name  string
			Age   int
			Email string
		}

		oldValue := User{
			Name:  "张三",
			Age:   20,
			Email: "old@example.com",
		}

		newValue := User{
			Name:  "张三",
			Age:   21,
			Email: "new@example.com",
		}

		diffJson, formatted, err := CompareAndFormat(oldValue, newValue)
		t.AssertNil(err)
		t.AssertNE(diffJson, nil)
		t.AssertNE(formatted, "")
		t.Log("差异内容：\n", formatted)
	})
}

