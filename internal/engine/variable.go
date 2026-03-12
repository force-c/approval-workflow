package engine

import (
	"regexp"
	"strings"

	"github.com/Knetic/govaluate"
)

// 变量表达式使用 `$field` 形式，执行前会转换成可计算表达式。
var variableExprPattern = regexp.MustCompile(`\$([a-zA-Z0-9_]+)`)

func trimVariablePrefix(value string) string {
	return strings.TrimPrefix(value, "$")
}

// mergeVariables 用新的变量覆盖旧值，常用于任务处理后回写实例变量。
func mergeVariables(base map[string]any, extra map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}

// evaluateExpression 用于计算连线条件表达式。
func evaluateExpression(expr string, variables map[string]any) (bool, error) {
	if strings.TrimSpace(expr) == "" {
		return true, nil
	}
	sanitized := variableExprPattern.ReplaceAllString(expr, `${1}`)
	parsed, err := govaluate.NewEvaluableExpression(sanitized)
	if err != nil {
		return false, err
	}
	result, err := parsed.Evaluate(variables)
	if err != nil {
		return false, err
	}
	matched, ok := result.(bool)
	if !ok {
		return false, nil
	}
	return matched, nil
}
