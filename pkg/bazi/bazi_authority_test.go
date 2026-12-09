package bazi

import (
	"testing"

	"github.com/ml8s/mingligo/pkg/evidence"
)

func TestBaziAuthorityContracts(t *testing.T) {
	want := map[string]struct {
		source string
		status evidence.Status
	}{
		"bazi.strength_rules":         {"MingliGo", evidence.StatusDisclosedEngineModel},
		"bazi.ten_god_strength_rules": {"MingliGo", evidence.StatusDisclosedEngineModel},
		"bazi.congge_rules":           {"MingliGo", evidence.StatusDisclosedEngineModel},
		"bazi.yongji_rules":           {"MingliGo", evidence.StatusDisclosedEngineModel},
		"bazi.geju_rules":             {"《子平真诠》", evidence.StatusSourcedProjection},
		"bazi.tiaohou":                {"《穷通宝鉴》", evidence.StatusCanonical},
		"bazi.tiaohou_conditions":     {"《穷通宝鉴》", evidence.StatusSourcedProjection},
		"bazi.kui_gang":               {"《三命通会》", evidence.StatusCanonical},
		"bazi.san_qi":                 {"《渊海子平》", evidence.StatusCanonical},
		"bazi.self_he":                {"《三命通会》", evidence.StatusCanonical},
		"bazi.ride_rigui":             {"《三命通会》", evidence.StatusCanonical},
		"bazi.xiaoyun_rules":          {"《三命通会》；《星平会海》", evidence.StatusSourcedProjection},
		"bazi.shensha.classic":        {"《三命通会》等多源经典", evidence.StatusSourcedProjection},
		"bazi.shensha.modern":         {"《四柱预测学》（邵伟华，1993）", evidence.StatusSourcedProjection},
		"bazi.shensha.engine":         {"MingliGo", evidence.StatusDisclosedEngineModel},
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
