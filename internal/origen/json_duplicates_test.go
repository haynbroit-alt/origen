package origen

import (
	"strings"
	"testing"
)

func TestStrictDecoderRejectsDuplicateKeys(t *testing.T) {
	valid := `{"version":1,"claim":"x is non-negative","variables":[{"name":"x","values":[0]}],"assertion":{"op":"gte","args":[{"op":"var","name":"x"},{"op":"const","value":0}]},"budget":1}`
	cases := map[string]string{
		"root key":              strings.Replace(valid, `"version":1`, `"version":1,"version":1`, 1),
		"nested expression key": strings.Replace(valid, `"name":"x"`, `"name":"x","name":"x"`, 1),
		"trailing object":       valid + ` {}`,
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := DecodeManifest([]byte(input)); err == nil {
				t.Fatal("ambiguous JSON was accepted")
			}
		})
	}
}

func TestStrictDecoderBoundsJSONNesting(t *testing.T) {
	prefix := `{"version":1,"claim":"x is non-negative","variables":[{"name":"x","values":[0]}],"assertion":{"op":"gte","args":[{"op":"var","name":"x"},{"op":"const","value":0}]},"budget":1,"extra":`
	deep := strings.Repeat("[", maxJSONNesting+2) + `0` + strings.Repeat("]", maxJSONNesting+2)
	if _, err := DecodeManifest([]byte(prefix + deep + `}`)); err == nil {
		t.Fatal("excessively nested JSON was accepted")
	}
}
