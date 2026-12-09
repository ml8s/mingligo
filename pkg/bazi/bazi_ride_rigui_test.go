package bazi

import "testing"

func TestRideRiguiEvidence(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if len(riDeSet) != 5 || len(riGuiSet) != 4 {
		t.Fatalf("ride rigui sets=%d/%d, want 5/4", len(riDeSet), len(riGuiSet))
	}
	for key := range riDeSet {
		if riGuiSet[key] {
			t.Fatalf("day pillar %v cannot be both ri_de and ri_gui", key)
		}
	}

	assertEvidence := func(name string, got ClassicEvidence, chapter string) {
		t.Helper()
		if got.Kind != "classic_core" || got.ReviewStatus != "verified" {
			t.Fatalf("%s evidence kind/status=%q/%q", name, got.Kind, got.ReviewStatus)
		}
		if got.Source != "《三命通会》" || got.Chapter != chapter || got.Quote == "" {
			t.Fatalf("%s evidence=%+v", name, got)
		}
	}
	assertEvidence("ri_de", riDeEvidence, "卷六·日德第一百零八")
	assertEvidence("ri_gui", riGuiEvidence, "卷六·日贵第一百零七")
}

func TestRideRiguiBondUsesDayPillars(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	a := pillarsCoreFromStrings(t, []string{"甲寅", "丙寅", "乙丑", "戊子"})
	b := pillarsCoreFromStrings(t, []string{"甲寅", "丙寅", "庚辰", "壬申"})
	bond := mustComputeBond(t, a, b)
	if bond.ShenshaCross.RiDe != (DayPillarPresence{A: false, B: true}) {
		t.Fatalf("ri_de bond fact=%+v, want b-only day-pillar fact", bond.ShenshaCross.RiDe)
	}
	view := bond.View()
	if view.ShenshaCross.RiDe.A != false || view.ShenshaCross.RiDe.B != true {
		t.Fatalf("ri_de bond view=%+v", view.ShenshaCross.RiDe)
	}
	if view.ShenshaCross.RiDe.Basis.Source != "《三命通会》" {
		t.Fatalf("ri_de bond basis=%+v", view.ShenshaCross.RiDe.Basis)
	}
}
