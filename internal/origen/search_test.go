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
	if result.Evaluated != 4 || result.SpaceSize != "4" {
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

func TestSearchChoosesMinimumIndependentOfInputOrder(t *testing.T) {
	manifest := Manifest{
		Version: 1,
		Claim:   "x plus y is zero",
		Variables: []Variable{
			{Name: "x", Values: []int64{1, -1, 0}},
			{Name: "y", Values: []int64{1, 0, -1}},
		},
		Assertion: Expr{Op: "eq", Args: []Expr{
			{Op: "add", Args: []Expr{variable("x"), variable("y")}},
			constant(0),
		}},
		Budget: 9,
	}
	permuted := Manifest{
		Version: 1,
		Claim:   manifest.Claim,
		Variables: []Variable{
			{Name: "y", Values: []int64{-1, 1, 0}},
			{Name: "x", Values: []int64{0, 1, -1}},
		},
		Assertion: manifest.Assertion,
		Budget:    manifest.Budget,
	}

	for name, input := range map[string]Manifest{"original": manifest, "permuted": permuted} {
		t.Run(name, func(t *testing.T) {
			result, err := Search(input)
			if err != nil {
				t.Fatal(err)
			}
			if result.Status != CounterexampleFound || result.Evaluated != 9 {
				t.Fatalf("search did not complete: status=%q evaluated=%d", result.Status, result.Evaluated)
			}
			if result.Witness["x"] != -1 || result.Witness["y"] != 0 {
				t.Fatalf("wrong minimum witness: %#v", result.Witness)
			}
			verification, err := Verify(input, result)
			if err != nil || !verification.Verified {
				t.Fatalf("complete result did not verify: verification=%#v err=%v", verification, err)
			}
		})
	}
}

func TestBudgetCutKeepsCertificateFalse(t *testing.T) {
	manifest := Manifest{
		Version:   1,
		Claim:     "x is non-negative",
		Variables: []Variable{{Name: "x", Values: []int64{1, -1, -3, 0}}},
		Assertion: Expr{Op: "gte", Args: []Expr{variable("x"), constant(0)}},
		Budget:    1,
	}
	result, err := Search(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != SearchIncomplete || result.Evaluated != 1 || result.Witness["x"] != -3 {
		t.Fatalf("budget-limited search mislabeled or lost its candidate: %#v", result)
	}
	verification, err := Verify(manifest, result)
	if err != nil {
		t.Fatal(err)
	}
	if verification.Verified || verification.Status != SearchIncomplete {
		t.Fatalf("incomplete replay was certified: %#v", verification)
	}

	manifest.Budget = 4
	complete, err := Search(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if complete.Status != CounterexampleFound || complete.Witness["x"] != -1 {
		t.Fatalf("complete search did not certify the minimum: %#v", complete)
	}
	verification, err = Verify(manifest, complete)
	if err != nil || !verification.Verified {
		t.Fatalf("complete replay did not verify: verification=%#v err=%v", verification, err)
	}
}

func TestBudgetCutTraversalIsCanonicalAcrossInputPermutations(t *testing.T) {
	assertion := Expr{Op: "not", Args: []Expr{{Op: "and", Args: []Expr{
		{Op: "eq", Args: []Expr{variable("x"), constant(0)}},
		{Op: "eq", Args: []Expr{variable("y"), constant(0)}},
	}}}}
	original := Manifest{
		Version: 1,
		Claim:   "Only the origin falsifies the assertion",
		Variables: []Variable{
			{Name: "x", Values: []int64{0, 1}},
			{Name: "y", Values: []int64{0, 1}},
		},
		Assertion: assertion,
		Budget:    1,
	}
	permuted := Manifest{
		Version: 1,
		Claim:   original.Claim,
		Variables: []Variable{
			{Name: "y", Values: []int64{1, 0}},
			{Name: "x", Values: []int64{1, 0}},
		},
		Assertion: assertion,
		Budget:    original.Budget,
	}

	results := make([]SearchResult, 0, 2)
	for _, manifest := range []Manifest{original, permuted} {
		result, err := Search(manifest)
		if err != nil {
			t.Fatal(err)
		}
		if result.Status != SearchIncomplete || result.Evaluated != 1 || result.SpaceSize != "4" {
			t.Fatalf("unexpected partial search result: status=%q evaluated=%d space=%q", result.Status, result.Evaluated, result.SpaceSize)
		}
		if len(result.Witness) != 2 || result.Witness["x"] != 0 || result.Witness["y"] != 0 {
			t.Fatalf("canonical first assignment was not retained as the partial witness: %#v", result.Witness)
		}
		verification, err := Verify(manifest, result)
		if err != nil || verification.Verified || verification.Status != SearchIncomplete {
			t.Fatalf("partial result was incorrectly certified: verification=%#v err=%v", verification, err)
		}
		results = append(results, result)
	}

	if results[0].Status != results[1].Status || results[0].Evaluated != results[1].Evaluated ||
		results[0].SpaceSize != results[1].SpaceSize || results[0].Witness["x"] != results[1].Witness["x"] ||
		results[0].Witness["y"] != results[1].Witness["y"] {
		t.Fatalf("input permutations changed the partial search result: first=%#v second=%#v", results[0], results[1])
	}
	if results[0].ManifestSHA256 == results[1].ManifestSHA256 {
		t.Fatal("manifest permutation did not change the manifest digest")
	}
}

func TestSearchMinInt64AbsoluteValueDoesNotOverflow(t *testing.T) {
	minInt64 := int64(-1 << 63)
	manifest := Manifest{
		Version:   1,
		Claim:     "x equals zero",
		Variables: []Variable{{Name: "x", Values: []int64{minInt64, 1, -1, 0}}},
		Assertion: Expr{Op: "eq", Args: []Expr{variable("x"), constant(0)}},
		Budget:    4,
	}
	result, err := Search(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != CounterexampleFound || result.Witness["x"] != -1 {
		t.Fatalf("MinInt64 corrupted absolute-value minimization: %#v", result)
	}
}

func TestSearchMinimalityScoreExceedsUint64AcrossVariables(t *testing.T) {
	minInt64 := int64(-1 << 63)
	assignmentIs := func(x, y int64) Expr {
		return Expr{Op: "and", Args: []Expr{
			{Op: "eq", Args: []Expr{variable("x"), constant(x)}},
			{Op: "eq", Args: []Expr{variable("y"), constant(y)}},
		}}
	}
	manifest := Manifest{
		Version: 1,
		Claim:   "The assertion fails only at three assignments",
		Variables: []Variable{
			{Name: "x", Values: []int64{minInt64, -1, 0}},
			{Name: "y", Values: []int64{minInt64, -1, 0}},
		},
		Assertion: Expr{Op: "not", Args: []Expr{{Op: "or", Args: []Expr{
			assignmentIs(minInt64, minInt64),
			assignmentIs(-1, 0),
			assignmentIs(0, -1),
		}}}},
		Budget: 9,
	}
	result, err := Search(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != CounterexampleFound || result.Evaluated != 9 || result.SpaceSize != "9" {
		t.Fatalf("search did not finish all nine assignments: status=%q evaluated=%d space=%s", result.Status, result.Evaluated, result.SpaceSize)
	}
	if result.Witness["x"] != -1 || result.Witness["y"] != 0 {
		t.Fatalf("wrong minimal counterexample across scores beyond uint64: %#v", result.Witness)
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

func TestDecodeManifestSearchesInt64BoundsWithoutWraparound(t *testing.T) {
	input := `{"version":1,"claim":"n squared is greater than n","variables":[{"name":"n","values":[-9223372036854775808,9223372036854775807]}],"assertion":{"op":"gt","args":[{"op":"mul","args":[{"op":"var","name":"n"},{"op":"var","name":"n"}]},{"op":"var","name":"n"}]},"budget":2}`
	manifest, err := DecodeManifest([]byte(input))
	if err != nil {
		t.Fatalf("valid boundary manifest rejected: %v", err)
	}

	result, err := Search(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != NoCounterexample || result.Evaluated != 2 || result.SpaceSize != "2" {
		t.Fatalf("unexpected exhaustive search result: status=%q evaluated=%d space_size=%q", result.Status, result.Evaluated, result.SpaceSize)
	}
	if len(result.Witness) != 0 {
		t.Fatalf("all assertions passed but a witness was returned: %#v", result.Witness)
	}

	verification, err := Verify(manifest, result)
	if err != nil || !verification.Verified {
		t.Fatalf("valid exhaustive result did not verify: verification=%#v err=%v", verification, err)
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

func TestDecodeResultRoundTripsIncompleteWithWitness(t *testing.T) {
	manifest := Manifest{
		Version:   1,
		Claim:     "x is non-negative",
		Variables: []Variable{{Name: "x", Values: []int64{1, -1, -3, 0}}},
		Assertion: Expr{Op: "gte", Args: []Expr{variable("x"), constant(0)}},
		Budget:    1,
	}
	result, err := Search(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != SearchIncomplete || result.Witness["x"] != -3 {
		t.Fatalf("expected incomplete result with partial witness, got %#v", result)
	}

	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeResult(encoded)
	if err != nil {
		t.Fatalf("incomplete result rejected: %v", err)
	}
	if decoded.Status != SearchIncomplete || decoded.Witness["x"] != -3 || decoded.Evaluated != 1 {
		t.Fatalf("round-trip changed the incomplete witness: %#v", decoded)
	}
	reencoded, err := json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if string(reencoded) != string(encoded) {
		t.Fatalf("round-trip changed JSON: before=%s after=%s", encoded, reencoded)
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
