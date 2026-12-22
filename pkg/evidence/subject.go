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
type subjectBinding struct {
	Subject     string   `json:"subject"`
	Domain      string   `json:"domain"`
	Concept     string   `json:"concept"`
	EvidenceIDs []string `json:"evidence_ids"`
	// Outputs names the aggregate relations that deliberately render this
	// subject. A subject is never leaked into every output merely because its
	// fact exists in the domain.
	Outputs []string `json:"outputs"`
}

// SubjectRegistry is a reviewable relation contract between domain conclusions
// and audited evidence facts.
type subjectRegistry struct {
	Version  int              `json:"version"`
	Subjects []subjectBinding `json:"subjects"`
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

func (b subjectBinding) supportsOutput(output string) bool {
	for _, candidate := range b.Outputs {
		if candidate == output {
			return true
		}
	}
	return false
}

func parseSubjectRegistry(data []byte) (subjectRegistry, error) {
	var registry subjectRegistry
	if err := json.Unmarshal(data, &registry); err != nil {
		return subjectRegistry{}, fmt.Errorf("decode subject registry: %w", err)
	}
	if registry.Version != 1 {
		return subjectRegistry{}, fmt.Errorf("unsupported subject registry version %d", registry.Version)
	}
	if len(registry.Subjects) == 0 {
		return subjectRegistry{}, fmt.Errorf("subject registry is empty")
	}

	subjects := make(map[string]bool, len(registry.Subjects))
	for index, binding := range registry.Subjects {
		position := fmt.Sprintf("subjects[%d]", index)
		if !validSubject(binding.Subject) {
			return subjectRegistry{}, fmt.Errorf("%s: invalid subject %q", position, binding.Subject)
		}
		if subjects[binding.Subject] {
			return subjectRegistry{}, fmt.Errorf("%s: duplicate subject %q", position, binding.Subject)
		}
		subjects[binding.Subject] = true
		if binding.Domain == "" {
			return subjectRegistry{}, fmt.Errorf("%s: domain is empty", position)
		}
		if !strings.HasPrefix(binding.Subject, binding.Domain+".") {
			return subjectRegistry{}, fmt.Errorf(
				"%s: subject %q does not belong to domain %q",
				position, binding.Subject, binding.Domain,
			)
		}
		if len([]rune(binding.Concept)) < 2 {
			return subjectRegistry{}, fmt.Errorf("%s: concept is too short", position)
		}
		if len(binding.EvidenceIDs) == 0 {
			return subjectRegistry{}, fmt.Errorf("%s: evidence_ids is empty", position)
		}
		if len(binding.Outputs) == 0 {
			return subjectRegistry{}, fmt.Errorf("%s: outputs is empty", position)
		}
		seenOutputs := make(map[string]bool, len(binding.Outputs))
		for _, output := range binding.Outputs {
			outputPosition := fmt.Sprintf("%s.outputs", position)
			if !validSubject(output) {
				return subjectRegistry{}, fmt.Errorf("%s: invalid output %q", outputPosition, output)
			}
			if seenOutputs[output] {
				return subjectRegistry{}, fmt.Errorf(
					"%s: duplicate output %q", outputPosition, output,
				)
			}
			seenOutputs[output] = true
		}
		seenEvidence := make(map[string]bool, len(binding.EvidenceIDs))
		for _, evidenceID := range binding.EvidenceIDs {
			if evidenceID == "" {
				return subjectRegistry{}, fmt.Errorf("%s: evidence id is empty", position)
			}
			if seenEvidence[evidenceID] {
				return subjectRegistry{}, fmt.Errorf(
					"%s: duplicate evidence id %q", position, evidenceID,
				)
			}
			seenEvidence[evidenceID] = true
			if !strings.HasPrefix(evidenceID, binding.Domain+".") {
				return subjectRegistry{}, fmt.Errorf(
					"%s: evidence id %q does not belong to domain %q",
					position, evidenceID, binding.Domain,
				)
			}
		}
	}
	return registry, nil
}

//go:embed data/subjects.json
var subjectsJSON []byte

var (
	subjectOnce             sync.Once
	embeddedSubjectRegistry subjectRegistry
	subjectRegistryErr      error
)

func loadSubjectRegistry() (subjectRegistry, error) {
	subjectOnce.Do(func() {
		embeddedSubjectRegistry, subjectRegistryErr = parseSubjectRegistry(subjectsJSON)
	})
	return embeddedSubjectRegistry, subjectRegistryErr
}

// SubjectEvidenceFor converts output facts into the registry-owned relation for
// one aggregate output. A fact bound to multiple subjects produces one item per
// supported subject, preserving registry order.
func SubjectEvidenceFor(facts []Fact, aggregateOutput string) ([]SubjectEvidence, error) {
	registry, err := loadSubjectRegistry()
	if err != nil {
		return nil, err
	}
	subjectsByEvidence := make(map[string][]subjectBinding, len(registry.Subjects))
	for _, binding := range registry.Subjects {
		if !binding.supportsOutput(aggregateOutput) {
			continue
		}
		for _, evidenceID := range binding.EvidenceIDs {
			subjectsByEvidence[evidenceID] = append(
				subjectsByEvidence[evidenceID], binding,
			)
		}
	}

	output := make([]SubjectEvidence, 0, len(facts))
	for _, fact := range facts {
		if err := fact.Validate(); err != nil {
			return nil, fmt.Errorf("evidence fact %q: %w", fact.ID, err)
		}
		bindings := subjectsByEvidence[fact.ID]
		if len(bindings) == 0 {
			return nil, fmt.Errorf("evidence fact %q has no subject binding", fact.ID)
		}
		for _, binding := range bindings {
			item := SubjectEvidence{
				Subject:  binding.Subject,
				Evidence: fact.Evidence,
			}
			if err := item.Validate(); err != nil {
				return nil, fmt.Errorf("evidence fact %q: %w", fact.ID, err)
			}
			output = append(output, item)
		}
	}
	return output, nil
}
