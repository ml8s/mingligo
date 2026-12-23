package liuyao

import (
	"reflect"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
)

func TestLiuyaoChartViewUsesRegisteredSubjects(t *testing.T) {
	chart, err := ComputeChart(
		time.Date(2026, 6, 28, 12, 0, 0, 0, time.FixedZone("CST", 8*3600)), 116.4,
		YongShiYao, [6]int{7, 8, 7, 8, 7, 8},
	)
	if err != nil {
		t.Fatalf("ComputeChart: %v", err)
	}
	view, err := chart.View()
	if err != nil {
		t.Fatalf("View: %v", err)
	}
	seen := map[string]bool{}
	subjects := make([]string, 0, len(view.Evidence))
	for _, item := range view.Evidence {
		if !seen[item.Subject] {
			subjects = append(subjects, item.Subject)
			seen[item.Subject] = true
		}
	}
	want := []string{
		"liuyao.casting_contract", "liuyao.palace_and_world", "liuyao.najia",
		"liuyao.zhou_yi_text", "liuyao.tomb_school",
		"liuyao.timing_candidates", "liuyao.yong_shen_selection",
	}
	if !reflect.DeepEqual(subjects, want) {
		t.Fatalf("subjects=%v, want %v", subjects, want)
	}
	if _, err := evidence.SubjectKeysForOutput(evidence.SubjectOutputLiuyaoChart); err != nil {
		t.Fatalf("registry output: %v", err)
	}
}
