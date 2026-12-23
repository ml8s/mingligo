package qimen

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/evidence/evidencetest"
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
	subjects := evidencetest.Subjects(view.Evidence)
	want := []string{
		"qimen.method_catalog", "qimen.ju_shu", "qimen.zhi_run",
		"qimen.quarter_method", "qimen.gan_interaction",
		"qimen.men_interaction", "qimen.xing_interaction",
		"qimen.gong_facts", "qimen.patterns_contract",
	}
	evidencetest.RequireSubjects(t, subjects, want)
	evidencetest.RequireRegistrySubjects(
		t, evidence.SubjectOutputQimenChart, subjects,
	)
}
