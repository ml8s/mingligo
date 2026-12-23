package qimen

import (
	"reflect"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
)

func TestQimenChartViewUsesRegisteredSubjects(t *testing.T) {
	method, err := ResolveMethodWithOptions("", "", "", "", "", "", "")
	if err != nil {
		t.Fatalf("ResolveMethodWithOptions: %v", err)
	}
	chart, err := ComputeChartWithMethod(
		time.Date(2026, 6, 28, 12, 0, 0, 0, time.FixedZone("CST", 8*3600)), 116.4, method,
	)
	if err != nil {
		t.Fatalf("ComputeChartWithMethod: %v", err)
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
		"qimen.method_catalog", "qimen.ju_shu", "qimen.zhi_run",
		"qimen.quarter_method", "qimen.gan_interaction",
		"qimen.men_interaction", "qimen.xing_interaction",
		"qimen.gong_facts", "qimen.patterns_contract",
	}
	if !reflect.DeepEqual(subjects, want) {
		t.Fatalf("subjects=%v, want %v", subjects, want)
	}
	if _, err := evidence.SubjectKeysForOutput(evidence.SubjectOutputQimenChart); err != nil {
		t.Fatalf("registry output: %v", err)
	}
}
