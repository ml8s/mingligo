package xuankong

import (
	"errors"
	"testing"

	"github.com/ml8s/mingligo/pkg/tianwen"
	"time"
)

func TestComputeChartAtUsesLichunYear(t *testing.T) {
	cst := time.FixedZone("CST", 8*3600)

	// 2024 立春 is 2024-02-04. Before it, 2023 is still 八运.

	before := time.Date(2024, 1, 15, 12, 0, 0, 0, cst)
	chart, err := ComputeChart(before, 2, 14)
	if err != nil {
		t.Fatal(err)
	}
	if chart.Yun.Year != 2023 || chart.Yun.YunNumber != 8 {
		t.Fatalf("before 立春 = year %d yun %d, want 2023 / 八运", chart.Yun.Year, chart.Yun.YunNumber)
	}

	after := time.Date(2024, 2, 5, 12, 0, 0, 0, cst)
	chart, err = ComputeChart(after, 2, 14)
	if err != nil {
		t.Fatal(err)
	}
	if chart.Yun.Year != 2024 || chart.Yun.YunNumber != 9 {
		t.Fatalf("after 立春 = year %d yun %d, want 2024 / 九运", chart.Yun.Year, chart.Yun.YunNumber)
	}
}

func TestComputeLiuNianRejectsIncompleteChart(t *testing.T) {
	_, err := computeLiuNianForYear(2024, &Chart{})
	if !errors.Is(err, ErrInvalidChart) {
		t.Fatalf("err=%v, want ErrInvalidChart", err)
	}
}

func TestComputeLiuNianAtStandardUsesLichunYear(t *testing.T) {
	cst := time.FixedZone("CST", 8*3600)
	before := time.Date(2024, 1, 15, 12, 0, 0, 0, cst)
	ly, err := tianwen.LichunYearFromInstant(before)
	if err != nil {
		t.Fatal(err)
	}
	result, err := computeLiuNianForYear(ly.Year, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Year != 2023 {
		t.Fatalf("before 立春 year = %d, want 2023", result.Year)
	}
}
