package bazi

import "testing"

func TestRuleProvenanceRequiresSameScopeSourcedQuote(t *testing.T) {
	valid := RuleProvenance{
		Kind: "modern_projection", Source: "《千里命稿》",
		Chapter: "强弱篇", Quote: "身强喜抑。", ReviewStatus: "verified",
	}
	if err := validateRuleProvenance(valid); err != nil {
		t.Fatalf("valid modern projection: %v", err)
	}
	tests := []RuleProvenance{
		{Kind: "classic_projection", Source: "《三命通会》", ReviewStatus: "verified"},
		{Kind: "modern_projection", Source: "《千里命稿》", ReviewStatus: "verified"},
		{Kind: "modern_projection", Source: "《千里命稿》", Chapter: "强弱篇", ReviewStatus: "verified"},
		{Kind: "product_projection", Source: "《千里命稿》", ReviewStatus: "disclosed"},
	}
	for _, p := range tests {
		if err := validateRuleProvenance(p); err == nil {
			t.Fatalf("incomplete provenance accepted: %+v", p)
		}
	}
}
