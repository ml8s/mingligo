package liuyao

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/evidence/evidencetest"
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
	subjects := evidencetest.Subjects(view.Evidence)
	want := []string{
		"liuyao.casting_contract", "liuyao.palace_and_world", "liuyao.najia",
		"liuyao.zhou_yi_text", "liuyao.tomb_school",
		"liuyao.timing_candidates", "liuyao.yong_shen_selection",
	}
	evidencetest.RequireSubjects(t, subjects, want)
	evidencetest.RequireRegistrySubjects(
		t, evidence.SubjectOutputLiuyaoChart, subjects,
	)
}
