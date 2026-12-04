package tianwen

import (
	"errors"
	"testing"
	"time"
)

// TestCheckSentinels pins the foundation error sentinels.
func TestCheckSentinels(t *testing.T) {
	if err := CheckSupportedTime(time.Date(1899, 12, 31, 23, 0, 0, 0, time.UTC)); !errors.Is(err, ErrUnsupportedTime) {
		t.Fatalf("1899: err = %v, want ErrUnsupportedTime", err)
	}
	if err := CheckLongitude(180.5); !errors.Is(err, ErrInvalidLongitude) {
		t.Fatalf("180.5: err = %v, want ErrInvalidLongitude", err)
	}
	if err := CheckLongitude(-180); err != nil {
		t.Fatalf("-180: err = %v, want nil", err)
	}
	if err := NewDate(2023, 2, 30).Validate(); !errors.Is(err, ErrInvalidDate) {
		t.Fatalf("2023-02-30: err = %v, want ErrInvalidDate", err)
	}
}
