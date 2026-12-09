package evidence

import "testing"

func TestAuthorityRegistry(t *testing.T) {
	authorities, err := Authorities()
	if err != nil {
		t.Fatalf("Authorities: %v", err)
	}
	if len(authorities) < 60 {
		t.Fatalf("authority count=%d, want full domain coverage (>=60)", len(authorities))
	}
	seen := make(map[string]bool, len(authorities))
	for _, authority := range authorities {
		if seen[authority.FactFamily] {
			t.Fatalf("duplicate fact family %s", authority.FactFamily)
		}
		seen[authority.FactFamily] = true
		if err := authority.Validate(); err != nil {
			t.Fatalf("authority %s: %v", authority.FactFamily, err)
		}
		if authority.Status == StatusProductProjection && authority.PrimarySource != "MingliGo" {
			t.Fatalf("product authority %s must use MingliGo: %+v", authority.FactFamily, authority)
		}
	}
	for _, family := range []string{
		"liuyao.najia", "liuyao.palace_and_world", "liuyao.tomb_school",
		"huangli.mansions", "huangli.xi_shen_direction",
		"huangli.cai_shen_direction", "huangli.fu_shen_direction",
		"ziwei.ziwei_start", "bazi.strength_rules", "bazi.tiaohou.classic_core",
	} {
		authority, ok, err := AuthorityFor(family)
		if err != nil {
			t.Fatalf("AuthorityFor(%s): %v", family, err)
		}
		if !ok {
			t.Fatalf("missing authority %s", family)
		}
		if authority.FactFamily != family {
			t.Fatalf("AuthorityFor(%s) returned %s", family, authority.FactFamily)
		}
	}
}

func TestConvergedAuthoritySources(t *testing.T) {
	want := map[string]struct {
		source string
		status Status
	}{
		"bazhai.east_west_groups":            {"《八宅明镜》", StatusCanonical},
		"bazhai.ming_gua_formula":            {"《八宅明镜》", StatusSourcedProjection},
		"bazhai.you_xing_patterns":           {"《八宅明镜》", StatusSourcedProjection},
		"bazhai.you_xing_ratings":            {"MingliGo", StatusProductProjection},
		"fengshui.annual_purple_white":       {"MingliGo", StatusProductProjection},
		"bazi.strength_rules":                {"《千里命稿》", StatusSourcedProjection},
		"bazi.yongji_rules":                  {"《千里命稿》", StatusSourcedProjection},
		"bazi.congge_rules":                  {"MingliGo", StatusProductProjection},
		"bazi.shensha.guo_yin":               {"MingliGo", StatusProductProjection},
		"bazi.shensha.tong_zi":               {"MingliGo", StatusProductProjection},
		"huangli.xi_shen_direction":          {"MingliGo", StatusProductProjection},
		"huangli.cai_shen_direction":         {"MingliGo", StatusProductProjection},
		"huangli.fu_shen_direction":          {"MingliGo", StatusProductProjection},
		"liuyao.patterns.du_fa_du_jing":      {"《增删卜易》", StatusCanonical},
		"liuyao.patterns.fan_yin":            {"《增删卜易》", StatusSourcedProjection},
		"liuyao.patterns.xun_kong":           {"《增删卜易》", StatusSourcedProjection},
		"liuyao.timing_candidates":           {"《增删卜易》", StatusSourcedProjection},
		"liuyao.yong_shen_selection":         {"《增删卜易》", StatusSourcedProjection},
		"qimen.ju_shu":                       {"《烟波钓叟歌》", StatusSourcedProjection},
		"qimen.zhi_run":                      {"《烟波钓叟歌》", StatusSourcedProjection},
		"qimen.method_catalog":               {"MingliGo", StatusProductProjection},
		"qimen.quarter_method":               {"MingliGo", StatusProductProjection},
		"xuankong.lower_plate_forward":       {"《沈氏玄空学》", StatusSourcedProjection},
		"xuankong.four_situations":           {"《青囊序》", StatusSourcedProjection},
		"xuankong.star_combinations":         {"《玄空秘旨》；《紫白诀》", StatusSourcedProjection},
		"xuankong.fu_yin_fan_yin":            {"MingliGo", StatusProductProjection},
		"ziwei.zhou_yi_borrowing":            {"《紫微斗数全书》", StatusSourcedProjection},
		"ganzhi.branch_he_sun_moon":          {"《钦定协纪辨方书》", StatusCanonical},
		"ganzhi.triple_hui":                  {"《钦定协纪辨方书》", StatusCanonical},
		"ganzhi.gan_chong":                   {"《五行大义》", StatusSourcedProjection},
		"luoshu.palace_sequence":             {"《御定星历考原》", StatusCanonical},
		"fengshui.mountains24_yuan_long":     {"《沈氏玄空学》", StatusSourcedProjection},
		"fengshui.purple_white_flight_order": {"《御定星历考原》", StatusSourcedProjection},
	}
	for family, expected := range want {
		authority, ok, err := AuthorityFor(family)
		if err != nil {
			t.Fatalf("AuthorityFor(%s): %v", family, err)
		}
		if !ok {
			t.Fatalf("missing authority %s", family)
		}
		if authority.PrimarySource != expected.source || authority.Status != expected.status {
			t.Fatalf("%s authority=%+v, want %s/%s", family, authority, expected.source, expected.status)
		}
	}
}

func TestAuthorityValidation(t *testing.T) {
	valid := []Authority{
		{Domain: "liuyao", FactFamily: "liuyao.a", PrimarySource: "《增删卜易》", Status: StatusCanonical, Scope: "示例规则"},
		{Domain: "ziwei", FactFamily: "ziwei.b", PrimarySource: "外部库", Status: StatusSourcedProjection, Scope: "示例规则"},
		{Domain: "bazi", FactFamily: "bazi.c", PrimarySource: "MingliGo", Status: StatusProductProjection, Scope: "示例规则", Notes: "产品契约"},
	}
	for _, authority := range valid {
		if err := authority.Validate(); err != nil {
			t.Fatalf("valid %+v: %v", authority, err)
		}
	}
	if err := (Authority{Domain: "bazi", FactFamily: "bazi.bad", PrimarySource: "书", Status: StatusCanonical, Scope: "示例规则"}).Validate(); err == nil {
		t.Fatal("canonical requires book source")
	}
	if err := (Authority{Domain: "bazi", FactFamily: "bazi.bad", PrimarySource: "《书》", Status: "bad", Scope: "示例规则"}).Validate(); err == nil {
		t.Fatal("invalid status must fail")
	}
	if err := (Authority{Domain: "bazi", FactFamily: "bazi.bad", PrimarySource: "《书》", Status: StatusProductProjection, Scope: "示例规则"}).Validate(); err == nil {
		t.Fatal("product status must use the disclosed MingliGo source")
	}
}

func TestAuthorityCheckFact(t *testing.T) {
	authority := Authority{
		Domain: "ziwei", FactFamily: "ziwei.rule", PrimarySource: "《紫微斗数全书》",
		Status: StatusCanonical, Scope: "示例",
	}
	if err := authority.CheckFact(Fact{
		ID: "ziwei.rule", Evidence: ClassicCore("《紫微斗数全书》", "卷一", "原文。"),
	}); err != nil {
		t.Fatalf("canonical fact: %v", err)
	}
	invalid := []Fact{
		{ID: "ziwei.other", Evidence: ClassicCore("《紫微斗数全书》", "卷一", "原文。")},
		{ID: "ziwei.rule", Evidence: ClassicCore("《另一书》", "卷一", "原文。")},
	}
	for _, fact := range invalid {
		if err := authority.CheckFact(fact); err == nil {
			t.Fatalf("invalid canonical fact accepted: %+v", fact)
		}
	}

	multi := Authority{
		Domain: "bazi", FactFamily: "bazi.rule", PrimarySource: "《三命通会》；《星平会海》",
		Status: StatusSourcedProjection, Scope: "示例",
	}
	for _, source := range []string{"《三命通会》", "《星平会海》"} {
		fact := Fact{ID: "bazi.rule", Evidence: ClassicProjection(source, "卷一", "原文。")}
		if err := multi.CheckFact(fact); err != nil {
			t.Fatalf("sourced projection %s: %v", source, err)
		}
	}
	if err := multi.CheckFact(Fact{ID: "bazi.rule", Evidence: ClassicProjection("《三命通会》；《星平会海》", "卷一", "原文。")}); err != nil {
		t.Fatalf("combined authority source: %v", err)
	}
	if err := multi.CheckFact(Fact{ID: "bazi.rule", Evidence: ClassicProjection("《不相干》", "卷一", "原文。")}); err == nil {
		t.Fatal("source outside authority must fail")
	}
}

func TestStatusForKind(t *testing.T) {
	tests := map[Kind]Status{
		KindClassicCore:             StatusCanonical,
		KindClassicProjection:       StatusSourcedProjection,
		KindModernCore:              StatusSourcedProjection,
		KindModernProjection:        StatusSourcedProjection,
		KindCompatibilityProjection: StatusCompatibilityProjection,
		KindProductProjection:       StatusProductProjection,
	}
	for kind, want := range tests {
		got, ok := StatusForKind(kind)
		if !ok || got != want {
			t.Fatalf("StatusForKind(%s)=(%s,%t), want %s", kind, got, ok, want)
		}
	}
	if _, ok := StatusForKind("bad"); ok {
		t.Fatal("unknown evidence kind must not map to a status")
	}
}
