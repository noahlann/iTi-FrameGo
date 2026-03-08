package sensitive

import (
	"testing"

	"github.com/gogf/gf/v2/test/gtest"
)

func TestMaskPhone(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		phone := "13812345678"
		masked := MaskPhone(phone)
		t.AssertEQ(masked, "138****5678")
	})
}

func TestMaskEmail(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		email := "test@example.com"
		masked := MaskEmail(email)
		t.AssertEQ(masked, "te****@example.com")
	})
}

func TestMaskIDCard(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		idCard := "110101199001011234"
		masked := MaskIDCard(idCard)
		t.AssertEQ(masked, "110101********1234")
	})
}

func TestMaskPassword(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		password := "mypassword123"
		masked := MaskPassword(password)
		t.AssertEQ(masked, "****")
	})
}

func TestMaskBankCard(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		bankCard := "6222021234567890123"
		masked := MaskBankCard(bankCard)
		t.AssertEQ(masked, "***************0123")
	})
}

func TestMaskData(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		data := map[string]any{
			"username": "张三",
			"password": "mypassword",
			"phone":    "13812345678",
			"email":    "test@example.com",
			"id_card":  "110101199001011234",
			"age":      20,
		}

		masked := MaskData(data)
		t.AssertEQ(masked["username"], "张三")
		t.AssertEQ(masked["password"], "****")
		t.AssertEQ(masked["phone"], "138****5678")
		t.AssertEQ(masked["email"], "te****@example.com")
		t.AssertEQ(masked["id_card"], "110101********1234")
		t.AssertEQ(masked["age"], 20)
	})
}

func TestMaskDataWithFields(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		data := map[string]any{
			"username": "张三",
			"password": "mypassword",
			"phone":    "13812345678",
			"email":    "test@example.com",
			"age":      20,
		}

		fields := []string{"password", "phone", "email"}
		masked := MaskDataWithFields(data, fields)

		t.AssertEQ(masked["username"], "张三")
		t.AssertEQ(masked["password"], "****")
		t.AssertEQ(masked["phone"], "138****5678")
		t.AssertEQ(masked["email"], "te****@example.com")
		t.AssertEQ(masked["age"], 20)
	})
}

func TestMaskDataNil(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		masked := MaskData(nil)
		t.AssertNil(masked)
	})
}

