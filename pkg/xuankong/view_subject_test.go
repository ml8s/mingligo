package xuankong

import (
	"reflect"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
)

func TestXuankongViewsUseRegisteredSubjects(t *testing.T) {
	chart, err := ComputeChart(
		time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600)), 0, 12,
	)
	if err != nil {
		t.Fatalf("ComputeChart: %v", err)
	}
	chartView, err := chart.View()
	if err != nil {
		t.Fatalf("chart View: %v", err)
	}
	seen := map[string]bool{}
	subjects := make([]string, 0, len(chartView.Evidence))
	for _, item := range chartView.Evidence {
		if !seen[item.Subject] {
			subjects = append(subjects, item.Subject)
			seen[item.Subject] = true
		}
	}
	want := []string{
		"xuankong.lower_plate_forward", "xuankong.four_situations",
		"xuankong.fu_yin_fan_yin", "xuankong.star_combinations",
		"xuankong.shou_shan_chu_sha",
	}
	if !reflect.DeepEqual(subjects, want) {
		t.Fatalf("chart subjects=%v, want %v", subjects, want)
	}

	years, err := ComputeLiuNianSeries(
		time.Date(2026, 6, 28, 12, 0, 0, 0, time.FixedZone("CST", 8*3600)),
		time.FixedZone("CST", 8*3600), nil, 1,
	)
	if err != nil {
		t.Fatalf("ComputeLiuNianSeries: %v", err)
	}
	if len(years) != 1 || len(years[0].Evidence) != 1 ||
		years[0].Evidence[0].Subject != "fengshui.annual_purple_white" {
		t.Fatalf("year evidence=%+v, want fengshui.annual_purple_white", years[0].Evidence)
	}
	if _, err := evidence.SubjectKeysForOutput(evidence.SubjectOutputXuankongYear); err != nil {
		t.Fatalf("registry output: %v", err)
	}
}
