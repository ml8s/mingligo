package bazi

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ml8s/mingligo/pkg/evidence"
)

func TestBaziAuthorityContracts(t *testing.T) {
	want := map[string]struct {
		source string
		status evidence.Status
	}{
		"bazi.strength_rules":                        {"《千里命稿》", evidence.StatusSourcedProjection},
		"bazi.ten_god_strength_rules":                {"《千里命稿》", evidence.StatusSourcedProjection},
		"bazi.congge_rules":                          {"MingliGo", evidence.StatusProductProjection},
		"bazi.yongji_rules":                          {"《千里命稿》", evidence.StatusSourcedProjection},
		"bazi.geju_rules":                            {"《子平真诠》", evidence.StatusSourcedProjection},
		"bazi.tiaohou.classic_core":                  {"《穷通宝鉴》", evidence.StatusCanonical},
		"bazi.tiaohou.classic_projection":            {"《穷通宝鉴》", evidence.StatusSourcedProjection},
		"bazi.tiaohou_conditions.classic_core":       {"《穷通宝鉴》", evidence.StatusCanonical},
		"bazi.tiaohou_conditions.classic_projection": {"《穷通宝鉴》", evidence.StatusSourcedProjection},
		"bazi.kui_gang":                              {"《三命通会》", evidence.StatusCanonical},
		"bazi.san_qi":                                {"《渊海子平》", evidence.StatusCanonical},
		"bazi.self_he":                               {"《三命通会》", evidence.StatusCanonical},
		"bazi.ride_rigui":                            {"《三命通会》", evidence.StatusCanonical},
		"bazi.xiaoyun_rules":                         {"《三命通会》；《星平会海》", evidence.StatusCanonical},
		"bazi.shensha.classic_core":                  {"《三命通会》；《五行精纪》", evidence.StatusCanonical},
		"bazi.shensha.classic_projection":            {"《三命通会》；《三车一览》；《五行精纪》引《林开五命》；《命理探源》；《果老星宗》；《钦定协纪辨方书》", evidence.StatusSourcedProjection},
		"bazi.shensha.modern":                        {"《四柱预测学》（邵伟华，1993）", evidence.StatusSourcedProjection},
		"bazi.shensha.guo_yin":                       {"MingliGo", evidence.StatusProductProjection},
		"bazi.shensha.tong_zi":                       {"MingliGo", evidence.StatusProductProjection},
	}
	for family, expected := range want {
		authority, ok, err := evidence.AuthorityFor(family)
		if err != nil {
			t.Fatalf("AuthorityFor(%s): %v", family, err)
		}
		if !ok {
			t.Fatalf("missing bazi authority %s", family)
		}
		if authority.PrimarySource != expected.source || authority.Status != expected.status {
			t.Fatalf("%s authority=%+v, want source=%s status=%s", family, authority, expected.source, expected.status)
		}
	}
}

func requireBaziEvidenceAuthority(t *testing.T, family string, item ClassicEvidence) {
	t.Helper()
	authority, ok, err := evidence.AuthorityFor(family)
	if err != nil {
		t.Fatalf("AuthorityFor(%s): %v", family, err)
	}
	if !ok {
		t.Fatalf("missing bazi authority %s", family)
	}
	err = authority.CheckEvidence(item)
	if err != nil {
		t.Fatalf("%s row evidence: %v", family, err)
	}
}

func requireBaziRowsAuthority(t *testing.T, raw []byte, family string) {
	t.Helper()
	var rows []ClassicEvidence
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatalf("decode %s rows: %v", family, err)
	}
	if len(rows) == 0 {
		t.Fatalf("%s has no rows", family)
	}
	for _, row := range rows {
		requireBaziEvidenceAuthority(t, classicAuthorityFamily(family, row), row)
	}
}

func classicAuthorityFamily(base string, item ClassicEvidence) string {
	switch item.Kind {
	case "classic_core":
		return base + ".classic_core"
	case "classic_projection":
		return base + ".classic_projection"
	default:
		return base
	}
}

func shenshaAuthority(ruleID string, item ClassicEvidence) string {
	switch item.Kind {
	case "classic_core":
		return "bazi.shensha.classic_core"
	case "classic_projection":
		return "bazi.shensha.classic_projection"
	case "modern_projection":
		return "bazi.shensha.modern"
	case "product_projection":
		if strings.Contains(ruleID, "guo_yin") {
			return "bazi.shensha.guo_yin"
		}
		if strings.Contains(ruleID, "tong_zi") {
			return "bazi.shensha.tong_zi"
		}
	}
	return ""
}

func TestBaziRuleRowsMatchAuthorities(t *testing.T) {
	documents := []struct {
		name   string
		raw    []byte
		family string
	}{
		{"congge", congGeRulesJSON, "bazi.congge_rules"},
		{"strength", strengthRulesJSON, "bazi.strength_rules"},
		{"ten god strength", tenGodStrengthRulesJSON, "bazi.ten_god_strength_rules"},
		{"tiaohou", tiaohouJSON, "bazi.tiaohou"},
		{"tiaohou conditions", tiaohouConditionsJSON, "bazi.tiaohou_conditions"},
		{"yongji", yongjiRulesJSON, "bazi.yongji_rules"},
	}
	for _, doc := range documents {
		requireBaziRowsAuthority(t, doc.raw, doc.family)
	}

	var gejuEvidence ClassicEvidence
	if err := json.Unmarshal(gejuRulesJSON, &gejuEvidence); err != nil {
		t.Fatalf("decode geju evidence: %v", err)
	}
	requireBaziEvidenceAuthority(t, "bazi.geju_rules", gejuEvidence)

	for name, raw := range map[string][]byte{
		"bazi.kui_gang": kuiGangJSON,
		"bazi.san_qi":   sanQiJSON,
		"bazi.self_he":  selfHeJSON,
	} {
		var item ClassicEvidence
		if err := json.Unmarshal(raw, &item); err != nil {
			t.Fatalf("decode %s: %v", name, err)
		}
		requireBaziEvidenceAuthority(t, name, item)
	}

	var ride struct {
		RiDe  ClassicEvidence `json:"ri_de"`
		RiGui ClassicEvidence `json:"ri_gui"`
	}
	if err := json.Unmarshal(rideRiguiJSON, &ride); err != nil {
		t.Fatalf("decode ride/rigui: %v", err)
	}
	requireBaziEvidenceAuthority(t, "bazi.ride_rigui", ride.RiDe)
	requireBaziEvidenceAuthority(t, "bazi.ride_rigui", ride.RiGui)

	var xiaoyun struct {
		SanMingTongHui ClassicEvidence `json:"san_ming_tong_hui"`
		XingPingHuiHai ClassicEvidence `json:"xing_ping_hui_hai"`
	}
	if err := json.Unmarshal(xiaoyunRulesJSON, &xiaoyun); err != nil {
		t.Fatalf("decode xiaoyun: %v", err)
	}
	requireBaziEvidenceAuthority(t, "bazi.xiaoyun_rules", xiaoyun.SanMingTongHui)
	requireBaziEvidenceAuthority(t, "bazi.xiaoyun_rules", xiaoyun.XingPingHuiHai)

	var shensha struct {
		Rules map[string]ClassicEvidence `json:"rules"`
	}
	if err := json.Unmarshal(shenshaProvenanceJSON, &shensha); err != nil {
		t.Fatalf("decode shensha provenance: %v", err)
	}
	if len(shensha.Rules) == 0 {
		t.Fatal("shensha provenance has no rules")
	}
	for ruleID, item := range shensha.Rules {
		family := shenshaAuthority(ruleID, item)
		if family == "" {
			t.Fatalf("shensha %s kind %q has no authority mapping", ruleID, item.Kind)
		}
		requireBaziEvidenceAuthority(t, family, item)
	}
}
