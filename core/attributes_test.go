package core

import (
	"reflect"
	"testing"
)

// Regression for https://github.com/TheManticoreProject/ldapwordlistharvester/issues/1
// Old Extract* helpers indexed values[0] in the len(values)==0 branch and panicked.
func TestWordsFromAttributeValues_EmptyDoesNotPanic(t *testing.T) {
	cases := []struct {
		name   string
		values []string
		want   []string
	}{
		{name: "nil", values: nil, want: nil},
		{name: "empty", values: []string{}, want: nil},
		{name: "blank only", values: []string{""}, want: []string{}},
		{name: "single", values: []string{"Alpha"}, want: []string{"Alpha"}},
		{name: "spaced", values: []string{"hello world"}, want: []string{"hello", "world"}},
		{name: "multi", values: []string{"a b", "c"}, want: []string{"a", "b", "c"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := wordsFromAttributeValues(tc.values)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("wordsFromAttributeValues(%#v) = %#v, want %#v", tc.values, got, tc.want)
			}
		})
	}
}

// Mirrors the pre-fix panic path from ExtractNamesOfAllObjects / ExtractTrustedDomains
// so a revert to values[0] without a length check fails this test.
func TestLegacyEmptyAttributeIndexPanics(t *testing.T) {
	values := []string{}
	panicked := false
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		// Intentionally unsafe — documents the #1 failure mode.
		_ = values[0]
	}()
	if !panicked {
		t.Fatal("expected indexing empty slice to panic (documents issue #1)")
	}
	// Safe path must not panic and must yield nothing.
	if got := wordsFromAttributeValues(values); got != nil {
		t.Fatalf("safe path returned %#v, want nil", got)
	}
}
