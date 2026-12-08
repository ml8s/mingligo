package bazi

import (
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

func tiaohouConditionChart(pillars [4]string) Chart {
	var chart Chart
	for i, value := range pillars {
		gan, err := ganzhi.EncodeGan(string([]rune(value)[0]))
		if err != nil {
			panic(err)
		}
		zhi, err := ganzhi.EncodeZhi(string([]rune(value)[1]))
		if err != nil {
			panic(err)
		}
		pillar := Pillar{Zhu: ganzhi.Zhu{Gan: gan, Zhi: zhi}}
		switch i {
		case 0:
			chart.Nian = pillar
		case 1:
			chart.Yue = pillar
		case 2:
			chart.Ri = pillar
		case 3:
			chart.Shi = pillar
		}
	}
	return chart
}

func TestTiaoHou_ConditionRulesAreLoaded(t *testing.T) {
	if len(lookupTiaohouConditions) != 29 {
		t.Fatalf("condition keys = %d, want 29", len(lookupTiaohouConditions))
	}
	rules := 0
	for _, items := range lookupTiaohouConditions {
		rules += len(items)
	}
	if rules != 35 {
		t.Fatalf("condition rules = %d, want 35", rules)
	}
}

func TestTiaoHou_ConditionMatches(t *testing.T) {
	tests := []struct {
		name          string
		pillars       [4]string
		wantRule      string
		wantPrimary   string
		wantSecondary string
	}{
		{
			name:          "jia-chen-metal-group",
			pillars:       [4]string{"庚巳", "戊辰", "甲酉", "庚丑"},
			wantRule:      "甲辰-支成金局方可用丁",
			wantPrimary:   "金",
			wantSecondary: "火",
		},
		{
			name:          "jia-you-wood-group",
			pillars:       [4]string{"乙亥", "乙酉", "甲卯", "癸未"},
			wantRule:      "甲酉-支成木局透比劫反取庚",
			wantPrimary:   "金",
			wantSecondary: "火",
		},
		{
			name:          "bing-mao-many-ren",
			pillars:       [4]string{"戊子", "壬卯", "丙午", "壬申"},
			wantRule:      "丙卯-壬多取戊制",
			wantPrimary:   "水",
			wantSecondary: "土",
		},
		{
			name:          "geng-wei-earth-group",
			pillars:       [4]string{"戊辰", "庚未", "庚戌", "壬丑"},
			wantRule:      "庚未-支會土局甲先丁後",
			wantPrimary:   "木",
			wantSecondary: "火",
		},
		{
			name:          "xin-you-metal-group-no-ren",
			pillars:       [4]string{"丁巳", "辛酉", "辛丑", "癸酉"},
			wantRule:      "辛酉-支成金局無壬用丁",
			wantPrimary:   "火",
			wantSecondary: "无辅调候",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chart := tiaohouConditionChart(tt.pillars)
			bz := chart.ToBazi()
			got := computeTiaoHou(bz, YueLingSegment{}, computeNatalRelations(bz))
			if len(got.Conditions) != 1 {
				t.Fatalf("conditions = %#v, want one match", got.Conditions)
			}
			match := got.Conditions[0]
			if match.ID != tt.wantRule {
				t.Fatalf("rule = %q, want %q", match.ID, tt.wantRule)
			}
			if got.SelectedConditionID != match.ID {
				t.Fatalf("selected rule = %q, want %q", got.SelectedConditionID, match.ID)
			}
			if got.Evidence.Quote != match.Evidence.Quote {
				t.Fatalf("selected evidence = %q, want %q", got.Evidence.Quote, match.Evidence.Quote)
			}
			if got.PrimaryWuxing != tt.wantPrimary || got.SecondaryWuxing != tt.wantSecondary {
				t.Fatalf("primary/secondary = %s/%s, want %s/%s",
					got.PrimaryWuxing, got.SecondaryWuxing, tt.wantPrimary, tt.wantSecondary)
			}
			if got.Evidence.Source == "" || got.Evidence.ReviewStatus != "verified" {
				t.Fatalf("condition evidence = %#v", got.Evidence)
			}
		})
	}
}

func TestTiaoHou_NonSelfStemConditionsRequireAnAdditionalStem(t *testing.T) {
	tests := []struct {
		name    string
		pillars [4]string
		ruleID  string
	}{
		{
			name:    "jia-you-no-non-self-bijie",
			pillars: [4]string{"辛亥", "戊酉", "甲卯", "癸未"},
			ruleID:  "甲酉-支成木局透比劫反取庚",
		},
		{
			name:    "xin-you-no-non-self-bijian",
			pillars: [4]string{"丁巳", "壬酉", "辛丑", "癸丑"},
			ruleID:  "辛酉-支成金局無壬用丁",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chart := tiaohouConditionChart(tt.pillars)
			bz := chart.ToBazi()
			got := computeTiaoHou(bz, YueLingSegment{}, computeNatalRelations(bz))
			for _, match := range got.Conditions {
				if match.ID == tt.ruleID {
					t.Fatalf("rule %q fired without a non-self stem; matches=%#v", tt.ruleID, got.Conditions)
				}
			}
			if got.SelectedConditionID != "" {
				t.Fatalf("selected rule = %q, want empty", got.SelectedConditionID)
			}
		})
	}
}

func TestResolveYueLingSegment(t *testing.T) {
	// 2024 夏至 is the 中气 boundary inside 午月.
	boundary := tianwen.SolarTermTime(2024, 90)
	before := resolveYueLingSegment(boundary.Add(-time.Nanosecond))
	after := resolveYueLingSegment(boundary)
	if before.MonthZhi != ganzhi.ZhiWu || after.MonthZhi != ganzhi.ZhiWu {
		t.Fatalf("month zhi = %s/%s, want 午/午", ganzhi.ZhiName(before.MonthZhi), ganzhi.ZhiName(after.MonthZhi))
	}
	if before.Kind != YueLingFirstHalf || before.BoundaryTerm != "夏至" {
		t.Fatalf("before = %#v", before)
	}
	if after.Kind != YueLingSecondHalf || after.BoundaryTerm != "夏至" {
		t.Fatalf("after = %#v", after)
	}
}

func TestTiaoHou_MonthSegmentConditions(t *testing.T) {
	tests := []struct {
		name          string
		pillars       [4]string
		segment       YueLingSegmentKind
		boundary      string
		wantRule      string
		wantPrimary   string
		wantSecondary string
	}{
		{
			name:          "yi-wu-second-half",
			pillars:       [4]string{"乙亥", "庚午", "乙巳", "丙戌"},
			segment:       YueLingSecondHalf,
			boundary:      "夏至",
			wantRule:      "乙午-下半月丙癸齊用",
			wantPrimary:   "火",
			wantSecondary: "水",
		},
		{
			name:          "yi-you-after-autumn-equinox",
			pillars:       [4]string{"癸巳", "癸酉", "乙酉", "庚辰"},
			segment:       YueLingSecondHalf,
			boundary:      "秋分",
			wantRule:      "乙酉-秋分後丙先癸次",
			wantPrimary:   "火",
			wantSecondary: "水",
		},
		{
			name:          "gui-chen-before-grain-rain",
			pillars:       [4]string{"壬申", "戊辰", "癸卯", "丁巳"},
			segment:       YueLingFirstHalf,
			boundary:      "清明",
			wantRule:      "癸辰-清明後專用丙",
			wantPrimary:   "火",
			wantSecondary: "无辅调候",
		},
		{
			name:          "ren-chou-second-half",
			pillars:       [4]string{"辛亥", "辛丑", "壬寅", "甲辰"},
			segment:       YueLingSecondHalf,
			boundary:      "大寒",
			wantRule:      "壬丑-下半月丙用甲佐",
			wantPrimary:   "火",
			wantSecondary: "木",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chart := tiaohouConditionChart(tt.pillars)
			monthZhi := chart.Yue.Zhi
			chart.YueLingSegment = YueLingSegment{
				MonthZhi:     monthZhi,
				Kind:         tt.segment,
				BoundaryTerm: tt.boundary,
			}
			bz := chart.ToBazi()
			got := computeTiaoHou(bz, chart.YueLingSegment, computeNatalRelations(bz))
			if got.SelectedConditionID != tt.wantRule {
				t.Fatalf("selected rule = %q, want %q; matches=%#v", got.SelectedConditionID, tt.wantRule, got.Conditions)
			}
			if got.PrimaryWuxing != tt.wantPrimary || got.SecondaryWuxing != tt.wantSecondary {
				t.Fatalf("primary/secondary = %s/%s, want %s/%s", got.PrimaryWuxing, got.SecondaryWuxing, tt.wantPrimary, tt.wantSecondary)
			}
			if len(got.Conditions) != 1 || got.Conditions[0].MatchedMonth == nil {
				t.Fatalf("condition matches = %#v", got.Conditions)
			}
			if got.Conditions[0].MatchedMonth.BoundaryTerm != tt.boundary {
				t.Fatalf("matched boundary = %q, want %q", got.Conditions[0].MatchedMonth.BoundaryTerm, tt.boundary)
			}
		})
	}

	// A missing month-segment fact must not silently fire solar-term rules.
	chart := tiaohouConditionChart([4]string{"乙亥", "庚午", "乙巳", "丙戌"})
	bz := chart.ToBazi()
	got := computeTiaoHou(bz, YueLingSegment{}, computeNatalRelations(bz))
	if got.SelectedConditionID != "" {
		t.Fatalf("selected rule without segment = %q", got.SelectedConditionID)
	}
}

func TestTiaoHou_AbsentBranchGroupCondition(t *testing.T) {
	chart := tiaohouConditionChart([4]string{"甲申", "庚午", "丁卯", "壬辰"})
	bz := chart.ToBazi()
	got := computeTiaoHou(bz, YueLingSegment{}, computeNatalRelations(bz))
	if got.SelectedConditionID != "丁午-無火局有水透用甲庚" {
		t.Fatalf("selected rule = %q; matches=%#v", got.SelectedConditionID, got.Conditions)
	}
	if got.PrimaryWuxing != "木" || got.SecondaryWuxing != "金" {
		t.Fatalf("primary/secondary = %s/%s", got.PrimaryWuxing, got.SecondaryWuxing)
	}
	if len(got.Conditions) != 1 || got.Conditions[0].AbsentBranchGroups == nil {
		t.Fatalf("condition matches = %#v", got.Conditions)
	}
}

func TestTiaoHou_PositionCondition(t *testing.T) {
	// 时月二壬争合，取戊破之。缺戊时不命中。
	chart := tiaohouConditionChart([4]string{"戊子", "壬子", "丁巳", "壬寅"})
	bz := chart.ToBazi()
	got := computeTiaoHou(bz, YueLingSegment{}, computeNatalRelations(bz))
	if got.SelectedConditionID != "丁子-時月壬爭合有戊破之" {
		t.Fatalf("selected rule = %q; matches=%#v", got.SelectedConditionID, got.Conditions)
	}
	if got.PrimaryWuxing != "土" {
		t.Fatalf("primary = %s, want 土", got.PrimaryWuxing)
	}
	if len(got.Conditions) != 1 || got.Conditions[0].MatchedPositions == nil {
		t.Fatalf("condition matches = %#v", got.Conditions)
	}
}

func TestTiaoHou_PositionConditionRequiresWu(t *testing.T) {
	chart := tiaohouConditionChart([4]string{"甲子", "壬子", "丁巳", "壬寅"})
	bz := chart.ToBazi()
	got := computeTiaoHou(bz, YueLingSegment{}, computeNatalRelations(bz))
	for _, match := range got.Conditions {
		if match.ID == "丁子-時月壬爭合有戊破之" {
			t.Fatalf("Wu rule fired without transparent Wu; matches=%#v", got.Conditions)
		}
	}
}

func TestTiaoHou_HiddenStemAndBranchConditions(t *testing.T) {
	tests := []struct {
		name        string
		pillars     [4]string
		wantRule    string
		wantPrimary string
	}{
		{
			name:        "ding-chen-other-ding-and-gui-absent",
			pillars:     [4]string{"戊寅", "丙辰", "丁卯", "庚戌"},
			wantRule:    "丁辰-支成木局庚透丁癸不透",
			wantPrimary: "金",
		},
		{
			name:        "yi-you-metal-group-with-hidden-ding",
			pillars:     [4]string{"乙巳", "乙酉", "乙丑", "丙戌"},
			wantRule:    "乙酉-支成金局暗藏丁",
			wantPrimary: "水",
		},
		{
			name:        "ren-you-shen-and-hai-present",
			pillars:     [4]string{"壬申", "壬酉", "壬辰", "辛亥"},
			wantRule:    "壬酉-天干壬支見申亥",
			wantPrimary: "土",
		},
		{
			name:        "ren-hai-wood-group-with-jia-and-geng",
			pillars:     [4]string{"乙亥", "辛亥", "壬卯", "庚未"},
			wantRule:    "壬亥-支成木局甲乙出干庚透",
			wantPrimary: "金",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chart := tiaohouConditionChart(tt.pillars)
			bz := chart.ToBazi()
			got := computeTiaoHou(bz, YueLingSegment{}, computeNatalRelations(bz))
			if got.SelectedConditionID != tt.wantRule {
				t.Fatalf("selected rule = %q, want %q; matches=%#v", got.SelectedConditionID, tt.wantRule, got.Conditions)
			}
			if got.PrimaryWuxing != tt.wantPrimary {
				t.Fatalf("primary = %s, want %s", got.PrimaryWuxing, tt.wantPrimary)
			}
		})
	}
}

func TestTiaoHou_RootedAndExcludedStems(t *testing.T) {
	t.Run("geng-yin-ren-rooted", func(t *testing.T) {
		chart := tiaohouConditionChart([4]string{"丙戌", "甲寅", "庚午", "壬申"})
		bz := chart.ToBazi()
		got := computeTiaoHou(bz, YueLingSegment{}, computeNatalRelations(bz))
		if got.SelectedConditionID != "庚寅-支成火局壬透" {
			t.Fatalf("selected rule = %q; matches=%#v", got.SelectedConditionID, got.Conditions)
		}
		if got.PrimaryWuxing != "水" {
			t.Fatalf("primary = %s, want 水", got.PrimaryWuxing)
		}
	})

	t.Run("geng-xu-water-group-with-bing-no-gui", func(t *testing.T) {
		chart := tiaohouConditionChart([4]string{"丙申", "甲戌", "庚子", "壬辰"})
		bz := chart.ToBazi()
		got := computeTiaoHou(bz, YueLingSegment{}, computeNatalRelations(bz))
		if got.SelectedConditionID != "庚戌-支成水局丙透" {
			t.Fatalf("selected rule = %q; matches=%#v", got.SelectedConditionID, got.Conditions)
		}
		if got.PrimaryWuxing != "火" {
			t.Fatalf("primary = %s, want 火", got.PrimaryWuxing)
		}
	})
}
