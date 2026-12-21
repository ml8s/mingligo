package evidence

import "testing"

func TestSubjectEvidenceValidation(t *testing.T) {
	valid := SubjectEvidence{
		Subject:  "bazhai.layout.door",
		Evidence: Product("门主灶产品口径"),
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid subject evidence: %v", err)
	}
	invalid := []string{"", "Men", "men", "bazhai"}
	for _, subject := range invalid {
		item := SubjectEvidence{Subject: subject, Evidence: Product("scope")}
		if err := item.Validate(); err == nil {
			t.Fatalf("invalid subject %q was accepted", subject)
		}
	}
}

func TestParseSubjectRegistry(t *testing.T) {
	facts := []Fact{
		{ID: "test.door", Evidence: Product("door")},
		{ID: "test.master", Evidence: Product("master")},
	}
	raw := []byte(`{
		"version":1,
		"subjects":[
			{"subject":"test.layout.door","domain":"test","concept":"door","evidence_ids":["test.door"]},
			{"subject":"test.layout.master","domain":"test","concept":"master","evidence_ids":["test.master"]}
		]
	}`)
	registry, err := parseSubjectRegistry(raw, facts)
	if err != nil {
		t.Fatalf("parse registry: %v", err)
	}
	if err := registry.CheckCoverage(facts); err != nil {
		t.Fatalf("coverage: %v", err)
	}

	duplicate := []byte(`{
		"version":1,
		"subjects":[
			{"subject":"test.a","domain":"test","concept":"a","evidence_ids":["test.door"]},
			{"subject":"test.a","domain":"test","concept":"duplicate","evidence_ids":["test.master"]}
		]
	}`)
	if _, err := parseSubjectRegistry(duplicate, facts); err == nil {
		t.Fatal("duplicate subject must fail")
	}

	orphan := []byte(`{
		"version":1,
		"subjects":[
			{"subject":"test.door","domain":"test","concept":"door","evidence_ids":["test.door"]}
		]
	}`)
	registry, err = parseSubjectRegistry(orphan, facts)
	if err != nil {
		t.Fatalf("parse subset registry: %v", err)
	}
	if err := registry.CheckCoverage(facts); err == nil {
		t.Fatal("uncovered fact must fail")
	}
}
