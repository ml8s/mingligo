package evidence

import (
	"testing"
)

func TestEvidenceValidation(t *testing.T) {
	valid := []Evidence{
		ClassicCore("《三命通会》", "卷六", "此格有四日。"),
		ClassicProjection("《三命通会》", "卷六", "投影。"),
		ModernProjection("iztro 2.6.1", "亮度", "夹具核对。"),
		CompatibilityProjection("iztro 2.6.1", "安星夹具核对"),
		Product("现代事件映射"),
	}
	for _, item := range valid {
		if err := item.Validate(); err != nil {
			t.Fatalf("valid %+v: %v", item, err)
		}
	}

	if err := (Evidence{Kind: KindClassicCore, Source: "《书》", Chapter: "卷", Quote: "", ReviewStatus: "verified"}).Validate(); err == nil {
		t.Fatal("classic quote is required")
	}
	if err := (Evidence{Kind: "engine_model", Source: "MingliGo engine_model：x", ReviewStatus: "disclosed"}).Validate(); err == nil {
		t.Fatal("retired engine model must fail")
	}
	if err := (Evidence{Kind: "bad", ReviewStatus: "verified"}).Validate(); err == nil {
		t.Fatal("unknown kind must fail")
	}
	fact := Fact{}
	if fact.Validate() == nil {
		t.Fatal("fact id is required")
	}
}

func TestLoadManifest(t *testing.T) {
	raw := []byte(`[
		{"id":"b","evidence":{"basis_kind":"product_projection","basis_source":"MingliGo 产品事件简表","review_status":"disclosed"}}
	]`)
	facts, err := Load(raw, "b")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(facts) != 1 || facts[0].ID != "b" {
		t.Fatalf("facts=%+v", facts)
	}
	legacy := []byte(`[
		{"id":"a","evidence":{"basis_kind":"engine_model","basis_source":"MingliGo engine_model：x","review_status":"disclosed"}}
	]`)
	if _, err := Load(legacy); err == nil {
		t.Fatal("retired engine manifest must fail")
	}
	if _, err := Load(raw, "c"); err == nil {
		t.Fatal("missing required id must fail")
	}
}

func TestBundleSelectFailsClosed(t *testing.T) {
	facts, err := Load([]byte(`[
		{"id":"a","evidence":{"basis_kind":"product_projection","basis_source":"MingliGo 产品事件简表","basis_quote":"scope","review_status":"disclosed"}},
		{"id":"b","evidence":{"basis_kind":"product_projection","basis_source":"MingliGo 产品事件简表","basis_quote":"scope","review_status":"disclosed"}}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := NewBundle(facts)
	if err != nil {
		t.Fatal(err)
	}
	got, err := bundle.Select("b", "a")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "b" || got[1].ID != "a" {
		t.Fatalf("select=%+v, want caller order", got)
	}
	if _, err := bundle.Select("a", "missing"); err == nil {
		t.Fatal("unknown selection ID must fail")
	}
	if _, err := NewBundle([]Fact{{ID: "a"}}); err == nil {
		t.Fatal("invalid bundle fact must fail")
	}
}
