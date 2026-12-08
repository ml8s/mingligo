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
