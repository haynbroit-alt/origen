package origen

import (
	"strings"
	"testing"
)

func TestJSONExpressionsRejectNullAndUnusedFields(t *testing.T) {
	prefix := `{"version":1,"claim":"x is non-negative","variables":[{"name":"x","values":[0]}],"assertion":`
	suffix := `,"budget":1}`
	invalidExpressions := map[string]string{
		"null value":        `{"op":"var","name":"x","value":null}`,
		"empty args on var": `{"op":"var","name":"x","args":[]}`,
		"null args":         `{"op":"eq","args":null}`,
		"empty name on op":  `{"op":"eq","args":[{"op":"var","name":"x"},{"op":"const","value":0}],"name":""}`,
		"float constant":    `{"op":"const","value":1.0}`,
	}
	for name, expression := range invalidExpressions {
		t.Run(name, func(t *testing.T) {
			input := prefix + expression + suffix
			if _, err := DecodeManifest([]byte(input)); err == nil {
				t.Fatalf("invalid expression accepted: %s", expression)
			}
		})
	}
}

func TestDecodeManifestRejectsInt64Overflow(t *testing.T) {
	base := `{"version":1,"claim":"valid integer bounds","variables":[{"name":"n","values":[0]}],"assertion":{"op":"eq","args":[{"op":"var","name":"n"},{"op":"const","value":0}]},"budget":1}`
	cases := map[string]string{
		"values above MaxInt64": strings.Replace(base, `"values":[0]`, `"values":[9223372036854775808]`, 1),
		"values below MinInt64": strings.Replace(base, `"values":[0]`, `"values":[-9223372036854775809]`, 1),
		"const above MaxInt64":  strings.Replace(base, `"value":0`, `"value":9223372036854775808`, 1),
		"const below MinInt64":  strings.Replace(base, `"value":0`, `"value":-9223372036854775809`, 1),
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := DecodeManifest([]byte(input)); err == nil {
				t.Fatalf("out-of-range integer was accepted: %s", input)
			}
		})
	}
}
