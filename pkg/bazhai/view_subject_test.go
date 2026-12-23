package bazhai

import (
	"reflect"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/luoshu"
)

func subjectSet(items []evidence.SubjectEvidence) []string {
	seen := make(map[string]bool, len(items))
	subjects := make([]string, 0, len(items))
	for _, item := range items {
		if !seen[item.Subject] {
			subjects = append(subjects, item.Subject)
			seen[item.Subject] = true
		}
	}
	return subjects
}

func requireSubjects(t *testing.T, got []string, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("subjects=%v, want %v", got, want)
	}
}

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
	requireSubjects(t, subjectSet(chartView.Evidence), []string{
		"bazhai.ming_gua", "bazhai.direction_groups", "bazhai.year_stars",
	})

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
	requireSubjects(t, subjectSet(layoutView.Evidence), []string{
		"bazhai.layout.dong_xi_si_ming",
		"bazhai.layout.direction_groups",
		"bazhai.layout.door",
		"bazhai.layout.master",
		"bazhai.layout.stove",
	})
}
