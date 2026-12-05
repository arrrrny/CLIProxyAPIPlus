package common

import (
	"testing"

	"github.com/tidwall/gjson"
)

func TestSanitizeToolArguments(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "clean args unchanged",
			in:   `{"q":"x","limit":5}`,
			want: `{"q":"x","limit":5}`,
		},
		{
			name: "schema leak stripped",
			in:   `{"type":"object","description":"a tool","properties":{"pattern":{"type":"string"}},"required":["pattern"]}`,
			want: `{}`,
		},
		{
			name: "legit pattern key preserved",
			in:   `{"pattern":"[a-z]+"}`,
			want: `{"pattern":"[a-z]+"}`,
		},
		{
			name: "legit format and type values preserved",
			in:   `{"format":"json","type":"custom"}`,
			want: `{"format":"json","type":"custom"}`,
		},
		{
			name: "type object alone is not a leak",
			in:   `{"type":"object"}`,
			want: `{"type":"object"}`,
		},
		{
			name: "type object with sibling schema keyword stripped",
			in:   `{"type":"object","required":["a"]}`,
			want: `{}`,
		},
		{
			name: "additionalProperties signals leak",
			in:   `{"additionalProperties":false,"x":1}`,
			want: `{"x":1}`,
		},
		{
			name: "non-object returned untouched",
			in:   `[1,2,3]`,
			want: `[1,2,3]`,
		},
		{
			name: "empty returned untouched",
			in:   ``,
			want: ``,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := string(SanitizeToolArguments([]byte(tc.in)))
			if got != tc.want {
				t.Fatalf("SanitizeToolArguments(%s) = %s, want %s", tc.in, got, tc.want)
			}
			if tc.want == `{}` || tc.want == `` {
				return
			}
			if !gjson.Valid(got) {
				t.Fatalf("output is not valid JSON: %s", got)
			}
		})
	}
}

func TestSanitizeToolArgumentsRaw(t *testing.T) {
	cases := []struct {
		name      string
		in        string
		want      string
		wantValid bool
	}{
		{name: "clean", in: `{"a":1}`, want: `{"a":1}`, wantValid: true},
		{name: "leak", in: `{"type":"object","properties":{}}`, want: `{}`, wantValid: true},
		{name: "invalid", in: `{`, want: `{`, wantValid: false},
		{name: "empty", in: ``, want: ``, wantValid: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := SanitizeToolArgumentsRaw(tc.in)
			if got != tc.want || ok != tc.wantValid {
				t.Fatalf("SanitizeToolArgumentsRaw(%s) = (%s, %v), want (%s, %v)", tc.in, got, ok, tc.want, tc.wantValid)
			}
		})
	}
}
