package systemdto

import (
	"context"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
)

func TestNosRevisionRestoreInpValidationRules(t *testing.T) {
	t.Parallel()

	validReq := NosRevisionRestoreInp{
		ObjectId:  "object-1",
		VersionNo: 1,
	}
	if err := g.Validator().Data(validReq).Run(context.Background()); err != nil {
		t.Fatalf("expected restore request to validate, got %v", err)
	}

	invalidReq := NosRevisionRestoreInp{
		ObjectId:  "object-1",
		VersionNo: 0,
	}
	err := g.Validator().Data(invalidReq).Run(context.Background())
	if err == nil {
		t.Fatal("expected validation error for invalid version number")
	}
	if strings.Contains(err.Error(), "InvalidRules") {
		t.Fatalf("expected business validation error, got parser error: %v", err)
	}
}
