package fr_postal_letter_limits_test

import (
	"os"
	"reflect"
	"testing"

	"origen/internal/origen"
)

func TestFrenchMetropolitanPostalLetterLimits(t *testing.T) {
	manifestBytes, err := os.ReadFile("manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := origen.DecodeManifest(manifestBytes)
	if err != nil {
		t.Fatalf("decode manifest: %v", err)
	}

	result, err := origen.Search(manifest)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if result.Status != origen.CounterexampleFound {
		t.Fatalf("status = %q, want %q", result.Status, origen.CounterexampleFound)
	}
	if result.Evaluated != 2 || result.SpaceSize != "2" {
		t.Fatalf("search was not exhaustive: evaluated=%d space_size=%q", result.Evaluated, result.SpaceSize)
	}
	if result.Witness["length_cm"] != 60 || result.Witness["width_cm"] != 38 ||
		result.Witness["thickness_cm"] != 3 || result.Witness["weight_g"] != 2000 {
		t.Fatalf("witness = %#v, want length=60 width=38 thickness=3 weight=2000", result.Witness)
	}

	expectedBytes, err := os.ReadFile("expected-result.json")
	if err != nil {
		t.Fatal(err)
	}
	expected, err := origen.DecodeResult(expectedBytes)
	if err != nil {
		t.Fatalf("decode expected result: %v", err)
	}
	if !reflect.DeepEqual(result, expected) {
		t.Fatalf("result differs from expected result:\nactual:   %#v\nexpected: %#v", result, expected)
	}

	verification, err := origen.Verify(manifest, expected)
	if err != nil {
		t.Fatalf("verify expected result: %v", err)
	}
	if !verification.Verified || verification.Status != origen.CounterexampleFound || verification.Evaluated != 2 {
		t.Fatalf("unexpected verification: %#v", verification)
	}
}
