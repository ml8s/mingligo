package huangli

import (
	"testing"

	foundevidence "github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/evidence/evidencetest"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

func TestHuangliDayViewUsesRegisteredSubjects(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	day, err := QueryDate(tianwen.NewDate(2026, 6, 28), "wedding")
	if err != nil {
		t.Fatalf("QueryDate: %v", err)
	}
	view, err := day.View()
	if err != nil {
		t.Fatalf("View: %v", err)
	}
	subjects := evidencetest.Subjects(view.Evidence)
	want := []string{
		"huangli.jianchu", "huangli.huangdao", "huangli.xi_shen",
		"huangli.cai_shen", "huangli.fu_shen", "huangli.peng_zu",
		"huangli.mansions", "huangli.shi_chen",
	}
	evidencetest.RequireSubjects(t, subjects, want)
	evidencetest.RequireRegistrySubjects(
		t, foundevidence.SubjectOutputHuangliDays, subjects,
	)
}
