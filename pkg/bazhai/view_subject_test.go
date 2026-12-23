package bazhai

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/evidence/evidencetest"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/luoshu"
)

func TestBazhaiViewsUseRegisteredSubjects(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	chart, err := ComputeChart(
		time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600)), ganzhi.Male,
	)
	if err != nil {
		t.Fatalf("ComputeChart: %v", err)
	}
	chartView, err := chart.View()
	if err != nil {
		t.Fatalf("chart View: %v", err)
	}
	chartSubjects := evidencetest.Subjects(chartView.Evidence)
	evidencetest.RequireSubjects(t, chartSubjects, []string{
		"bazhai.ming_gua", "bazhai.direction_groups", "bazhai.year_stars",
	})
	evidencetest.RequireRegistrySubjects(
		t, evidence.SubjectOutputBazhaiChart, chartSubjects,
	)

	layout, err := ComputeLayout(
		luoshu.TrigramQian, luoshu.TrigramKun, luoshu.TrigramGen, luoshu.TrigramXun,
	)
	if err != nil {
		t.Fatalf("ComputeLayout: %v", err)
	}
	layoutView, err := layout.View()
	if err != nil {
		t.Fatalf("layout View: %v", err)
	}
	layoutSubjects := evidencetest.Subjects(layoutView.Evidence)
	evidencetest.RequireSubjects(t, layoutSubjects, []string{
		"bazhai.layout.dong_xi_si_ming",
		"bazhai.layout.direction_groups",
		"bazhai.layout.door",
		"bazhai.layout.master",
		"bazhai.layout.stove",
	})
	evidencetest.RequireRegistrySubjects(
		t, evidence.SubjectOutputBazhaiLayout, layoutSubjects,
	)
}
