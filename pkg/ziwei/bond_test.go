package ziwei

import (
	"fmt"
	"testing"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

func TestBond_SixPalacePairs(t *testing.T) {
	cases := []struct {
		a, b   string
		at, bt int
		ag, bg string
	}{
		{"2000-7-17", "2000-7-17", 2, 2, "女", "女"},
		{"1984-1-1", "1984-1-1", 5, 5, "男", "男"},
		{"2000-7-17", "1983-11-29", 2, 5, "女", "男"},
		{"1981-4-23", "1993-2-26", 1, 0, "女", "男"},
		{"1994-6-25", "1997-5-8", 11, 2, "男", "女"},
		{"1968-6-15", "1995-3-15", 5, 0, "女", "女"},
	}
	for i, tc := range cases {
		t.Run(fmt.Sprintf("%02d", i+1), func(t *testing.T) {
			ca := chartFrom(t, tc.a, tc.at, tc.ag)
			cb := chartFrom(t, tc.b, tc.bt, tc.bg)
			bd := mustComputeBond(t, ca.BondSideFacts(), cb.BondSideFacts())

			pairs := [6]BondPalacePair{
				bd.MingGong, bd.FuQiGong, bd.ZiNvGong,
				bd.CaiBoGong, bd.FuDeGong, bd.GuanLuGong,
			}
			for j, ref := range pairs {
				if ref.A.Label == "" || ref.B.Label == "" {
					t.Fatalf("pair %d: incomplete label: %+v", j, ref)
				}
				if ref.A.Zhi == "" || ref.B.Zhi == "" {
					t.Fatalf("pair %d: incomplete zhi: %+v", j, ref)
				}
				if ref.Relation == "" {
					t.Fatalf("pair %d: missing relation: %+v", j, ref)
				}
				if ref.Status == "" {
					t.Fatalf("pair %d: missing status: %+v", j, ref)
				}
			}
			if len(bd.CrossSiHua) != 8 {
				t.Fatalf("cross sihua count = %d, want 8", len(bd.CrossSiHua))
			}
			for _, cs := range bd.CrossSiHua {
				if cs.From != "a" && cs.From != "b" {
					t.Fatalf("invalid cross-sihua source: %q", cs.From)
				}
				if cs.Hua == "" || cs.Star == "" {
					t.Fatalf("incomplete cross sihua: %+v", cs)
				}
			}
		})
	}
}

func mustComputeBond(t *testing.T, a, b BondSideFacts) Bond {
	t.Helper()
	bond, err := ComputeBond(a, b)
	if err != nil {
		t.Fatalf("ComputeBond: %v", err)
	}
	return bond
}

func TestBond_EmptySpousePalaceStatus(t *testing.T) {
	// Fixture selected so that at least one side's spouse palace has no
	// major star.
	ca := chartFrom(t, "1994-6-25", 11, "男")
	cb := chartFrom(t, "1997-5-8", 2, "女")
	bd := mustComputeBond(t, ca.BondSideFacts(), cb.BondSideFacts())
	if bd.FuQiGong.A.MajorState != string(majorStarNone) &&
		bd.FuQiGong.B.MajorState != string(majorStarNone) {
		t.Fatalf("fixture expected at least one empty spouse palace: %+v", bd.FuQiGong)
	}
	if bd.FuQiGong.Status == "" {
		t.Fatal("empty spouse status missing")
	}
}

func TestBond_PalaceRelationSameZhi(t *testing.T) {
	// Same birth data → all six palaces must be 同宫.
	ca := chartFrom(t, "2000-7-17", 2, "女")
	bd := mustComputeBond(t, ca.BondSideFacts(), ca.BondSideFacts())
	for _, ref := range [6]BondPalacePair{
		bd.MingGong, bd.FuQiGong, bd.ZiNvGong,
		bd.CaiBoGong, bd.FuDeGong, bd.GuanLuGong,
	} {
		if ref.Relation != BondSameGong {
			t.Fatalf("same chart relation = %q, want 同宫", ref.Relation)
		}
	}
}

func TestBond_CrossSiHuaDirectional(t *testing.T) {
	ca := chartFrom(t, "2000-7-17", 2, "女")
	cb := chartFrom(t, "1983-11-29", 5, "男")
	bd := mustComputeBond(t, ca.BondSideFacts(), cb.BondSideFacts())
	var fromA, fromB int
	for _, cs := range bd.CrossSiHua {
		switch cs.From {
		case "a":
			fromA++
		case "b":
			fromB++
		}
		if cs.ToLabel == "" {
			t.Fatalf("cross sihua missing target palace: %+v", cs)
		}
	}
	if fromA != 4 || fromB != 4 {
		t.Fatalf("cross sihua counts: fromA=%d fromB=%d, want 4+4", fromA, fromB)
	}
}

func TestBond_StarFactsCarryBrightnessAndSiHua(t *testing.T) {
	ca := chartFrom(t, "2000-7-17", 2, "女")
	cb := chartFrom(t, "1983-11-29", 5, "男")
	bd := mustComputeBond(t, ca.BondSideFacts(), cb.BondSideFacts())
	var foundBrightness, foundSiHua bool
	for _, pair := range [6]BondPalacePair{
		bd.MingGong, bd.FuQiGong, bd.ZiNvGong,
		bd.CaiBoGong, bd.FuDeGong, bd.GuanLuGong,
	} {
		for _, side := range []BondPalace{pair.A, pair.B} {
			for _, s := range side.Stars {
				if s.IsMajor && s.Brightness != "" {
					foundBrightness = true
				}
				if s.SiHua != "" {
					foundSiHua = true
				}
			}
		}
	}
	if !foundBrightness {
		t.Fatal("no star carried brightness")
	}
	if !foundSiHua {
		t.Fatal("no star carried sihua")
	}
}

func chartFrom(t *testing.T, lunar string, ti int, gender string) Chart {
	t.Helper()
	var y, m, d int
	_, _ = fmt.Sscanf(lunar, "%d-%d-%d", &y, &m, &d)
	sz := ti + 1
	if ti == 12 {
		sz = 1
		d++
	}
	g := ganzhi.Female
	if gender == "男" {
		g = ganzhi.Male
	}
	chart := computeChartFromLunarTime(tianwen.LunarTime{Year: y, Month: m, Day: d, Shichen: ganzhi.Zhi(sz)}, g)
	return chart
}

// 亮度零值是庙（Miao=0）：未计算亮度的辅星不得伪造亮度文本。
// 真实亮度只出现在主星和文昌/文曲（其 BrightnessGroup 非空）。
func TestBond_MinorStarsWithoutComputedBrightnessHaveNoLiDu(t *testing.T) {
	ca := chartFrom(t, "2000-7-17", 2, "女")
	cb := chartFrom(t, "1983-11-29", 5, "男")
	bd := mustComputeBond(t, ca.BondSideFacts(), cb.BondSideFacts())
	for _, pair := range []BondPalacePair{
		bd.MingGong, bd.FuQiGong, bd.ZiNvGong,
		bd.CaiBoGong, bd.FuDeGong, bd.GuanLuGong,
	} {
		for side, palace := range map[string]BondPalace{"a": pair.A, "b": pair.B} {
			for _, s := range palace.Stars {
				if !s.IsMajor && s.Name != "文昌" && s.Name != "文曲" && s.Brightness != "" {
					t.Errorf("%s(%s) %s %s: 辅星 %s 伪造亮度 %q", pair.A.Label, pair.A.Zhi, side, palace.Label, s.Name, s.Brightness)
				}
				if s.IsMajor && s.Brightness == "" {
					t.Errorf("%s(%s) %s %s: 主星 %s 缺少亮度", pair.A.Label, pair.A.Zhi, side, palace.Label, s.Name)
				}
			}
		}
	}
}
