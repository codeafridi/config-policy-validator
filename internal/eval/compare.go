package eval

import (
	"fmt"
	"math"
	"reflect"
	"regexp"
	"strconv"
)

func jsonEqual(a, b any) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	switch av := a.(type) {
	case float64:
		bv, ok := b.(float64)
		if !ok {
			if bn, ok := asFloat64(b); ok {
				return numericEqual(av, bn)
			}
			return false
		}
		return numericEqual(av, bv)
	case jsonNumber:
		bf, ok := asFloat64(b)
		if !ok {
			return false
		}
		af, _ := av.Float64()
		return numericEqual(af, bf)
	default:
		if bf, ok := asFloat64(a); ok {
			if bb, ok := asFloat64(b); ok {
				return numericEqual(bf, bb)
			}
		}
		return reflect.DeepEqual(a, b)
	}
}

// jsonNumber supports encoding/json.Number if callers pass it through.
type jsonNumber interface {
	Float64() (float64, error)
}

func asFloat64(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case jsonNumber:
		f, err := x.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func numericEqual(a, b float64) bool {
	if math.IsNaN(a) || math.IsNaN(b) {
		return false
	}
	ai, aok := floatToInt64(a)
	bi, bok := floatToInt64(b)
	if aok && bok {
		return ai == bi
	}
	const eps = 1e-9
	if math.IsInf(a, 0) || math.IsInf(b, 0) {
		return a == b
	}
	return math.Abs(a-b) <= eps*(1+math.Max(math.Abs(a), math.Abs(b)))
}

func floatToInt64(f float64) (int64, bool) {
	if math.Trunc(f) != f || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	if f > float64(math.MaxInt64) || f < float64(math.MinInt64) {
		return 0, false
	}
	return int64(f), true
}

func valueTypeName(v any) string {
	if v == nil {
		return "null"
	}
	switch v.(type) {
	case string:
		return "string"
	case bool:
		return "bool"
	case float64, float32, int, int64, jsonNumber:
		return "number"
	case map[string]any:
		return "object"
	case []any:
		return "array"
	default:
		return fmt.Sprintf("%T", v)
	}
}

func matchRegex(pattern, s string) error {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return fmt.Errorf("invalid matches regex: %w", err)
	}
	if !re.MatchString(s) {
		return fmt.Errorf("value does not match pattern")
	}
	return nil
}
