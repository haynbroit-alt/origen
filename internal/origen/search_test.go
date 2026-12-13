package origen

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"testing"
)

func simpleManifest(budget uint64) Manifest {
	return Manifest{
		Version:   1,
		Claim:     "x is non-negative",
		Variables: []Variable{{Name: "x", Values: []int64{0, 1, 2}}},
		Assertion: Expr{Op: "gte", Args: []Expr{variable("x"), constant(0)}},
		Budget:    budget,
	}
}

func variable(name string) Expr { return Expr{Op: "var", Name: name} }

func constant(value int64) Expr { return Expr{Op: "const", Value: &value} }

func TestSearchFindsAndVerifiesCounterexample(t *testing.T) {
	manifest := Manifest{
		Version: 1,
		Claim:   "Adding y never reduces x",
		Variables: []Variable{
			{Name: "x", Values: []int64{0, 1}},
			{Name: "y", Values: []int64{-1, 1}},
		},
		Assertion: Expr{Op: "gte", Args: []Expr{
			{Op: "add", Args: []Expr{variable("x"), variable("y")}},
			variable("x"),
		}},
		Budget: 4,
	}

	result, err := Search(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != CounterexampleFound {
		t.Fatalf("status = %q, want %q", result.Status, CounterexampleFound)
	}
	if result.Witness["x"] != 0 || result.Witness["y"] != -1 {
		t.Fatalf("unexpected first witness: %#v", result.Witness)
	}
	if result.Evaluated != 1 || result.SpaceSize != "4" {
		t.Fatalf("unexpected work accounting: evaluated=%d space=%s", result.Evaluated, result.SpaceSize)
	}
	if result.EvidenceScope != EvidenceScope || len(result.ManifestSHA256) != 64 {
		t.Fatalf("unexpected result metadata: %#v", result)
	}
	if _, err := Verify(manifest, result); err != nil {
		t.Fatalf("valid result rejected: %v", err)
	}

	result.Witness["y"] = 1
	if _, err := Verify(manifest, result); err == nil {
		t.Fatal("tampered witness was accepted")
	}
}

func TestNoCounterexampleRequiresExhaustiveSearch(t *testing.T) {
	manifest := simpleManifest(3)
	result, err := Search(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != NoCounterexample || result.Evaluated != 3 {
		t.Fatalf("got status %q after %d evaluations", result.Status, result.Evaluated)
	}

	manifest.Budget = 2
	result, err = Search(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != SearchIncomplete || result.Evaluated != 2 {
		t.Fatalf("partial sweep mislabeled: status=%q evaluated=%d", result.Status, result.Evaluated)
	}
}

func TestSearchHandlesArithmeticBeyondInt64(t *testing.T) {
	maxInt64 := int64(1<<63 - 1)
	manifest := Manifest{
		Version:   1,
		Claim:     "The square of the maximum input is non-negative",
		Variables: []Variable{{Name: "n", Values: []int64{maxInt64}}},
		Assertion: Expr{Op: "gte", Args: []Expr{
			{Op: "mul", Args: []Expr{variable("n"), variable("n")}},
			constant(0),
		}},
		Budget: 1,
	}
	result, err := Search(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != NoCounterexample {
		t.Fatalf("large intermediate arithmetic failed: %#v", result)
	}
}

func TestSearchUsesArbitraryPrecisionForSpaceSize(t *testing.T) {
	manifest := Manifest{Version: 1, Claim: "x equals itself", Budget: 1}
	for index := 0; index < MaxVariables; index++ {
		manifest.Variables = append(manifest.Variables, Variable{
			Name:   fmt.Sprintf("v%d", index),
			Values: makeIntRange(MaxValuesPerVar),
		})
	}
	manifest.Assertion = Expr{Op: "eq", Args: []Expr{variable("v0"), variable("v0")}}
	result, err := Search(manifest)
	if err != nil {
		t.Fatal(err)
	}
	want := new(big.Int).Exp(big.NewInt(MaxValuesPerVar), big.NewInt(MaxVariables), nil).String()
	if result.SpaceSize != want || result.Status != SearchIncomplete || result.Evaluated != 1 {
		t.Fatalf("wrong large-space accounting: size=%s status=%s evaluated=%d", result.SpaceSize, result.Status, result.Evaluated)
	}
}

func makeIntRange(length int) []int64 {
	values := make([]int64, length)
	for index := range values {
		values[index] = int64(index)
	}
	return values
}

func TestDecodeManifestRejectsUnknownFieldsAndTrailingValues(t *testing.T) {
	valid := `{"version":1,"claim":"x is non-negative","variables":[{"name":"x","values":[0]}],"assertion":{"op":"gte","args":[{"op":"var","name":"x"},{"op":"const","value":0}]},"budget":1}`
	for name, input := range map[string]string{
		"unknown root field":       strings.Replace(valid, `"budget":1`, `"budget":1,"extra":1`, 1),
		"unknown expression field": strings.Replace(valid, `"name":"x"`, `"name":"x","code":"no"`, 1),
		"trailing object":          valid + ` {}`,
		"float input":              strings.Replace(valid, `"values":[0]`, `"values":[0.5]`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := DecodeManifest([]byte(input)); err == nil {
				t.Fatal("invalid manifest was accepted")
			}
		})
	}
}

func TestDecodeManifestRejectsInvalidDomainAndExpression(t *testing.T) {
	valid := simpleManifest(3)
	cases := map[string]Manifest{
		"duplicate variable":     func() Manifest { m := valid; m.Variables = append(m.Variables, m.Variables[0]); return m }(),
		"duplicate domain value": func() Manifest { m := valid; m.Variables = []Variable{{Name: "x", Values: []int64{1, 1}}}; return m }(),
		"unknown variable": func() Manifest {
			m := valid
			m.Assertion = Expr{Op: "eq", Args: []Expr{variable("missing"), constant(0)}}
			return m
		}(),
		"unknown operator":     func() Manifest { m := valid; m.Assertion = Expr{Op: "call_python"}; return m }(),
		"wrong assertion type": func() Manifest { m := valid; m.Assertion = variable("x"); return m }(),
		"missing constant value": func() Manifest {
			m := valid
			m.Assertion = Expr{Op: "eq", Args: []Expr{Expr{Op: "const"}, constant(0)}}
			return m
		}(),
		"budget zero":      func() Manifest { m := valid; m.Budget = 0; return m }(),
		"budget too large": func() Manifest { m := valid; m.Budget = MaxEvaluations + 1; return m }(),
		"empty values":     func() Manifest { m := valid; m.Variables = []Variable{{Name: "x"}}; return m }(),
	}
	for name, manifest := range cases {
		t.Run(name, func(t *testing.T) {
			if err := ValidateManifest(manifest); err == nil {
				t.Fatal("invalid manifest was accepted")
			}
		})
	}
}

func TestExpressionCycleIsRejectedAtDepthLimit(t *testing.T) {
	args := make([]Expr, 1)
	args[0] = Expr{Op: "not", Args: args}
	manifest := simpleManifest(1)
	manifest.Assertion = Expr{Op: "not", Args: args}
	if err := ValidateManifest(manifest); err == nil {
		t.Fatal("cyclic expression was accepted")
	}
}

func TestManifestDigestIsDeterministicAndBindsOrder(t *testing.T) {
	manifest := simpleManifest(3)
	first, err := ManifestDigest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	second, err := ManifestDigest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("same manifest produced different digests")
	}
	manifest.Variables[0].Values[0], manifest.Variables[0].Values[1] = 1, 0
	changed, err := ManifestDigest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if first == changed {
		t.Fatal("value order was not bound into the digest")
	}
}

func TestDecodeResultIsStrict(t *testing.T) {
	manifest := simpleManifest(3)
	result, err := Search(manifest)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeResult(encoded); err != nil {
		t.Fatalf("valid result rejected: %v", err)
	}
	if _, err := DecodeResult(append(encoded[:len(encoded)-1], []byte(`,"unexpected":true}`)...)); err == nil {
		t.Fatal("unknown result field was accepted")
	}
}

func FuzzDecodeManifestNeverPanics(f *testing.F) {
	f.Add([]byte(`{"version":1,"claim":"x is non-negative","variables":[{"name":"x","values":[0]}],"assertion":{"op":"gte","args":[{"op":"var","name":"x"},{"op":"const","value":0}]},"budget":1}`))
	f.Add([]byte(`{"version":1}`))
	f.Add([]byte(`not json`))
	f.Fuzz(func(t *testing.T, data []byte) {
		manifest, err := DecodeManifest(data)
		if err == nil {
			if _, err := Search(manifest); err != nil {
				t.Fatalf("validated input failed to search: %v", err)
			}
		}
	})
}
