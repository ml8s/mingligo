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
	raw := []byte(`{
		"kind":"mingligo-evidence-subject-registry",
		"version":1,
		"subjects":[
			{"subject":"test.layout.door","domain":"test","concept":"door","evidence_ids":["test.door"],"outputs":["bazhai.chart"]},
			{"subject":"test.layout.master","domain":"test","concept":"master","evidence_ids":["test.master"],"outputs":["bazhai.chart"]},
			{"subject":"test.layout.door_repeat","domain":"test","concept":"door again","evidence_ids":["test.door"],"outputs":["bazhai.chart"]}
		]
	}`)
	if _, err := parseSubjectRegistry(raw); err != nil {
		t.Fatalf("parse registry: %v", err)
	}

	duplicate := []byte(`{
		"kind":"mingligo-evidence-subject-registry",
		"version":1,
		"subjects":[
			{"subject":"test.a","domain":"test","concept":"a","evidence_ids":["test.door"],"outputs":["bazhai.chart"]},
			{"subject":"test.a","domain":"test","concept":"duplicate","evidence_ids":["test.master"],"outputs":["bazhai.chart"]}
		]
	}`)
	if _, err := parseSubjectRegistry(duplicate); err == nil {
		t.Fatal("duplicate subject must fail")
	}

	orphan := []byte(`{
		"kind":"mingligo-evidence-subject-registry",
		"version":1,
		"subjects":[
			{"subject":"test.door","domain":"test","concept":"door","evidence_ids":["test.door"],"outputs":["bazhai.chart"]}
		]
	}`)
	if _, err := parseSubjectRegistry(orphan); err != nil {
		t.Fatalf("parse subset registry: %v", err)
	}
}

func TestParseSubjectRegistryStrictness(t *testing.T) {
	unknownField := []byte(`{
		"kind":"mingligo-evidence-subject-registry","version":1,"subjects":[],
		"unknown":true
	}`)
	if _, err := parseSubjectRegistry(unknownField); err == nil {
		t.Fatal("unknown registry field must fail")
	}

	wrongKind := []byte(`{"kind":"other","version":1,"subjects":[]}`)
	if _, err := parseSubjectRegistry(wrongKind); err == nil {
		t.Fatal("wrong registry kind must fail")
	}

	unknownOutput := []byte(`{
		"kind":"mingligo-evidence-subject-registry","version":1,
		"subjects":[{
			"subject":"test.layout.door","domain":"test","concept":"door",
			"evidence_ids":["test.door"],"outputs":["test.unknown"]
		}]
	}`)
	if _, err := parseSubjectRegistry(unknownOutput); err == nil {
		t.Fatal("unknown output must fail")
	}
}

func TestEmbeddedSubjectRegistry(t *testing.T) {
	registry, err := loadSubjectRegistry()
	if err != nil {
		t.Fatalf("load registry: %v", err)
	}
	if len(registry.Subjects) == 0 {
		t.Fatal("embedded registry is empty")
	}
}

func TestSubjectKeysForOutput(t *testing.T) {
	keys, err := SubjectKeysForOutput(SubjectOutputBazhaiLayout)
	if err != nil {
		t.Fatalf("subject keys: %v", err)
	}
	want := []string{
		"bazhai.layout.direction_groups",
		"bazhai.layout.dong_xi_si_ming",
		"bazhai.layout.door",
		"bazhai.layout.master",
		"bazhai.layout.stove",
	}
	if len(keys) != len(want) {
		t.Fatalf("keys = %v, want %v", keys, want)
	}
	for index, key := range want {
		if keys[index] != key {
			t.Fatalf("keys[%d] = %q, want %q", index, keys[index], key)
		}
	}
	if _, err := SubjectKeysForOutput("test.unknown"); err == nil {
		t.Fatal("unknown output must fail")
	}
}

func TestSubjectEvidenceForUsesRegistry(t *testing.T) {
	facts := []Fact{
		{ID: "huangli.xi_shen_direction", Evidence: Product("喜神方位")},
	}
	items, err := SubjectEvidenceFor(facts, SubjectOutputHuangliDays)
	if err != nil {
		t.Fatalf("subject evidence: %v", err)
	}
	got := make(map[string][]string)
	for _, item := range items {
		if err := item.Validate(); err != nil {
			t.Fatalf("validate %q: %v", item.Subject, err)
		}
		got[item.Subject] = append(got[item.Subject], item.Evidence.Quote)
	}
	want := map[string][]string{
		"huangli.xi_shen": {"喜神方位"},
	}
	if len(items) != len(want) {
		t.Fatalf("output count = %d, want %d (%v)", len(items), len(want), got)
	}
	for subject, quotes := range want {
		if len(got[subject]) != len(quotes) {
			t.Fatalf("subject %q bindings = %v, want %v", subject, got[subject], quotes)
		}
	}
}

func TestSubjectEvidenceForRejectsMissingBinding(t *testing.T) {
	_, err := SubjectEvidenceFor(
		[]Fact{{ID: "huangli.unknown", Evidence: Product("unknown")}}, "huangli.days",
	)
	if err == nil {
		t.Fatal("fact without registry binding must fail")
	}
}

func TestSubjectEvidenceForRejectsInvalidContract(t *testing.T) {
	fact := Fact{ID: "huangli.xi_shen_direction", Evidence: Product("喜神方位")}
	if _, err := SubjectEvidenceFor([]Fact{fact}, "test.unknown"); err == nil {
		t.Fatal("unknown output must fail")
	}
	if _, err := SubjectEvidenceFor([]Fact{fact, fact}, SubjectOutputHuangliDays); err == nil {
		t.Fatal("duplicate fact must fail")
	}
}

func TestSubjectEvidenceForKeepsOutputScope(t *testing.T) {
	fact := Fact{ID: "bazhai.door_master_stove", Evidence: Product("门主灶")}

	layoutItems, err := SubjectEvidenceFor([]Fact{fact}, SubjectOutputBazhaiLayout)
	if err != nil {
		t.Fatalf("layout subject evidence: %v", err)
	}
	layoutSubjects := []string{}
	for _, item := range layoutItems {
		layoutSubjects = append(layoutSubjects, item.Subject)
	}
	wantLayout := []string{
		"bazhai.layout.door", "bazhai.layout.master", "bazhai.layout.stove",
	}
	if len(layoutItems) != len(wantLayout) {
		t.Fatalf("layout subjects = %v, want %v", layoutSubjects, wantLayout)
	}

	if _, err := SubjectEvidenceFor([]Fact{fact}, SubjectOutputBazhaiChart); err == nil {
		t.Fatal("layout-only fact must fail in chart output")
	}
}

func TestSubjectEvidenceForCoversFlowYear(t *testing.T) {
	items, err := SubjectEvidenceFor(
		[]Fact{{ID: "fengshui.annual_purple_white", Evidence: Product("流年紫白")}},
		SubjectOutputXuankongYear,
	)
	if err != nil {
		t.Fatalf("flow-year subject evidence: %v", err)
	}
	if len(items) != 1 || items[0].Subject != "fengshui.annual_purple_white" {
		t.Fatalf("flow-year subjects = %+v", items)
	}
}
