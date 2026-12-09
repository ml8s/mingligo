package liuyao

import (
	"errors"
	"testing"
	"time"
)

func TestComputeChart_RejectsInvalidDirectInput(t *testing.T) {
	standard := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		yongShen YongShen
		yaos     [6]int
		want     string
	}{
		{name: "invalid yongshen", yongShen: YongShen(-1), yaos: [6]int{7, 8, 7, 8, 7, 8}, want: "yongshen -1"},
		{name: "invalid yao", yongShen: YongShiYao, yaos: [6]int{7, 8, 5, 8, 7, 8}, want: "yao 3 value 5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chart, err := ComputeChart(standard, 116.4, tt.yongShen, tt.yaos)
			if !errors.Is(err, ErrInvalidChart) || chart.Name != "" {
				t.Fatalf("chart=%+v err=%v, want ErrInvalidChart", chart, err)
			}
			if err == nil || !contains(err.Error(), tt.want) {
				t.Fatalf("err=%v, want containing %q", err, tt.want)
			}
		})
	}
}

func contains(s, want string) bool {
	return len(s) >= len(want) && (s == want || len(want) == 0 || indexOf(s, want) >= 0)
}

func indexOf(s, want string) int {
	for i := 0; i+len(want) <= len(s); i++ {
		if s[i:i+len(want)] == want {
			return i
		}
	}
	return -1
}
