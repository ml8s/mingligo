package huangli

import (
	"reflect"
	"testing"

	foundevidence "github.com/ml8s/mingligo/pkg/evidence"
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
	seen := map[string]bool{}
	subjects := make([]string, 0, len(view.Evidence))
	for _, item := range view.Evidence {
		if !seen[item.Subject] {
			subjects = append(subjects, item.Subject)
			seen[item.Subject] = true
		}
	}
	want := []string{
		"huangli.jianchu", "huangli.huangdao", "huangli.xi_shen",
		"huangli.cai_shen", "huangli.fu_shen", "huangli.peng_zu",
		"huangli.mansions", "huangli.shi_chen",
	}
	if !reflect.DeepEqual(subjects, want) {
		t.Fatalf("subjects=%v, want %v", subjects, want)
	}
	if _, err := foundevidence.SubjectKeysForOutput(foundevidence.SubjectOutputHuangliDays); err != nil {
		t.Fatalf("registry output: %v", err)
	}
}
