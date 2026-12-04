package qimen

import (
	"testing"
	"time"
)

func TestJinhanSpiritSymbols(t *testing.T) {
	names := []string{"地钥", "六贼", "五符", "天曹", "地符", "风伯", "雷公", "雨师", "风云", "唐符", "国印", "天关"}
	keys := []string{"diyao", "liuze", "wufu", "tiancao", "difu", "fengbo", "leigong", "yushi", "fengyun", "tangfu", "guoyin", "tianguan"}
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	for i, name := range names {
		spirit := JinhanSpirit(i + 1)
		if got := decodeJinhanSpirit(spirit); got != name {
			t.Errorf("decodeJinhanSpirit(%d) = %q, want %q", spirit, got, name)
		}
		if got := decodeJinhanSpiritKey(spirit); got != keys[i] {
			t.Errorf("decodeJinhanSpiritKey(%d) = %q, want %q", spirit, got, keys[i])
		}
		parsed, err := encodeJinhanSpirit(name)
		if err != nil || parsed != spirit {
			t.Errorf("encodeJinhanSpirit(%q) = %d, %v; want %d", name, parsed, err, spirit)
		}
	}
}

func TestJinhanDaySpiritsCarrySymbol(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	chart, err := ComputeJinhanChart(time.Date(2024, 6, 29, 12, 0, 0, 0, time.UTC), 116.4)
	if err != nil {
		t.Fatal(err)
	}
	for i, day := range chart.Board.DaySpirits {
		if day.ShenSymbol == 0 {
			t.Errorf("day spirit %d lacks shen_symbol", i)
		}
		parsed, err := encodeJinhanSpirit(day.Shen)
		if err != nil || parsed != day.ShenSymbol {
			t.Errorf("day spirit %d: shen=%q symbol=%v mismatch (%v)", i, day.Shen, day.ShenSymbol, err)
		}
	}
}
