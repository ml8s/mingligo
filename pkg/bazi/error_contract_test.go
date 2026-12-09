package bazi

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// TestComputeChartErrorContract pins the sentinel classes on the bazi entry:
// out-of-range time and longitude are client input errors, not panics.
func TestComputeChartErrorContract(t *testing.T) {
	valid := time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600))

	if _, err := ComputeChart(time.Date(1899, 1, 1, 0, 0, 0, 0, time.UTC), 116.4, ganzhi.Male); !errors.Is(err, tianwen.ErrUnsupportedTime) {
		t.Fatalf("early instant: err = %v, want ErrUnsupportedTime", err)
	}
	if _, err := ComputeChart(valid, 999, ganzhi.Male); !errors.Is(err, tianwen.ErrInvalidLongitude) {
		t.Fatalf("longitude 999: err = %v, want ErrInvalidLongitude", err)
	}
	if _, err := ComputeChart(valid, math.NaN(), ganzhi.Male); !errors.Is(err, tianwen.ErrInvalidLongitude) {
		t.Fatalf("longitude NaN: err = %v, want ErrInvalidLongitude", err)
	}
	if _, err := ComputeChart(valid, 116.4, ""); !errors.Is(err, ganzhi.ErrUnknownSymbol) {
		t.Fatalf("empty gender: err = %v, want ErrUnknownSymbol", err)
	}
	if _, err := ComputeCore(valid, -999, ganzhi.Female); !errors.Is(err, tianwen.ErrInvalidLongitude) {
		t.Fatalf("ComputeCore longitude -999: err = %v, want ErrInvalidLongitude", err)
	}
}
