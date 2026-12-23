package openai

import "encoding/json"

// positiveInt reports whether an untyped JSON number is positive.
func positiveInt(v any) bool {
	switch n := v.(type) {
	case int:
		return n > 0
	case float64:
		return n > 0
	case json.Number:
		f, err := n.Float64()
		return err == nil && f > 0
	default:
		return false
	}
}
