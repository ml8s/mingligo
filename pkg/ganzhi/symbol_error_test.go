package ganzhi

import (
	"errors"
	"testing"
)

// TestEncodeUnknownSymbolSentinel pins the decode-failure sentinel for every
// closed symbol family so adapters can classify client input errors.
func TestEncodeUnknownSymbolSentinel(t *testing.T) {
	if _, err := EncodeGan("无效"); !errors.Is(err, ErrUnknownSymbol) {
		t.Fatalf("EncodeGan: err = %v, want ErrUnknownSymbol", err)
	}
	if _, err := EncodeZhi("无效"); !errors.Is(err, ErrUnknownSymbol) {
		t.Fatalf("EncodeZhi: err = %v, want ErrUnknownSymbol", err)
	}
	if _, err := EncodeWuxing("无效"); !errors.Is(err, ErrUnknownSymbol) {
		t.Fatalf("EncodeWuxing: err = %v, want ErrUnknownSymbol", err)
	}
	if _, err := EncodeGender("无效"); !errors.Is(err, ErrUnknownSymbol) {
		t.Fatalf("EncodeGender: err = %v, want ErrUnknownSymbol", err)
	}
}
