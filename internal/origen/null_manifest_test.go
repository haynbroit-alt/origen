package origen

import "testing"

func TestDecodeManifestRejectsNulls(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"top_level_null", "null"},
		{"version_null", `{"version":null,"claim":"c","variables":[{"name":"x","values":[1]}],"assertion":{"op":"gt","args":[{"op":"var","name":"x"},{"op":"const","value":0}]},"budget":3}`},
		{"claim_null", `{"version":1,"claim":null,"variables":[{"name":"x","values":[1]}],"assertion":{"op":"gt","args":[{"op":"var","name":"x"},{"op":"const","value":0}]},"budget":3}`},
		{"budget_null", `{"version":1,"claim":"c","variables":[{"name":"x","values":[1]}],"assertion":{"op":"gt","args":[{"op":"var","name":"x"},{"op":"const","value":0}]},"budget":null}`},
		{"assertion_null", `{"version":1,"claim":"c","variables":[{"name":"x","values":[1]}],"assertion":null,"budget":3}`},
		{"values_contains_null", `{"version":1,"claim":"c","variables":[{"name":"x","values":[5,null]}],"assertion":{"op":"gt","args":[{"op":"var","name":"x"},{"op":"const","value":0}]},"budget":10}`},
		{"const_value_null", `{"version":1,"claim":"c","variables":[{"name":"x","values":[1]}],"assertion":{"op":"gt","args":[{"op":"var","name":"x"},{"op":"const","value":null}]},"budget":10}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DecodeManifest([]byte(tc.raw)); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
