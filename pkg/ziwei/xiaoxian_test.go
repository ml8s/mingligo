package ziwei

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// 文本帧身份与格式契约：StandardTime 必须是 RFC3339 选择器时间，
// 不是农历年初日期。
func TestXiaoXianSeries_StandardTimeIsSelectorRFC3339(t *testing.T) {
	ctx, _ := xiaoxianFixture(t, 2000, 7, 17, 2, ganzhi.Female)
	standard := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	items, err := ComputeXiaoXianSeries(ctx, standard, time.UTC, 1)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := time.Parse(time.RFC3339Nano, items[0].NianJie.StandardTime)
	if err != nil {
		t.Fatalf("standard_time %q is not RFC3339: %v", items[0].NianJie.StandardTime, err)
	}
	if !parsed.Equal(standard) {
		t.Fatalf("standard_time = %v, want the selector instant %v", parsed, standard)
	}
}

// 选择器早于出生年：虚岁无定义，必须报错而非输出 0/-1 岁。
func TestXiaoXianSeries_RejectsPreBirthSelector(t *testing.T) {
	ctx, _ := xiaoxianFixture(t, 2000, 7, 17, 2, ganzhi.Female)
	standard := time.Date(1990, 6, 15, 12, 0, 0, 0, time.UTC)
	if _, err := ComputeXiaoXianSeries(ctx, standard, time.UTC, 1); err == nil {
		t.Fatal("pre-birth selector must fail")
	}
}
