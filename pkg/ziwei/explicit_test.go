package ziwei

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

func TestComputeChartAtNormalizesOffset(t *testing.T) {
	atZ, err := time.Parse(time.RFC3339Nano, "1990-05-20T04:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	atOffset, err := time.Parse(time.RFC3339Nano, "1990-05-20T12:00:00+08:00")
	if err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}

	canonical, err := ComputeChart(tianwen.StandardLocalTime(atZ, loc), 116.407526, ganzhi.Male)
	if err != nil {
		t.Fatalf("canonical chart: %v", err)
	}
	offset, err := ComputeChart(tianwen.StandardLocalTime(atOffset, loc), 116.407526, ganzhi.Male)
	if err != nil {
		t.Fatalf("offset chart: %v", err)
	}

	if !reflect.DeepEqual(canonical, offset) {
		t.Fatal("offset serialization changed ziwei chart")
	}
}

func TestComputeChartRejectsUnknownGender(t *testing.T) {
	at := time.Date(1990, 5, 20, 4, 0, 0, 0, time.UTC)
	chart, err := ComputeChart(at, 116.407526, "")
	if chart.NianGan != 0 || !errors.Is(err, ganzhi.ErrUnknownSymbol) {
		t.Fatalf("chart=%+v err=%v, want ErrUnknownSymbol", chart, err)
	}
}
