package casbin

import (
	"encoding/json"
	"strings"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/util"
	"github.com/gogf/gf/v2/util/gconv"
)

func RegisterCustomFunctions(e *casbin.Enforcer) {
	// 基础匹配函数
	e.AddFunction("keyMatch", wrapBoolFunc(util.KeyMatch))
	e.AddFunction("keyMatch2", wrapBoolFunc(util.KeyMatch2))
	e.AddFunction("keyMatch3", wrapBoolFunc(util.KeyMatch3))
	e.AddFunction("keyMatch4", wrapBoolFunc(util.KeyMatch4))
	e.AddFunction("regexMatch", wrapBoolFunc(util.RegexMatch))
	e.AddFunction("ipMatch", wrapBoolFunc(util.IPMatch))

	// 自定义通配符匹配函数（支持 * 和 **）
	e.AddFunction("keyMatchLan", keyMatchLanFunc)

	// 条件评估函数
	e.AddFunction("evalCondition", evalConditionFunc)
}

// keyMatchLanFunc 自定义通配符匹配函数
// 支持:
//   - * 匹配单级（不含分隔符 .）
//   - ** 匹配多级（含分隔符 .）
//
// 示例:
//   - system.* 匹配 system.user，不匹配 system.user.list
//   - system.** 匹配 system.user、system.user.list、system.user.detail.info
//   - system.*.list 匹配 system.user.list、system.role.list
//   - *.** 匹配任意权限码
func keyMatchLanFunc(args ...any) (any, error) {
	if len(args) < 2 {
		return false, nil
	}

	key := gconv.String(args[0])     // 实际权限码
	pattern := gconv.String(args[1]) // 策略权限码

	return keyMatchLan(key, pattern), nil
}

// keyMatchLan 执行通配符匹配
func keyMatchLan(key, pattern string) bool {
	// 完全相等
	if key == pattern {
		return true
	}

	// 空值处理
	if key == "" || pattern == "" {
		return false
	}

	// 分割
	keyParts := strings.Split(key, ".")
	patternParts := strings.Split(pattern, ".")

	return matchParts(keyParts, patternParts, 0, 0)
}

// matchParts 递归匹配各部分
func matchParts(keyParts, patternParts []string, ki, pi int) bool {
	// 模式已匹配完
	if pi >= len(patternParts) {
		return ki >= len(keyParts)
	}

	// key 已匹配完但模式还有
	if ki >= len(keyParts) {
		// 剩余模式必须全是 ** 才能匹配
		for i := pi; i < len(patternParts); i++ {
			if patternParts[i] != "**" {
				return false
			}
		}
		return true
	}

	currentPattern := patternParts[pi]

	switch currentPattern {
	case "**":
		// ** 匹配零个或多个部分
		// 尝试匹配 0 个（跳过 **）
		if matchParts(keyParts, patternParts, ki, pi+1) {
			return true
		}
		// 尝试匹配 1 个或多个（消耗 key 的一部分，** 保持）
		if matchParts(keyParts, patternParts, ki+1, pi) {
			return true
		}
		return false

	case "*":
		// * 匹配单个部分
		return matchParts(keyParts, patternParts, ki+1, pi+1)

	default:
		// 精确匹配
		if keyParts[ki] != currentPattern {
			return false
		}
		return matchParts(keyParts, patternParts, ki+1, pi+1)
	}
}

func wrapBoolFunc(fn func(string, string) bool) func(...any) (any, error) {
	return func(args ...any) (any, error) {
		if len(args) < 2 {
			return false, nil
		}
		key1 := gconv.String(args[0])
		key2 := gconv.String(args[1])
		return fn(key1, key2), nil
	}
}

// evalConditionFunc 评估条件表达式
// args[0]: 实际条件（JSON字符串或map）
// args[1]: 策略条件（JSON字符串或map）
func evalConditionFunc(args ...any) (any, error) {
	if len(args) < 2 {
		return true, nil
	}

	actualCond := args[0]
	policyCond := args[1]

	// 如果策略条件为空或通配符，直接通过
	policyCondStr := gconv.String(policyCond)
	if policyCondStr == "" || policyCondStr == "*" || policyCondStr == "null" {
		return true, nil
	}

	// 解析实际条件
	actualMap, err := parseCondition(actualCond)
	if err != nil {
		return false, nil
	}

	// 解析策略条件
	policyMap, err := parseCondition(policyCond)
	if err != nil {
		// 如果策略条件解析失败，默认通过（向后兼容）
		return true, nil
	}

	// 评估条件
	return evaluateConditions(actualMap, policyMap), nil
}

// parseCondition 解析条件（支持JSON字符串和map）
func parseCondition(cond any) (map[string]any, error) {
	switch v := cond.(type) {
	case map[string]any:
		return v, nil
	case string:
		if v == "" || v == "*" {
			return make(map[string]any), nil
		}
		var result map[string]any
		if err := json.Unmarshal([]byte(v), &result); err != nil {
			return nil, err
		}
		return result, nil
	default:
		// 尝试转换为字符串再解析
		str := gconv.String(v)
		if str == "" || str == "*" {
			return make(map[string]any), nil
		}
		var result map[string]any
		if err := json.Unmarshal([]byte(str), &result); err != nil {
			return nil, err
		}
		return result, nil
	}
}

// evaluateConditions 评估条件匹配
func evaluateConditions(actual map[string]any, condition map[string]any) bool {
	for key, expectedValue := range condition {
		actualValue, exists := actual[key]

		// 处理 $exists 操作符
		if expectedMap, ok := expectedValue.(map[string]any); ok {
			if existsVal, hasExists := expectedMap["$exists"]; hasExists {
				shouldExist := gconv.Bool(existsVal)
				if shouldExist != exists {
					return false
				}
				continue
			}
		}

		// 如果条件要求存在但实际不存在，返回false
		if !exists {
			return false
		}

		// 比较值
		if !compareValues(actualValue, expectedValue) {
			return false
		}
	}

	return true
}

// compareValues 比较值（支持多种比较操作）
func compareValues(actual, expected any) bool {
	// 处理数组（IN操作）
	if expectedArray, ok := expected.([]any); ok {
		actualStr := gconv.String(actual)
		for _, item := range expectedArray {
			if actualStr == gconv.String(item) {
				return true
			}
		}
		return false
	}

	// 处理对象（操作符）
	if expectedMap, ok := expected.(map[string]any); ok {
		return compareWithOperators(actual, expectedMap)
	}

	// 处理字符串（支持通配符）
	if expectedStr, ok := expected.(string); ok {
		actualStr := gconv.String(actual)
		// 支持通配符匹配
		if strings.Contains(expectedStr, "*") {
			return util.KeyMatch(actualStr, expectedStr)
		}
		return actualStr == expectedStr
	}

	// 默认相等比较
	return gconv.String(actual) == gconv.String(expected)
}

// compareWithOperators 使用操作符比较
func compareWithOperators(actual any, operators map[string]any) bool {
	actualFloat := gconv.Float64(actual)
	actualIsNum := actualFloat != 0 || gconv.String(actual) == "0"

	for op, opValue := range operators {
		switch op {
		case "$eq", "=":
			return gconv.String(actual) == gconv.String(opValue)

		case "$ne", "!=":
			return gconv.String(actual) != gconv.String(opValue)

		case "$gt", ">":
			if !actualIsNum {
				return false
			}
			opFloat := gconv.Float64(opValue)
			return actualFloat > opFloat

		case "$gte", ">=":
			if !actualIsNum {
				return false
			}
			opFloat := gconv.Float64(opValue)
			return actualFloat >= opFloat

		case "$lt", "<":
			if !actualIsNum {
				return false
			}
			opFloat := gconv.Float64(opValue)
			return actualFloat < opFloat

		case "$lte", "<=":
			if !actualIsNum {
				return false
			}
			opFloat := gconv.Float64(opValue)
			return actualFloat <= opFloat

		case "$in":
			opArray, ok := opValue.([]any)
			if !ok {
				return false
			}
			actualStr := gconv.String(actual)
			for _, item := range opArray {
				if actualStr == gconv.String(item) {
					return true
				}
			}
			return false

		case "$nin", "$notIn":
			opArray, ok := opValue.([]any)
			if !ok {
				return false
			}
			actualStr := gconv.String(actual)
			for _, item := range opArray {
				if actualStr == gconv.String(item) {
					return false
				}
			}
			return true

		case "$regex":
			pattern := gconv.String(opValue)
			actualStr := gconv.String(actual)
			return util.RegexMatch(actualStr, pattern)

		case "$exists":
			// $exists 已经在 evaluateConditions 中处理
			continue

		default:
			// 未知操作符，返回false
			return false
		}
	}

	return true
}
