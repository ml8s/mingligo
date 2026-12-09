package bazi

import (
	"slices"
	"strings"
	"testing"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

func TestShenshaProvenanceCompleteness(t *testing.T) {
	rules, err := parseShenshaProvenance(shenshaProvenanceJSON)
	if err != nil {
		t.Fatalf("parse provenance: %v", err)
	}
	want := auditedShenshaRuleIDs
	if len(rules) != len(want) {
		t.Fatalf("provenance rules=%d, want %d", len(rules), len(want))
	}
	for id := range want {
		evidence, ok := rules[id]
		if !ok {
			t.Fatalf("provenance rule %q is missing", id)
		}
		if err := validateClassicShenshaEvidence(id, evidence); err != nil {
			t.Fatalf("provenance rule %q: %v", id, err)
		}
	}

	for name, lookup := range map[string]map[ganzhi.Zhi]ganzhi.Zhi{
		"桃花": taohuaZhiMap, "驿马": yimaZhiMap, "华盖": huagaiZhiMap,
		"将星": jiangxingLookup, "劫煞": jieshaZhi, "灾煞": zaishaZhi,
	} {
		if len(lookup) != 12 {
			t.Fatalf("%s lookup entries=%d, want 12", name, len(lookup))
		}
	}
	if len(wangShenZhi) != 12 {
		t.Fatalf("亡神 lookup entries=%d, want 12", len(wangShenZhi))
	}
}

// 跨体系来源只能以投影层入表；该测试把已审到的星命、择日/历法和古籍
// 转引来源锁在白名单内，防止再次伪装成八字本体系经典。
func TestShenShaCrossSystemEvidenceClassification(t *testing.T) {
	rules, err := parseShenshaProvenance(shenshaProvenanceJSON)
	if err != nil {
		t.Fatalf("parse provenance: %v", err)
	}

	allowed := map[string]struct{}{
		"bazi.shensha.natal.branch.hong_luan":       {},
		"bazi.shensha.natal.branch.tian_xi":         {},
		"bazi.shensha.flow.annual.branch.hong_luan": {},
		"bazi.shensha.flow.annual.branch.tian_xi":   {},
		"bazi.shensha.flow.month.branch.hong_luan":  {},
		"bazi.shensha.flow.month.branch.tian_xi":    {},
		"bazi.shensha.natal.month.yue_en":           {},
		"bazi.shensha.flow.annual.branch.bing_fu":   {},
		"bazi.shensha.flow.annual.branch.sang_men":  {},
		"bazi.shensha.flow.annual.branch.diao_ke":   {},
		"bazi.shensha.flow.annual.branch.da_hao":    {},
		"bazi.shensha.natal.stem.wen_chang":         {},
		"bazi.shensha.flow.daily.stem.wen_chang":    {},
	}
	markers := []string{"《果老星宗》", "《钦定协纪辨方书》", "《紫微斗数》"}
	for id, evidence := range rules {
		text := evidence.Source + "\n" + evidence.Chapter + "\n" + evidence.Quote
		if strings.Contains(text, "《星学大成》") {
			t.Errorf("provenance rule %q references 星学大成; bazi must use its own system", id)
		}
		crossSystem := false
		for _, marker := range markers {
			if strings.Contains(text, marker) {
				crossSystem = true
				break
			}
		}
		if !crossSystem {
			continue
		}
		if _, ok := allowed[id]; !ok {
			t.Errorf("provenance rule %q has cross-system source %q but is not in the audited allowlist", id, evidence.Source)
			continue
		}
		if evidence.Kind != "classic_projection" {
			t.Errorf("provenance rule %q basis_kind=%q, want classic_projection", id, evidence.Kind)
		}
	}
}

func TestTriadShenShaOutputHasBasis(t *testing.T) {
	cases := []struct {
		ruleID string
		target ganzhi.Zhi
		run    func(ganzhi.Bazi, [4]ganzhi.Zhi) [4][]ShenShaProjection
	}{
		{
			ruleID: "bazi.shensha.natal.triad.taohua",
			target: ganzhi.ZhiMao,
			run:    addTaoHua,
		},
		{
			ruleID: "bazi.shensha.natal.triad.yima",
			target: ganzhi.ZhiShen,
			run:    addYiMa,
		},
		{
			ruleID: "bazi.shensha.natal.triad.huagai",
			target: ganzhi.ZhiXu,
			run:    addHuaGai,
		},
		{
			ruleID: "bazi.shensha.natal.triad.jiangxing",
			target: ganzhi.ZhiWu,
			run:    addJiangXing,
		},
		{
			ruleID: "bazi.shensha.natal.triad.jiesha",
			target: ganzhi.ZhiHai,
			run:    addJieSha,
		},
		{
			ruleID: "bazi.shensha.natal.triad.zaisha",
			target: ganzhi.ZhiZi,
			run:    addZaiSha,
		},
	}

	for _, tc := range cases {
		t.Run(tc.ruleID, func(t *testing.T) {
			zhi := [4]ganzhi.Zhi{ganzhi.ZhiYin, tc.target, ganzhi.ZhiWu, tc.target}
			bz := ganzhi.Bazi{
				Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: zhi[0]},
				Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: zhi[1]},
				Ri:   ganzhi.Zhu{Gan: ganzhi.GanGeng, Zhi: zhi[2]},
				Shi:  ganzhi.Zhu{Gan: ganzhi.GanRen, Zhi: zhi[3]},
			}
			found := false
			for _, pillar := range tc.run(bz, zhi) {
				for _, hit := range pillar {
					if hit.RuleID == nil || *hit.RuleID != tc.ruleID {
						t.Fatalf("rule_id=%v, want %q", hit.RuleID, tc.ruleID)
					}
					if hit.Basis == nil {
						t.Fatalf("rule %q has no basis", tc.ruleID)
					}
					if err := validateClassicShenshaEvidence(tc.ruleID, *hit.Basis); err != nil {
						t.Fatalf("rule %q basis: %v", tc.ruleID, err)
					}
					found = true
				}
			}
			if !found {
				t.Fatalf("rule %q did not hit the constructed chart", tc.ruleID)
			}
		})
	}

	zhi := [4]ganzhi.Zhi{ganzhi.ZhiYin, ganzhi.ZhiSi, ganzhi.ZhiWu, ganzhi.ZhiSi}
	bz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: zhi[0]},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: zhi[1]},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanGeng, Zhi: zhi[2]},
		Shi:  ganzhi.Zhu{Gan: ganzhi.GanRen, Zhi: zhi[3]},
	}
	hits := addWangShen(bz, zhi[0])
	if len(hits[1]) != 1 {
		t.Fatalf("亡神 hits=%d, want 1", len(hits[1]))
	}
	hit := hits[1][0]
	if hit.RuleID == nil || *hit.RuleID != "bazi.shensha.natal.branch.wang_shen" || hit.Basis == nil {
		t.Fatalf("亡神 identity/basis=%v/%v", hit.RuleID, hit.Basis)
	}
}

func assertShenShaRuleEvidence(t *testing.T, hits [4][]ShenShaProjection, ruleID string) {
	t.Helper()
	for _, pillar := range hits {
		for i := range pillar {
			hit := &pillar[i]
			if hit.RuleID == nil || *hit.RuleID != ruleID {
				continue
			}
			if hit.Basis == nil {
				t.Fatalf("rule %q has no basis", ruleID)
			}
			if err := validateClassicShenshaEvidence(ruleID, *hit.Basis); err != nil {
				t.Fatalf("rule %q basis: %v", ruleID, err)
			}
			return
		}
	}
	t.Fatalf("rule %q did not hit the constructed chart", ruleID)
}

func TestShenshaLoaderRejectsInvalidProvenance(t *testing.T) {
	validEvidence := `"basis_kind":"classic_core","basis_source":"《三命通会》","basis_chapter":"卷二","basis_quote":"寅午戌见卯为桃花。","review_status":"verified"`
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "pending evidence",
			raw:  `{"schema_version":1,"rules":{"bazi.shensha.natal.triad.taohua":{"basis_kind":"classic_core","basis_source":"《三命通会》","basis_chapter":"卷二","basis_quote":"寅午戌见卯为桃花。","review_status":"pending_evidence"}}}`,
			want: "review status",
		},
		{
			name: "invalid kind",
			raw:  `{"schema_version":1,"rules":{"bazi.shensha.natal.triad.taohua":{"basis_kind":"folk_oral","basis_source":"民间口诀","basis_chapter":"卷二","basis_quote":"寅午戌见卯为桃花。","review_status":"verified"}}}`,
			want: "invalid basis_kind",
		},
		{
			name: "missing quote",
			raw:  `{"schema_version":1,"rules":{"bazi.shensha.natal.triad.taohua":{"basis_kind":"classic_core","basis_source":"《三命通会》","basis_chapter":"卷二","basis_quote":"","review_status":"verified"}}}`,
			want: "requires source",
		},
		{
			name: "duplicate rule id",
			raw:  `{"schema_version":1,"rules":{"bazi.shensha.natal.triad.taohua":{` + validEvidence + `},"bazi.shensha.natal.triad.taohua":{` + validEvidence + `}}}`,
			want: "duplicate provenance rule",
		},
		{
			name: "schema version",
			raw:  `{"schema_version":2,"rules":{"bazi.shensha.natal.triad.taohua":{` + validEvidence + `}}}`,
			want: "schema_version=2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseShenshaProvenance([]byte(tt.raw))
			if err == nil {
				t.Fatalf("parse succeeded, want error containing %q", tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error=%v, want containing %q", err, tt.want)
			}
		})
	}
}

func TestEvidenceBackedShenShaAlwaysCarriesCompleteBasis(t *testing.T) {
	for _, golden := range goldenCharts {
		t.Run(golden.Name, func(t *testing.T) {
			chart := computeChart(t, golden)
			for pillarIndex, pillar := range []Pillar{chart.Nian, chart.Yue, chart.Ri, chart.Shi} {
				for _, hit := range pillar.ShenSha {
					if hit.RuleID == nil {
						continue
					}
					if hit.Basis == nil {
						t.Fatalf("pillar %d rule %q has no basis", pillarIndex, *hit.RuleID)
					}
					if err := validateClassicShenshaEvidence(*hit.RuleID, *hit.Basis); err != nil {
						t.Fatalf("pillar %d rule %q: %v", pillarIndex, *hit.RuleID, err)
					}
				}
			}
		})
	}
}

func TestAuditedBatchTwoShenShaEvidence(t *testing.T) {
	assertEvidence := func(t *testing.T, hit ShenShaProjection, ruleID string) {
		t.Helper()
		if hit.RuleID == nil || *hit.RuleID != ruleID {
			t.Fatalf("rule_id=%v, want %q", hit.RuleID, ruleID)
		}
		if hit.Basis == nil {
			t.Fatalf("rule %q has no basis", ruleID)
		}
		if err := validateClassicShenshaEvidence(ruleID, *hit.Basis); err != nil {
			t.Fatalf("rule %q basis: %v", ruleID, err)
		}
	}
	firstHit := func(hits [4][]ShenShaProjection) ShenShaProjection {
		for _, pillar := range hits {
			if len(pillar) != 0 {
				return pillar[0]
			}
		}
		t.Fatal("expected at least one hit")
		return ShenShaProjection{}
	}

	var xueZhu ganzhi.Zhu
	for idx := 0; idx < 60; idx++ {
		zhu := ganzhi.SixtyToZhu(idx)
		if ganzhi.NayinWuxingOf(zhu.Gan, zhu.Zhi) == ganzhi.WxJin && zhu.Zhi == ganzhi.ZhiSi {
			xueZhu = zhu
			break
		}
	}
	xueBz := ganzhi.Bazi{Nian: xueZhu, Yue: xueZhu}
	assertEvidence(t, firstHit(addXueTang(xueBz)), "bazi.shensha.natal.nayin.xuetang")

	tianChuBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiChou},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiSi},
		Shi:  ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: ganzhi.ZhiWu},
	}
	assertEvidence(t, firstHit(addTianChu(tianChuBz, ganzhi.GanJia, ganzhi.GanJia)), "bazi.shensha.natal.stem.tian_chu")

	nianZi := ganzhi.ZhiZi
	hongBz := ganzhi.Bazi{Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: nianZi}, Yue: ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiMao}}
	assertEvidence(t, firstHit(addHongLuanTianXi(hongBz, nianZi)), "bazi.shensha.natal.branch.hong_luan")
	tianXiBz := ganzhi.Bazi{Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: nianZi}, Yue: ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiYou}}
	assertEvidence(t, firstHit(addHongLuanTianXi(tianXiBz, nianZi)), "bazi.shensha.natal.branch.tian_xi")

	shiBz := ganzhi.Bazi{Ri: ganzhi.SixtyToZhu(ganzhi.SixtyCycleIndex(ganzhi.GanJia, ganzhi.ZhiChen))}
	assertEvidence(t, firstHit(addShiEDaBai(shiBz)), "bazi.shensha.natal.day.shi_e_da_bai")

	feiBz := ganzhi.Bazi{Ri: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiYou}}
	assertEvidence(t, firstHit(addFeiRen(feiBz, ganzhi.GanJia)), "bazi.shensha.natal.stem.fei_ren.yang")
}

func TestAuditedBatchThreeShenShaEvidence(t *testing.T) {
	tianYiBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiChou},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: ganzhi.ZhiWu},
	}
	assertShenShaRuleEvidence(t, addTianYi(tianYiBz, ganzhi.GanWu, ganzhi.GanJia), "bazi.shensha.natal.stem.tian_yi")

	taiJiBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiChou},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanGeng, Zhi: ganzhi.ZhiYin},
	}
	assertShenShaRuleEvidence(t, addTaiJi(taiJiBz, ganzhi.GanGeng, ganzhi.GanJia), "bazi.shensha.natal.stem.tai_ji")

	deXiuBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiYin},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiYin},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanGeng, Zhi: ganzhi.ZhiWu},
	}
	assertShenShaRuleEvidence(t, addDeXiu(deXiuBz, ganzhi.ZhiYin), "bazi.shensha.natal.month.de_xiu")

	jinYuBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiChen},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanGeng, Zhi: ganzhi.ZhiWu},
	}
	assertShenShaRuleEvidence(t, addJinYu(jinYuBz, ganzhi.GanJia), "bazi.shensha.natal.stem.jin_yu")

	yangRenBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanYi, Zhi: ganzhi.ZhiMao},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanGeng, Zhi: ganzhi.ZhiWu},
	}
	assertShenShaRuleEvidence(t, addYangRen(yangRenBz, ganzhi.GanJia), "bazi.shensha.natal.stem.yang_ren")
}

func TestAuditedBatchFourShenShaEvidence(t *testing.T) {
	tianDeGanBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanDing, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiYin},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: ganzhi.ZhiWu},
	}
	assertShenShaRuleEvidence(t, addTianDe(tianDeGanBz, ganzhi.ZhiYin), "bazi.shensha.natal.month.tian_de")

	tianDeZhiBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiMao},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: ganzhi.ZhiShen},
	}
	assertShenShaRuleEvidence(t, addTianDe(tianDeZhiBz, ganzhi.ZhiMao), "bazi.shensha.natal.month.tian_de")

	tianDeHeGanBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanRen, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiYin},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: ganzhi.ZhiWu},
	}
	assertShenShaRuleEvidence(t, addTianDeHe(tianDeHeGanBz, ganzhi.ZhiYin), "bazi.shensha.natal.month.tian_de_he")

	tianDeHeZhiBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiMao},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: ganzhi.ZhiSi},
	}
	assertShenShaRuleEvidence(t, addTianDeHe(tianDeHeZhiBz, ganzhi.ZhiMao), "bazi.shensha.natal.month.tian_de_he")

	yueDeBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiYin},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: ganzhi.ZhiWu},
	}
	assertShenShaRuleEvidence(t, addYueDe(yueDeBz, ganzhi.ZhiYin), "bazi.shensha.natal.month.yue_de")

	yueDeHeBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanXin, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiYin},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: ganzhi.ZhiWu},
	}
	assertShenShaRuleEvidence(t, addYueDeHe(yueDeHeBz, ganzhi.ZhiYin), "bazi.shensha.natal.month.yue_de_he")
}

func TestAuditedBatchFiveShenShaEvidence(t *testing.T) {
	wantLu := map[string]string{
		"甲": "寅", "乙": "卯", "丙": "巳", "丁": "午", "戊": "巳",
		"己": "午", "庚": "申", "辛": "酉", "壬": "亥", "癸": "子",
	}
	wantYinFeiRen := map[string]string{
		"乙": "申", "丁": "申", "己": "申", "辛": "寅", "癸": "寅",
	}
	for g := ganzhi.GanJia; g <= ganzhi.GanGui; g++ {
		name := ganzhi.GanName(g)
		wantZhi, err := ganzhi.EncodeZhi(wantLu[name])
		if err != nil {
			t.Fatalf("encode lu zhi %q: %v", wantLu[name], err)
		}
		stages, err := ganzhi.ChangShengStages(g)
		if err != nil {
			t.Fatalf("ChangShengStages(%s): %v", name, err)
		}
		if got := stages[3]; got != wantZhi {
			t.Fatalf("%s lu=%v, want %v", name, got, wantZhi)
		}
		if ganzhi.GanYinYang(g) == ganzhi.Yin {
			wantFei, err := ganzhi.EncodeZhi(wantYinFeiRen[name])
			if err != nil {
				t.Fatalf("encode yin fei-ren zhi %q: %v", wantYinFeiRen[name], err)
			}
			if got := feiRenLookup[g]; got != wantFei {
				t.Fatalf("%s yin fei-ren=%v, want %v", name, got, wantFei)
			}
		}
	}

	luBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiYin},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: ganzhi.ZhiWu},
	}
	assertShenShaRuleEvidence(t, addLuShen(luBz, ganzhi.GanJia), "bazi.shensha.natal.stem.lu_shen")

	yinFeiRenBz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiChen},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanYi, Zhi: ganzhi.ZhiShen},
	}
	assertShenShaRuleEvidence(t, addFeiRen(yinFeiRenBz, ganzhi.GanYi), "bazi.shensha.natal.stem.fei_ren.yin")
}

func TestAuditedBatchSixWenChangEvidence(t *testing.T) {
	want := map[string]string{
		"甲": "巳", "乙": "午", "丙": "申", "丁": "酉", "戊": "申",
		"己": "酉", "庚": "亥", "辛": "子", "壬": "寅", "癸": "卯",
	}
	for g := ganzhi.GanJia; g <= ganzhi.GanGui; g++ {
		target, err := ganzhi.EncodeZhi(want[ganzhi.GanName(g)])
		if err != nil {
			t.Fatalf("encode zhi %q: %v", want[ganzhi.GanName(g)], err)
		}
		bz := ganzhi.Bazi{
			Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
			Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: target},
			Ri:   ganzhi.Zhu{Gan: g, Zhi: ganzhi.ZhiChen},
		}
		assertShenShaRuleEvidence(t, addWenChang(bz, g), "bazi.shensha.natal.stem.wen_chang")
	}
}

func TestAuditedBatchSixGuoYinEvidence(t *testing.T) {
	want := map[string]string{
		"甲": "戌", "乙": "亥", "丙": "丑", "丁": "寅", "戊": "丑",
		"己": "寅", "庚": "辰", "辛": "巳", "壬": "未", "癸": "申",
	}
	for g := ganzhi.GanJia; g <= ganzhi.GanGui; g++ {
		target, err := ganzhi.EncodeZhi(want[ganzhi.GanName(g)])
		if err != nil {
			t.Fatalf("encode zhi %q: %v", want[ganzhi.GanName(g)], err)
		}
		bz := ganzhi.Bazi{
			Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
			Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: target},
			Ri:   ganzhi.Zhu{Gan: g, Zhi: ganzhi.ZhiChen},
		}
		hits := addGuoYin(bz, g)
		assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.stem.guo_yin")
		if len(hits[1]) != 1 {
			t.Fatalf("%s guo-yin hit count=%d, want 1", ganzhi.GanName(g), len(hits[1]))
		}
	}
}

func TestAuditedBatchSevenFuXingEvidence(t *testing.T) {
	want := map[string][]string{
		"甲": {"寅", "子"}, "乙": {"卯", "丑"}, "丙": {"寅", "子"},
		"丁": {"亥"}, "戊": {"申"}, "己": {"未"},
		"庚": {"午"}, "辛": {"巳"}, "壬": {"辰"}, "癸": {"卯", "丑"},
	}
	for g := ganzhi.GanJia; g <= ganzhi.GanGui; g++ {
		name := ganzhi.GanName(g)
		targets := make([]ganzhi.Zhi, 0, len(want[name]))
		for _, branch := range want[name] {
			target, err := ganzhi.EncodeZhi(branch)
			if err != nil {
				t.Fatalf("encode zhi %q: %v", branch, err)
			}
			targets = append(targets, target)
			bz := ganzhi.Bazi{
				Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
				Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: target},
				Ri:   ganzhi.Zhu{Gan: g, Zhi: ganzhi.ZhiChen},
			}
			hits := addFuXing(bz, g)
			assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.stem.fu_xing")
			if len(hits[1]) != 1 {
				t.Fatalf("%s fu-xing %s hit count=%d, want 1", name, branch, len(hits[1]))
			}
		}
		if !slices.Equal(fuXingLookup[g], targets) {
			t.Fatalf("%s fu-xing table=%v, want %v", name, fuXingLookup[g], targets)
		}
	}
}

func TestAuditedBatchSevenYinChaYangCuoEvidence(t *testing.T) {
	want := []string{
		"丙子", "丁丑", "戊寅", "辛卯", "壬辰", "癸巳",
		"丙午", "丁未", "戊申", "辛酉", "壬戌", "癸亥",
	}
	if len(yinChaYangCuo) != len(want) {
		t.Fatalf("yin-cha-yang-cuo count=%d, want %d", len(yinChaYangCuo), len(want))
	}
	for _, pair := range want {
		gan, err := ganzhi.EncodeGan(string([]rune(pair)[0]))
		if err != nil {
			t.Fatalf("encode gan %q: %v", pair, err)
		}
		zhi, err := ganzhi.EncodeZhi(string([]rune(pair)[1]))
		if err != nil {
			t.Fatalf("encode zhi %q: %v", pair, err)
		}
		index := ganzhi.SixtyCycleIndex(gan, zhi)
		if _, ok := yinChaYangCuo[index]; !ok {
			t.Fatalf("yin-cha-yang-cuo missing %s", pair)
		}
		hits := addYinChaYangCuo(ganzhi.Bazi{Ri: ganzhi.SixtyToZhu(index)})
		if len(hits[2]) != 1 {
			t.Fatalf("%s hit count=%d, want 1", pair, len(hits[2]))
		}
		assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.day.yin_cha_yang_cuo")
	}
}

func TestAuditedBatchEightXueRenEvidence(t *testing.T) {
	want := map[string]string{
		"甲": "卯", "乙": "辰", "丙": "午", "丁": "未", "戊": "午",
		"己": "未", "庚": "酉", "辛": "戌", "壬": "子", "癸": "丑",
	}
	for g := ganzhi.GanJia; g <= ganzhi.GanGui; g++ {
		target, err := ganzhi.EncodeZhi(want[ganzhi.GanName(g)])
		if err != nil {
			t.Fatalf("encode zhi %q: %v", want[ganzhi.GanName(g)], err)
		}
		bz := ganzhi.Bazi{
			Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: target},
			Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiYin},
			Ri:   ganzhi.Zhu{Gan: g, Zhi: ganzhi.ZhiZi},
		}
		hits := addXueRen(bz, g)
		assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.stem.xue_ren")
		if len(hits[0]) != 1 {
			t.Fatalf("%s xue-ren hit count=%d, want 1", ganzhi.GanName(g), len(hits[0]))
		}
	}
}

func TestAuditedBatchEightTianSheEvidence(t *testing.T) {
	tests := []struct {
		name   string
		month  ganzhi.Zhi
		gan    ganzhi.Gan
		branch ganzhi.Zhi
	}{
		{"spring", ganzhi.ZhiYin, ganzhi.GanWu, ganzhi.ZhiYin},
		{"summer", ganzhi.ZhiSi, ganzhi.GanJia, ganzhi.ZhiWu},
		{"autumn", ganzhi.ZhiShen, ganzhi.GanWu, ganzhi.ZhiShen},
		{"winter", ganzhi.ZhiHai, ganzhi.GanJia, ganzhi.ZhiZi},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bz := ganzhi.Bazi{
				Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
				Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: tt.month},
				Ri:   ganzhi.Zhu{Gan: tt.gan, Zhi: tt.branch},
			}
			hits := addTianShe(bz, tt.month)
			if len(hits[2]) != 1 {
				t.Fatalf("tian-she hit count=%d, want 1", len(hits[2]))
			}
			assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.day.tian_she")
		})
	}
}

func TestAuditedBatchEightSiFeiEvidence(t *testing.T) {
	tests := []struct {
		name       string
		month      ganzhi.Zhi
		dayPillars []string
	}{
		{"spring", ganzhi.ZhiYin, []string{"庚申", "辛酉"}},
		{"summer", ganzhi.ZhiSi, []string{"壬子", "癸亥"}},
		{"autumn", ganzhi.ZhiShen, []string{"甲寅", "乙卯"}},
		{"winter", ganzhi.ZhiHai, []string{"丙午", "丁巳"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, pair := range tt.dayPillars {
				runes := []rune(pair)
				gan, err := ganzhi.EncodeGan(string(runes[0]))
				if err != nil {
					t.Fatalf("encode gan %q: %v", pair, err)
				}
				zhi, err := ganzhi.EncodeZhi(string(runes[1]))
				if err != nil {
					t.Fatalf("encode zhi %q: %v", pair, err)
				}
				bz := ganzhi.Bazi{
					Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
					Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: tt.month},
					Ri:   ganzhi.Zhu{Gan: gan, Zhi: zhi},
				}
				hits := addSiFei(bz, sanHuiSeasonIndex(tt.month))
				if len(hits[2]) != 1 {
					t.Fatalf("%s si-fei hit count=%d, want 1", pair, len(hits[2]))
				}
				assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.day.si_fei")

				nonDay := bz
				nonDay.Nian = bz.Ri
				nonDay.Ri = ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi}
				if got := addSiFei(nonDay, sanHuiSeasonIndex(tt.month)); len(got[2]) != 0 {
					t.Fatalf("%s non-day si-fei hits=%d, want 0", pair, len(got[2]))
				}
			}
		})
	}
}

func TestAuditedBatchNineCiGuanEvidence(t *testing.T) {
	wantTargets := map[ganzhi.Wuxing]ganzhi.Zhi{
		ganzhi.WxMu:   ganzhi.ZhiYin,
		ganzhi.WxHuo:  ganzhi.ZhiSi,
		ganzhi.WxTu:   ganzhi.ZhiHai,
		ganzhi.WxJin:  ganzhi.ZhiShen,
		ganzhi.WxShui: ganzhi.ZhiHai,
	}
	for element, branch := range wantTargets {
		var year ganzhi.Zhu
		found := false
		for idx := 0; idx < 60; idx++ {
			zhu := ganzhi.SixtyToZhu(idx)
			if ganzhi.NayinWuxingOf(zhu.Gan, zhu.Zhi) == element && zhu.Zhi == branch {
				year = zhu
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("no same-nayin pillar for element=%v branch=%v", element, branch)
		}
		bz := ganzhi.Bazi{
			Nian: year,
			Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiZi},
			Ri:   ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiChen},
		}
		hits := addCiGuan(bz)
		assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.nayin.ci_guan")
	}
}

func TestAuditedBatchNineGuChenGuaSuEvidence(t *testing.T) {
	groups := [4]struct {
		index   int
		gu, gua ganzhi.Zhi
	}{
		{0, ganzhi.ZhiSi, ganzhi.ZhiChou},
		{1, ganzhi.ZhiShen, ganzhi.ZhiChen},
		{2, ganzhi.ZhiHai, ganzhi.ZhiWei},
		{3, ganzhi.ZhiYin, ganzhi.ZhiXu},
	}
	for _, tt := range groups {
		bz := ganzhi.Bazi{
			Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiYin + ganzhi.Zhi(3*tt.index)},
			Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: tt.gu},
			Ri:   ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
			Shi:  ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: tt.gua},
		}
		hits := addGuChenGuaSu(bz, tt.index)
		assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.branch.gu_chen")
		assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.branch.gua_su")
	}
}

func TestAuditedBatchNineGouJiaoEvidence(t *testing.T) {
	tests := []struct {
		name      string
		nianGan   ganzhi.Gan
		nianZhi   ganzhi.Zhi
		gender    ganzhi.Gender
		gou, jiao ganzhi.Zhi
	}{
		{"yang-male", ganzhi.GanJia, ganzhi.ZhiZi, ganzhi.Male, ganzhi.ZhiMao, ganzhi.ZhiYou},
		{"yin-female", ganzhi.GanJia, ganzhi.ZhiZi, ganzhi.Female, ganzhi.ZhiMao, ganzhi.ZhiYou},
		{"yin-male", ganzhi.GanYi, ganzhi.ZhiChou, ganzhi.Male, ganzhi.ZhiXu, ganzhi.ZhiChen},
		{"yang-female", ganzhi.GanBing, ganzhi.ZhiYin, ganzhi.Female, ganzhi.ZhiHai, ganzhi.ZhiSi},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bz := ganzhi.Bazi{
				Nian: ganzhi.Zhu{Gan: tt.nianGan, Zhi: tt.nianZhi},
				Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: tt.gou},
				Ri:   ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
				Shi:  ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: tt.jiao},
			}
			hits := addGouJiao(bz, tt.nianZhi, tt.nianGan, tt.gender)
			assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.branch.gou_shen")
			assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.branch.jiao_shen")
		})
	}
}

func TestAuditedBatchNineYuanChenEvidence(t *testing.T) {
	tests := []struct {
		name    string
		nianGan ganzhi.Gan
		nianZhi ganzhi.Zhi
		gender  ganzhi.Gender
		target  ganzhi.Zhi
	}{
		{"yang-male", ganzhi.GanJia, ganzhi.ZhiZi, ganzhi.Male, ganzhi.ZhiWei},
		{"yang-female", ganzhi.GanJia, ganzhi.ZhiZi, ganzhi.Female, ganzhi.ZhiSi},
		{"yin-male", ganzhi.GanYi, ganzhi.ZhiChou, ganzhi.Male, ganzhi.ZhiWu},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bz := ganzhi.Bazi{
				Nian: ganzhi.Zhu{Gan: tt.nianGan, Zhi: tt.nianZhi},
				Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: tt.target},
				Ri:   ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
			}
			hits := addYuanChen(bz, tt.nianZhi, tt.nianGan, tt.gender)
			assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.branch.yuan_chen")
		})
	}
}

func TestAuditedBatchNineTongZiEngineDisclosure(t *testing.T) {
	bz := ganzhi.Bazi{
		Nian: ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiZi},
		Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: ganzhi.ZhiYin},
		Ri:   ganzhi.Zhu{Gan: ganzhi.GanGeng, Zhi: ganzhi.ZhiYin},
	}
	hits := addTongZi(bz, 0)
	if len(hits[2]) != 1 {
		t.Fatalf("tong-zi hit count=%d, want 1", len(hits[2]))
	}
	assertShenShaRuleEvidence(t, hits, "bazi.shensha.natal.day.tong_zi")
}

func TestAuditedBatchElevenYueEnEvidence(t *testing.T) {
	targets := map[ganzhi.Zhi]ganzhi.Gan{
		ganzhi.ZhiYin:  ganzhi.GanBing,
		ganzhi.ZhiMao:  ganzhi.GanDing,
		ganzhi.ZhiChen: ganzhi.GanGeng,
		ganzhi.ZhiSi:   ganzhi.GanJi,
		ganzhi.ZhiWu:   ganzhi.GanWu,
		ganzhi.ZhiWei:  ganzhi.GanXin,
		ganzhi.ZhiShen: ganzhi.GanRen,
		ganzhi.ZhiYou:  ganzhi.GanGui,
		ganzhi.ZhiXu:   ganzhi.GanGeng,
		ganzhi.ZhiHai:  ganzhi.GanYi,
		ganzhi.ZhiZi:   ganzhi.GanJia,
		ganzhi.ZhiChou: ganzhi.GanXin,
	}
	for month, gan := range targets {
		t.Run(ganzhi.ZhiName(month)+"月", func(t *testing.T) {
			bz := ganzhi.Bazi{
				Nian: ganzhi.Zhu{Gan: gan, Zhi: ganzhi.ZhiZi},
				Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: month},
				Ri:   ganzhi.Zhu{Gan: ganzhi.GanJi, Zhi: ganzhi.ZhiMao},
				Shi:  ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: ganzhi.ZhiChen},
			}
			assertShenShaRuleEvidence(t, addYueEn(bz, month), "bazi.shensha.natal.month.yue_en")
		})
	}
}

func TestAuditedBatchTwelveTianLuoDiWangEvidence(t *testing.T) {
	tests := []struct {
		name    string
		year    string
		zhi     ganzhi.Zhi
		ruleID  string
		wantHit bool
	}{
		{"fire-year-xu", "甲辰", ganzhi.ZhiXu, "bazi.shensha.natal.branch.tian_luo", true},
		{"fire-year-hai", "乙巳", ganzhi.ZhiHai, "bazi.shensha.natal.branch.tian_luo", true},
		{"water-year-chen", "壬辰", ganzhi.ZhiChen, "bazi.shensha.natal.branch.di_wang", true},
		{"water-year-si", "癸巳", ganzhi.ZhiSi, "bazi.shensha.natal.branch.di_wang", true},
		{"metal-year-xu-no-luo", "甲子", ganzhi.ZhiXu, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bz := ganzhi.Bazi{
				Nian: parseOracleZhu(t, tt.year),
				Yue:  ganzhi.Zhu{Gan: ganzhi.GanBing, Zhi: tt.zhi},
				Ri:   ganzhi.Zhu{Gan: ganzhi.GanJia, Zhi: ganzhi.ZhiWu},
				Shi:  ganzhi.Zhu{Gan: ganzhi.GanWu, Zhi: ganzhi.ZhiShen},
			}
			hits := addTianLuoDiWang(bz)
			if !tt.wantHit {
				for _, pillar := range hits {
					if len(pillar) != 0 {
						t.Fatalf("unexpected hits=%v", pillar)
					}
				}
				return
			}
			assertShenShaRuleEvidence(t, hits, tt.ruleID)
		})
	}
}
