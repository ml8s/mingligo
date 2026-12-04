package liuyao

import (
	"errors"
	"testing"
)

// TestCastingErrorContract pins ErrInvalidCasting on every casting entry.
func TestCastingErrorContract(t *testing.T) {
	if _, err := NewCoinsCasting(make([][]CoinFace, 5)); !errors.Is(err, ErrInvalidCasting) {
		t.Fatalf("NewCoinsCasting rounds=5: err = %v, want ErrInvalidCasting", err)
	}
	if _, err := NewValuesCasting([6]int{1, 7, 8, 8, 8, 8}); !errors.Is(err, ErrInvalidCasting) {
		t.Fatalf("NewValuesCasting yao=1: err = %v, want ErrInvalidCasting", err)
	}
}
