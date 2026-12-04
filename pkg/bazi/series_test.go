package bazi

import (
	"testing"
	"time"
)

func baziSeriesAt(t *testing.T) (time.Time, *time.Location) {
	t.Helper()
	at, err := time.Parse(time.RFC3339, "2024-06-15T12:00:00+08:00")
	if err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	return at, loc
}

func TestBaziSeriesCapabilitiesReturnRequestedCounts(t *testing.T) {
	core := flowP1Core(t)
	at, loc := baziSeriesAt(t)

	tests := []struct {
		name  string
		count int
	}{
		{name: "one", count: 1},
		{name: "three", count: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			liunian, err := ComputeLiuNianSeries(core, at, loc, tt.count)
			if err != nil {
				t.Fatalf("liunian: %v", err)
			}
			if len(liunian) != tt.count {
				t.Fatalf("liunian count=%d want=%d", len(liunian), tt.count)
			}
			liuyue, err := ComputeLiuYueSeries(core, at, loc, tt.count)
			if err != nil {
				t.Fatalf("liuyue: %v", err)
			}
			if len(liuyue) != tt.count {
				t.Fatalf("liuyue count=%d want=%d", len(liuyue), tt.count)
			}
			liuri, err := ComputeLiuRiSeries(core, at, loc, 116.4, tt.count)
			if err != nil {
				t.Fatalf("liuri: %v", err)
			}
			if len(liuri) != tt.count {
				t.Fatalf("liuri count=%d want=%d", len(liuri), tt.count)
			}
			liushi, err := ComputeLiuShiSeries(core, at, loc, 116.4, tt.count)
			if err != nil {
				t.Fatalf("liushi: %v", err)
			}
			if len(liushi) != tt.count {
				t.Fatalf("liushi count=%d want=%d", len(liushi), tt.count)
			}
			xiaoyun, err := ComputeXiaoYunSeries(core, tt.count)
			if err != nil {
				t.Fatalf("xiaoyun: %v", err)
			}
			if len(xiaoyun) != 2 {
				t.Fatalf("xiaoyun schools=%d want=2", len(xiaoyun))
			}
		})
	}
}

func TestBaziSeriesRejectsInvalidCounts(t *testing.T) {
	core := flowP1Core(t)
	at, loc := baziSeriesAt(t)
	for _, count := range []int{0, -1, MaxSeriesCount + 1} {
		if _, err := ComputeLiuNianSeries(core, at, loc, count); err == nil {
			t.Fatalf("liunian count=%d accepted", count)
		}
		if _, err := ComputeLiuYueSeries(core, at, loc, count); err == nil {
			t.Fatalf("liuyue count=%d accepted", count)
		}
		if _, err := ComputeLiuRiSeries(core, at, loc, 116.4, count); err == nil {
			t.Fatalf("liuri count=%d accepted", count)
		}
		if _, err := ComputeLiuShiSeries(core, at, loc, 116.4, count); err == nil {
			t.Fatalf("liushi count=%d accepted", count)
		}
		if _, err := ComputeXiaoYunSeries(core, count); err == nil {
			t.Fatalf("xiaoyun count=%d accepted", count)
		}
	}
}

func TestBaziSeriesViewsCarryBoundaryFacts(t *testing.T) {
	core := flowP1Core(t)
	at, loc := baziSeriesAt(t)
	shiItems, err := ComputeLiuShiSeries(core, at, loc, 116.4, 1)
	if err != nil {
		t.Fatal(err)
	}
	view := shiItems[0].View()
	if view.JieXian.ShiChen == nil {
		t.Fatal("liushi boundary missing")
	}
	if view.JieXian.ShiChen.Shichen == 0 {
		t.Fatal("liushi shichen missing")
	}
}
