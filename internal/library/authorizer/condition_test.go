package authorizer

import (
	"context"
	"testing"

	"iTi-FrameGo/internal/model"
)

func TestEvaluateConditionExpr(t *testing.T) {
	ok, err := evaluateConditionExpr(context.Background(),
		"subject.userId == object.ownerId && subject.deptIds.exists(d, d == object.deptId) && env.method == 'POST'",
		map[string]any{
			"userId":  "u-1",
			"deptIds": []string{"dept-1", "dept-2"},
		},
		map[string]any{
			"ownerId": "u-1",
			"deptId":  "dept-2",
		},
		map[string]any{
			"method": "POST",
		},
	)
	if err != nil {
		t.Fatalf("evaluate condition expr failed: %v", err)
	}
	if !ok {
		t.Fatal("expected condition expr to match")
	}
}

func TestEvaluateGrantRespectsConditionExpr(t *testing.T) {
	grant := model.RoleResourceGrant{
		ResourceCode:  "system:article:update",
		ConditionExpr: "subject.userId == object.ownerId && object.status in ['draft', 'reject']",
	}

	matched, err := evaluateGrant(grant, &model.SubjectContext{
		UserID:  "u-1",
		DeptIDs: []string{"dept-1"},
	}, map[string]any{
		"ownerId": "u-1",
		"status":  "approved",
	}, nil)
	if err != nil {
		t.Fatalf("evaluate grant failed: %v", err)
	}
	if matched {
		t.Fatal("expected grant to be rejected when condition_expr is false")
	}
}
