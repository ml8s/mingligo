package ziwei

import (
	"reflect"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/ganzhi"
)

func TestZiweiChartViewUsesRegisteredSubjects(t *testing.T) {
	chart, err := ComputeChart(
		time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600)), 116.4, ganzhi.Male,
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
		"ziwei.natal_placement", "ziwei.si_hua", "ziwei.ziwei_start",
		"ziwei.lu_cun", "ziwei.tian_kui_tian_yue", "ziwei.tian_ma",
		"ziwei.main_brightness", "ziwei.minor_brightness",
		"ziwei.xiaoxian_start", "ziwei.da_xian_direction",
		"ziwei.ming_shen_zhu", "ziwei.zhou_yi_borrowing",
	}
	if !reflect.DeepEqual(subjects, want) {
		t.Fatalf("subjects=%v, want %v", subjects, want)
	}
	if _, err := evidence.SubjectKeysForOutput(evidence.SubjectOutputZiweiChart); err != nil {
		t.Fatalf("registry output: %v", err)
	}
}
