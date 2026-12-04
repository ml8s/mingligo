package qimen

import (
	"errors"
	"testing"
)

// TestResolveMethodErrorContract pins ErrUnknownMethod on unknown catalog
// inputs at the public resolution boundary.
func TestResolveMethodErrorContract(t *testing.T) {
	if _, err := ResolveMethodWithOptions("bad_scope", "zhuanpan", "", "", "", "", ""); !errors.Is(err, ErrUnknownMethod) {
		t.Fatalf("unknown scope: err = %v, want ErrUnknownMethod", err)
	}
	if _, err := ResolveMethodWithOptions("hour", "bad_school", "", "", "", "", ""); !errors.Is(err, ErrUnknownMethod) {
		t.Fatalf("unknown school: err = %v, want ErrUnknownMethod", err)
	}
}
