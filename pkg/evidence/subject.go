// Package evidence includes the stable subject relation used by aggregate
// output views. SubjectEvidence binds provenance to the domain conclusion it
// supports; subject keys are owned by this registry and are not UI labels.
package evidence

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// SubjectEvidence is the output relation for evidence that cannot be co-located
// on one conclusion field. It deliberately contains no product label.
type SubjectEvidence struct {
	Subject  string   `json:"subject"`
	Evidence Evidence `json:"evidence"`
}

// SubjectBinding maps one stable subject key to the evidence fact IDs that can
// support it. One fact may support multiple subjects.
type SubjectBinding struct {
	Subject     string   `json:"subject"`
	Domain      string   `json:"domain"`
	Concept     string   `json:"concept"`
	EvidenceIDs []string `json:"evidence_ids"`
}

// SubjectRegistry is a reviewable relation contract between domain conclusions
// and audited evidence facts.
type SubjectRegistry struct {
	Version  int              `json:"version"`
	Subjects []SubjectBinding `json:"subjects"`
}

var subjectPattern = regexp.MustCompile(
	`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`,
)

func validSubject(subject string) bool {
	return subjectPattern.MatchString(subject)
}

// Validate binds a stable subject key to valid provenance.
func (s SubjectEvidence) Validate() error {
	if !validSubject(s.Subject) {
		return fmt.Errorf("invalid evidence subject %q", s.Subject)
	}
	return s.Evidence.Validate()
}

func parseSubjectRegistry(data []byte, facts []Fact) (SubjectRegistry, error) {
	var registry SubjectRegistry
	if err := json.Unmarshal(data, &registry); err != nil {
		return SubjectRegistry{}, fmt.Errorf("decode subject registry: %w", err)
	}
	if registry.Version != 1 {
		return SubjectRegistry{}, fmt.Errorf("unsupported subject registry version %d", registry.Version)
	}
	if len(registry.Subjects) == 0 {
		return SubjectRegistry{}, fmt.Errorf("subject registry is empty")
	}

	factsByID := make(map[string]Fact, len(facts))
	for _, fact := range facts {
		factsByID[fact.ID] = fact
	}
	subjects := make(map[string]bool, len(registry.Subjects))
	for index, binding := range registry.Subjects {
		position := fmt.Sprintf("subjects[%d]", index)
		if !validSubject(binding.Subject) {
			return SubjectRegistry{}, fmt.Errorf("%s: invalid subject %q", position, binding.Subject)
		}
		if subjects[binding.Subject] {
			return SubjectRegistry{}, fmt.Errorf("%s: duplicate subject %q", position, binding.Subject)
		}
		subjects[binding.Subject] = true
		if binding.Domain == "" {
			return SubjectRegistry{}, fmt.Errorf("%s: domain is empty", position)
		}
		if !strings.HasPrefix(binding.Subject, binding.Domain+".") {
			return SubjectRegistry{}, fmt.Errorf(
				"%s: subject %q does not belong to domain %q",
				position, binding.Subject, binding.Domain,
			)
		}
		if len([]rune(binding.Concept)) < 2 {
			return SubjectRegistry{}, fmt.Errorf("%s: concept is too short", position)
		}
		if len(binding.EvidenceIDs) == 0 {
			return SubjectRegistry{}, fmt.Errorf("%s: evidence_ids is empty", position)
		}
		seenEvidence := make(map[string]bool, len(binding.EvidenceIDs))
		for _, evidenceID := range binding.EvidenceIDs {
			if evidenceID == "" {
				return SubjectRegistry{}, fmt.Errorf("%s: evidence id is empty", position)
			}
			if seenEvidence[evidenceID] {
				return SubjectRegistry{}, fmt.Errorf(
					"%s: duplicate evidence id %q", position, evidenceID,
				)
			}
			seenEvidence[evidenceID] = true
			if _, ok := factsByID[evidenceID]; !ok {
				return SubjectRegistry{}, fmt.Errorf(
					"%s: unknown evidence id %q", position, evidenceID,
				)
			}
		}
	}
	return registry, nil
}

// CheckCoverage rejects an output evidence fact that has no subject binding.
func (r SubjectRegistry) CheckCoverage(facts []Fact) error {
	covered := make(map[string]bool)
	for _, binding := range r.Subjects {
		for _, evidenceID := range binding.EvidenceIDs {
			covered[evidenceID] = true
		}
	}
	for _, fact := range facts {
		if !covered[fact.ID] {
			return fmt.Errorf("evidence fact %q has no subject binding", fact.ID)
		}
	}
	return nil
}

//go:embed data/subjects.json
var subjectsJSON []byte

var (
	subjectOnce        sync.Once
	subjectRegistry    SubjectRegistry
	subjectRegistryErr error
)

// LoadSubjectRegistry parses the embedded registry and validates every
// referenced fact against the supplied domain manifests.
func LoadSubjectRegistry(facts []Fact) (SubjectRegistry, error) {
	subjectOnce.Do(func() {
		subjectRegistry, subjectRegistryErr = parseSubjectRegistry(subjectsJSON, facts)
	})
	return subjectRegistry, subjectRegistryErr
}

// NewSubjectEvidence binds one fact to an explicit output subject. The caller
// owns the subject choice; this constructor only enforces the relation contract.
func NewSubjectEvidence(subject string, fact Fact) (SubjectEvidence, error) {
	item := SubjectEvidence{Subject: subject, Evidence: fact.Evidence}
	if err := item.Validate(); err != nil {
		return SubjectEvidence{}, err
	}
	return item, nil
}

// SubjectEvidenceFor converts facts into the output subject relation.
func SubjectEvidenceFor(facts []Fact) ([]SubjectEvidence, error) {
	output := make([]SubjectEvidence, 0, len(facts))
	for _, fact := range facts {
		item := SubjectEvidence{Subject: fact.ID, Evidence: fact.Evidence}
		if err := item.Validate(); err != nil {
			return nil, err
		}
		output = append(output, item)
	}
	return output, nil
}
