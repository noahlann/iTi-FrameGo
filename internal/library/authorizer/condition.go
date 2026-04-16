package authorizer

import (
	"context"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"iTi-FrameGo/internal/model"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/types"
)

var celFieldPattern = regexp.MustCompile(`\b(subject|object|env)\.([A-Za-z_][A-Za-z0-9_]*)`)

func evaluateGrant(grant model.RoleResourceGrant, subject *model.SubjectContext, objectAttrs, envAttrs map[string]any) (bool, error) {
	subjectAttrs := map[string]any{
		"userId":    subject.UserID,
		"tenantId":  subject.TenantID,
		"roleIds":   append([]string(nil), subject.RoleIDs...),
		"roleCodes": append([]string(nil), subject.RoleCodes...),
		"deptIds":   append([]string(nil), subject.DeptIDs...),
		"postIds":   append([]string(nil), subject.PostIDs...),
		"isSuper":   subject.IsSuper,
	}
	return evaluateConditionExpr(context.Background(), grant.ConditionExpr, subjectAttrs, objectAttrs, envAttrs)
}

func evaluateConditionExpr(_ context.Context, expr string, subject, objectAttrs, envAttrs map[string]any) (bool, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return true, nil
	}
	rewritten := rewriteCELExpression(expr)

	env, err := cel.NewEnv(
		cel.Variable("subject", cel.MapType(cel.StringType, cel.DynType)),
		cel.Variable("object", cel.MapType(cel.StringType, cel.DynType)),
		cel.Variable("env", cel.MapType(cel.StringType, cel.DynType)),
	)
	if err != nil {
		return false, err
	}

	ast, issues := env.Compile(rewritten)
	if issues != nil && issues.Err() != nil {
		return false, issues.Err()
	}

	program, err := env.Program(ast)
	if err != nil {
		return false, err
	}

	out, _, err := program.Eval(map[string]any{
		"subject": cloneMap(subject),
		"object":  cloneMap(objectAttrs),
		"env":     cloneMap(envAttrs),
	})
	if err != nil {
		return false, err
	}

	switch value := out.Value().(type) {
	case bool:
		return value, nil
	case types.Bool:
		return bool(value), nil
	default:
		return false, fmt.Errorf("condition_expr must return bool, got %T", out.Value())
	}
}

func rewriteCELExpression(expr string) string {
	return celFieldPattern.ReplaceAllString(expr, `$1['$2']`)
}

func resolveOperandValue(path string, subject, objectAttrs, envAttrs map[string]any) (any, error) {
	path = strings.TrimSpace(path)
	if after, ok := strings.CutPrefix(path, "$"); ok {
		path = after
	}
	if !strings.Contains(path, ".") {
		return path, nil
	}
	parts := strings.SplitN(path, ".", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid condition path: %s", path)
	}
	switch parts[0] {
	case "subject":
		return lookupValue(subject, parts[1]), nil
	case "object":
		return lookupValue(objectAttrs, parts[1]), nil
	case "env":
		return lookupValue(envAttrs, parts[1]), nil
	default:
		return path, nil
	}
}

func resolveRightValue(value any, subject, objectAttrs, envAttrs map[string]any) (any, error) {
	switch typed := value.(type) {
	case string:
		if strings.HasPrefix(typed, "$") || strings.HasPrefix(typed, "subject.") || strings.HasPrefix(typed, "object.") || strings.HasPrefix(typed, "env.") {
			return resolveOperandValue(typed, subject, objectAttrs, envAttrs)
		}
		return typed, nil
	case []any:
		result := make([]any, 0, len(typed))
		for _, item := range typed {
			resolved, err := resolveRightValue(item, subject, objectAttrs, envAttrs)
			if err != nil {
				return nil, err
			}
			result = append(result, resolved)
		}
		return result, nil
	default:
		return value, nil
	}
}

func lookupValue(data map[string]any, path string) any {
	if data == nil || path == "" {
		return nil
	}
	if !strings.Contains(path, ".") {
		return data[path]
	}
	current := any(data)
	for _, part := range strings.Split(path, ".") {
		next, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current = next[part]
	}
	return current
}

func compareEqual(left, right any) bool {
	if leftFloat, leftOK := toFloat(left); leftOK {
		if rightFloat, rightOK := toFloat(right); rightOK {
			return leftFloat == rightFloat
		}
	}
	return reflect.DeepEqual(normalizeComparable(left), normalizeComparable(right))
}

func containsValue(container, target any) bool {
	switch typed := container.(type) {
	case []string:
		targetText, ok := target.(string)
		if !ok {
			return false
		}
		for _, item := range typed {
			if item == targetText {
				return true
			}
		}
	case []any:
		for _, item := range typed {
			if compareEqual(item, target) {
				return true
			}
		}
	case string:
		targetText, ok := target.(string)
		return ok && strings.Contains(typed, targetText)
	}
	return false
}

func intersects(left, right any) bool {
	leftSlice := toAnySlice(left)
	rightSlice := toAnySlice(right)
	for _, leftItem := range leftSlice {
		for _, rightItem := range rightSlice {
			if compareEqual(leftItem, rightItem) {
				return true
			}
		}
	}
	return false
}

func compareOrder(left, right any, op string) (bool, error) {
	if leftTime, ok := toTime(left); ok {
		if rightTime, rightOK := toTime(right); rightOK {
			return compareByOperator(leftTime.Compare(rightTime), op), nil
		}
	}
	if leftFloat, ok := toFloat(left); ok {
		if rightFloat, rightOK := toFloat(right); rightOK {
			switch op {
			case ">":
				return leftFloat > rightFloat, nil
			case ">=":
				return leftFloat >= rightFloat, nil
			case "<":
				return leftFloat < rightFloat, nil
			case "<=":
				return leftFloat <= rightFloat, nil
			}
		}
	}
	leftText := fmt.Sprint(left)
	rightText := fmt.Sprint(right)
	return compareByOperator(strings.Compare(leftText, rightText), op), nil
}

func compareByOperator(compareResult int, op string) bool {
	switch op {
	case ">":
		return compareResult > 0
	case ">=":
		return compareResult >= 0
	case "<":
		return compareResult < 0
	case "<=":
		return compareResult <= 0
	default:
		return false
	}
}

func toAnySlice(value any) []any {
	switch typed := value.(type) {
	case []any:
		return typed
	case []string:
		result := make([]any, 0, len(typed))
		for _, item := range typed {
			result = append(result, item)
		}
		return result
	default:
		return nil
	}
}

func toFloat(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int8:
		return float64(typed), true
	case int16:
		return float64(typed), true
	case int32:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case uint:
		return float64(typed), true
	case uint8:
		return float64(typed), true
	case uint16:
		return float64(typed), true
	case uint32:
		return float64(typed), true
	case uint64:
		return float64(typed), true
	case string:
		value, err := strconv.ParseFloat(typed, 64)
		return value, err == nil
	default:
		return 0, false
	}
}

func toTime(value any) (time.Time, bool) {
	switch typed := value.(type) {
	case time.Time:
		return typed, true
	case *time.Time:
		if typed == nil {
			return time.Time{}, false
		}
		return *typed, true
	case string:
		for _, layout := range []string{time.RFC3339, time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02"} {
			if parsed, err := time.Parse(layout, typed); err == nil {
				return parsed, true
			}
		}
	}
	return time.Time{}, false
}

func normalizeComparable(value any) any {
	switch typed := value.(type) {
	case []string:
		result := make([]any, 0, len(typed))
		for _, item := range typed {
			result = append(result, item)
		}
		return result
	default:
		return value
	}
}
