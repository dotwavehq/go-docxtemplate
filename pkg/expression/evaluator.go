package expression

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
)

type Evaluator struct{}

func New() *Evaluator {
	return &Evaluator{}
}

// GetValue retrieves a value via dot notation (e.g., "User.Address.City" or "Items.0.Name")
func (e *Evaluator) GetValue(path string, data map[string]any) (any, bool) {
	parts := strings.Split(path, ".")

	var current any = data

	for _, part := range parts {
		if asMap, ok := current.(map[string]any); ok {
			val, exists := asMap[part]
			if !exists {
				return nil, false
			}
			current = val
			continue
		}

		if asSlice, ok := toSlice(current); ok {
			index, err := strconv.Atoi(part)
			if err == nil && index >= 0 && index < len(asSlice) {
				current = asSlice[index]
				continue
			}
		}

		return nil, false
	}

	return current, true
}

// EvaluateCondition checks expressions like "IsActive", "Type == 'Admin'", "Price > 100.50"
func (e *Evaluator) EvaluateCondition(condition string, data map[string]any) bool {
	condition = strings.TrimSpace(condition)
	operators := []string{"==", "!=", ">=", "<=", ">", "<"}

	var op string
	var parts []string

	for _, o := range operators {
		if strings.Contains(condition, " "+o+" ") {
			op = o
			parts = strings.SplitN(condition, " "+o+" ", 2)
			break
		}
	}

	if len(parts) == 2 {
		leftKey := strings.TrimSpace(parts[0])
		rightLiteral := strings.TrimSpace(parts[1])

		leftVal, exists := e.GetValue(leftKey, data)
		if !exists {
			leftVal = nil
		}

		rightVal := parseLiteralValue(rightLiteral)

		return compare(leftVal, rightVal, op)
	}

	val, exists := e.GetValue(condition, data)
	if !exists {
		return false
	}
	return toBool(val)
}

func parseLiteralValue(s string) any {
	if (strings.HasPrefix(s, "'") && strings.HasSuffix(s, "'")) ||
		(strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"")) {
		return s[1 : len(s)-1]
	}

	lower := strings.ToLower(s)
	if lower == "true" {
		return true
	}
	if lower == "false" {
		return false
	}
	if lower == "null" || lower == "nil" {
		return nil
	}

	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}

	return s
}

func compare(left, right any, op string) bool {
	lFloat, lOk := toFloat(left)
	rFloat, rOk := toFloat(right)

	if lOk && rOk {
		switch op {
		case "==":
			return math.Abs(lFloat-rFloat) < 1e-9
		case "!=":
			return math.Abs(lFloat-rFloat) > 1e-9
		case ">":
			return lFloat > rFloat
		case "<":
			return lFloat < rFloat
		case ">=":
			return lFloat >= rFloat-1e-9
		case "<=":
			return lFloat <= rFloat+1e-9
		}
	}

	lStr := fmt.Sprintf("%v", left)
	rStr := fmt.Sprintf("%v", right)

	if left == nil {
		lStr = "null"
	}
	if right == nil {
		rStr = "null"
	}

	switch op {
	case "==":
		return lStr == rStr
	case "!=":
		return lStr != rStr
	case ">":
		return lStr > rStr
	case "<":
		return lStr < rStr
	}

	return false
}

func toFloat(v any) (float64, bool) {
	if v == nil {
		return 0, false
	}
	switch t := v.(type) {
	case float64:
		return t, true
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case int32:
		return float64(t), true
	}
	return 0, false
}

func parseLiteral(s string) any {
	s = strings.Trim(s, "\"")
	return s
}

func toBool(val any) bool {
	switch v := val.(type) {
	case bool:
		return v
	case string:
		return strings.ToLower(v) == "true" || v == "1"
	case int, float64:
		return reflect.ValueOf(v).Float() != 0
	default:
		return val != nil
	}
}

func toSlice(v any) ([]any, bool) {
	if s, ok := v.([]any); ok {
		return s, true
	}
	if s, ok := v.([]map[string]any); ok {
		res := make([]any, len(s))
		for i, x := range s {
			res[i] = x
		}
		return res, true
	}
	return nil, false
}
