// Package evidence includes the stable subject relation used by aggregate
// output views. SubjectEvidence binds provenance to the domain conclusion it
// supports; subject keys are owned by this registry and are not UI labels.
package evidence

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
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

// SubjectOutput names one aggregate output relation. It is stable wire
// vocabulary, not a UI route or product label.
type SubjectOutput string

// Stable aggregate-output IDs shared by domain views, the embedded registry,
// and API schema constraints.
const (
	SubjectOutputBazhaiChart   SubjectOutput = "bazhai.chart"
	SubjectOutputBazhaiLayout  SubjectOutput = "bazhai.layout"
	SubjectOutputHuangliDays   SubjectOutput = "huangli.days"
	SubjectOutputLiuyaoChart   SubjectOutput = "liuyao.chart"
	SubjectOutputQimenChart    SubjectOutput = "qimen.chart"
	SubjectOutputXuankongChart SubjectOutput = "xuankong.chart"
	SubjectOutputXuankongYear  SubjectOutput = "xuankong.liunian"
	SubjectOutputZiweiChart    SubjectOutput = "ziwei.chart"
)

var subjectOutputs = map[SubjectOutput]bool{
	SubjectOutputBazhaiChart:   true,
	SubjectOutputBazhaiLayout:  true,
	SubjectOutputHuangliDays:   true,
	SubjectOutputLiuyaoChart:   true,
	SubjectOutputQimenChart:    true,
	SubjectOutputXuankongChart: true,
	SubjectOutputXuankongYear:  true,
	SubjectOutputZiweiChart:    true,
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
	Kind     string           `json:"kind"`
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

func (b subjectBinding) supportsOutput(output SubjectOutput) bool {
	for _, candidate := range b.Outputs {
		if SubjectOutput(candidate) == output {
			return true
		}
	}
	return false
}

func validSubjectOutput(output SubjectOutput) bool {
	return subjectOutputs[output]
}

func parseSubjectRegistry(data []byte) (subjectRegistry, error) {
	var registry subjectRegistry
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&registry); err != nil {
		return subjectRegistry{}, fmt.Errorf("decode subject registry: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return subjectRegistry{}, fmt.Errorf("decode subject registry: trailing JSON data")
	}
	if registry.Kind != "mingligo-evidence-subject-registry" {
		return subjectRegistry{}, fmt.Errorf("unexpected subject registry kind %q", registry.Kind)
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
			subjectOutput := SubjectOutput(output)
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
			if !validSubjectOutput(subjectOutput) {
				return subjectRegistry{}, fmt.Errorf("%s: unknown output %q", outputPosition, output)
			}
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

func (r subjectRegistry) checkOutputCoverage() error {
	covered := make(map[SubjectOutput]bool, len(subjectOutputs))
	for _, binding := range r.Subjects {
		for _, output := range binding.Outputs {
			covered[SubjectOutput(output)] = true
		}
	}
	for output := range subjectOutputs {
		if !covered[output] {
			return fmt.Errorf("subject registry has no bindings for output %q", output)
		}
	}
	return nil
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
		if subjectRegistryErr == nil {
			subjectRegistryErr = embeddedSubjectRegistry.checkOutputCoverage()
		}
	})
	return embeddedSubjectRegistry, subjectRegistryErr
}

// SubjectKeysForOutput exposes the registry-owned closed subject vocabulary
// for one aggregate output. Transport can publish this as a JSON Schema enum;
// it never exposes registry concepts or product labels.
func SubjectKeysForOutput(output SubjectOutput) ([]string, error) {
	registry, err := loadSubjectRegistry()
	if err != nil {
		return nil, err
	}
	if !validSubjectOutput(output) {
		return nil, fmt.Errorf("unknown aggregate output %q", output)
	}
	keys := make([]string, 0)
	for _, binding := range registry.Subjects {
		if binding.supportsOutput(output) {
			keys = append(keys, binding.Subject)
		}
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("aggregate output %q has no subject keys", output)
	}
	return keys, nil
}

// SubjectEvidenceFor converts output facts into the registry-owned relation for
// one aggregate output. A fact bound to multiple subjects produces one item per
// supported subject; domain fact order is preserved and duplicate facts fail.
func SubjectEvidenceFor(facts []Fact, aggregateOutput SubjectOutput) ([]SubjectEvidence, error) {
	registry, err := loadSubjectRegistry()
	if err != nil {
		return nil, err
	}
	if !validSubjectOutput(aggregateOutput) {
		return nil, fmt.Errorf("unknown aggregate output %q", aggregateOutput)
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
	seenFacts := make(map[string]bool, len(facts))
	for _, fact := range facts {
		if err := fact.Validate(); err != nil {
			return nil, fmt.Errorf("evidence fact %q: %w", fact.ID, err)
		}
		if seenFacts[fact.ID] {
			return nil, fmt.Errorf("duplicate evidence fact %q", fact.ID)
		}
		seenFacts[fact.ID] = true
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
	for evidenceID := range subjectsByEvidence {
		if !seenFacts[evidenceID] {
			return nil, fmt.Errorf(
				"subject binding references missing evidence fact %q for output %q",
				evidenceID, aggregateOutput,
			)
		}
	}
	return output, nil
}
