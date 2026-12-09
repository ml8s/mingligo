package evidence

import (
	"strings"
	"testing"
)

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
		if authority.Status == StatusDisclosedEngineModel &&
			!strings.Contains(authority.Notes, "未取得") &&
			!strings.Contains(authority.Notes, "未核得") &&
			!strings.Contains(authority.Notes, "工程") &&
			!strings.Contains(authority.Notes, "借用") {
			t.Fatalf("engine authority %s must disclose why it is not source-backed: %+v", authority.FactFamily, authority)
		}
	}
	for _, family := range []string{
		"liuyao.najia", "liuyao.palace_and_world", "liuyao.tomb_school",
		"huangli.mansions", "huangli.xi_shen_direction",
		"huangli.cai_shen_direction", "huangli.fu_shen_direction",
		"ziwei.ziwei_start", "bazi.strength_rules", "bazi.tiaohou",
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

func TestAuthorityValidation(t *testing.T) {
	valid := []Authority{
		{Domain: "liuyao", FactFamily: "liuyao.a", PrimarySource: "《增删卜易》", Status: StatusCanonical, Scope: "示例规则"},
		{Domain: "ziwei", FactFamily: "ziwei.b", PrimarySource: "外部库", Status: StatusSourcedProjection, Scope: "示例规则"},
		{Domain: "bazi", FactFamily: "bazi.c", PrimarySource: "MingliGo", Status: StatusDisclosedEngineModel, Scope: "示例规则", Notes: "工程设定"},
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
}

func TestStatusForKind(t *testing.T) {
	tests := map[Kind]Status{
		KindClassicCore:             StatusCanonical,
		KindClassicProjection:       StatusSourcedProjection,
		KindModernCore:              StatusSourcedProjection,
		KindModernProjection:        StatusSourcedProjection,
		KindCompatibilityProjection: StatusCompatibilityProjection,
		KindProductProjection:       StatusProductProjection,
		KindEngineModel:             StatusDisclosedEngineModel,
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
