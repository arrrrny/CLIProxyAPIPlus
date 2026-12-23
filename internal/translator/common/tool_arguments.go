package common

import (
	"encoding/json"

	"github.com/tidwall/gjson"
)

// schemaMetadataFields are JSON Schema metadata keywords that may appear when a
// model leaks a tool definition into the arguments field instead of argument
// values. A single occurrence is not treated as a leak because names such as
// "pattern", "format", or "type" are valid argument names; the strip is gated
// on a structural signal in isSchemaLeak.
var schemaMetadataFields = map[string]bool{
	"type":                 true,
	"description":          true,
	"properties":           true,
	"required":             true,
	"items":                true,
	"additionalProperties": true,
	"enum":                 true,
	"format":               true,
	"pattern":              true,
	"minLength":            true,
	"maxLength":            true,
	"minimum":              true,
	"maximum":              true,
	"default":              true,
	"$schema":              true,
	"$ref":                 true,
	"definitions":          true,
}

// SanitizeToolArguments strips JSON Schema metadata fields from tool call
// arguments. Some providers (notably Antigravity Gemini models) return a tool
// definition (with description, type, properties, etc.) in the arguments field
// instead of argument values, which makes downstream tool validation fail with
// errors like "must have required property 'pattern'" or "must NOT have
// additional property 'description'".
//
// Stripping is gated on a positive schema-leak signal so that a legitimate
// argument whose name happens to be a schema keyword (for example
// {"pattern": "..."} for a regex tool) is preserved rather than silently
// dropped. Non-object arguments and invalid JSON are returned untouched.
func SanitizeToolArguments(argsJSON []byte) []byte {
	if len(argsJSON) == 0 {
		return argsJSON
	}

	var result map[string]json.RawMessage
	if err := json.Unmarshal(argsJSON, &result); err != nil {
		return argsJSON
	}

	if !isSchemaLeak(result) {
		return argsJSON
	}

	cleaned := make(map[string]json.RawMessage, len(result))
	for key, value := range result {
		if !schemaMetadataFields[key] {
			cleaned[key] = value
		}
	}

	sanitized, err := json.Marshal(cleaned)
	if err != nil {
		return argsJSON
	}
	return sanitized
}

// isSchemaLeak reports whether an arguments object is a leaked JSON Schema
// definition rather than real argument values. A lone schema keyword such as
// "pattern", "format", or "type" is a valid argument name, so a single match is
// not enough. The strip is gated on a structural signal that never appears as a
// plain argument value ("properties", "additionalProperties", "$schema",
// "$ref", "definitions"), or on {"type":"object"} accompanied by at least one
// other schema keyword.
func isSchemaLeak(obj map[string]json.RawMessage) bool {
	for key := range obj {
		switch key {
		case "properties", "additionalProperties", "$schema", "$ref", "definitions":
			return true
		}
	}
	rawType, ok := obj["type"]
	if !ok {
		return false
	}
	var typeStr string
	if json.Unmarshal(rawType, &typeStr) != nil || typeStr != "object" {
		return false
	}
	for key := range obj {
		if key != "type" && schemaMetadataFields[key] {
			return true
		}
	}
	return false
}

// SanitizeToolArgumentsRaw parses raw JSON, sanitizes it, and reports whether
// the result is a valid JSON object suitable for use as tool input. It is the
// non-streaming convenience wrapper around SanitizeToolArguments.
func SanitizeToolArgumentsRaw(raw string) (string, bool) {
	if raw == "" || !gjson.Valid(raw) {
		return raw, false
	}
	sanitized := SanitizeToolArguments([]byte(raw))
	if !gjson.ValidBytes(sanitized) {
		return raw, false
	}
	return string(sanitized), true
}
