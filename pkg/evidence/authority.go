package evidence

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// Status is the authority lifecycle of one fact family. It is an audit
// contract above Evidence and intentionally carries no transport meaning.
type Status string

const (
	// StatusCanonical means the implementation follows the cited rule directly.
	StatusCanonical Status = "canonical"
	// StatusSourcedProjection means a verified source is projected into typed facts.
	StatusSourcedProjection Status = "sourced_projection"
	// StatusCompatibilityProjection keeps a source-library compatibility fact.
	StatusCompatibilityProjection Status = "compatibility_projection"
	// StatusProductProjection is an explicit disclosed product mapping.
	StatusProductProjection Status = "product_projection"
)

// Authority names the single authority for a stable fact family. It does not
// replace Evidence and adds no API field.
type Authority struct {
	Domain        string `json:"domain"`
	FactFamily    string `json:"fact_family"`
	PrimarySource string `json:"primary_source"`
	Status        Status `json:"status"`
	Scope         string `json:"scope"`
	Notes         string `json:"notes,omitempty"`
}

// StatusForKind maps a wire evidence kind to its audit status. The mapping is
// one-to-one by intent so manifest and registry cannot drift silently.
func StatusForKind(kind Kind) (Status, bool) {
	switch kind {
	case KindClassicCore:
		return StatusCanonical, true
	case KindClassicProjection, KindModernCore, KindModernProjection:
		return StatusSourcedProjection, true
	case KindCompatibilityProjection:
		return StatusCompatibilityProjection, true
	case KindProductProjection:
		return StatusProductProjection, true
	default:
		return "", false
	}
}

//go:embed data/authorities.json
var authoritiesJSON []byte

var (
	authorityOnce     sync.Once
	authorityRegistry []Authority
	authorityByFamily map[string]Authority
	authorityErr      error
)

func loadAuthorities() error {
	var authorities []Authority
	if err := json.Unmarshal(authoritiesJSON, &authorities); err != nil {
		return fmt.Errorf("decode authority registry: %w", err)
	}
	if len(authorities) == 0 {
		return fmt.Errorf("authority registry is empty")
	}
	authorityByFamily = make(map[string]Authority, len(authorities))
	for i, authority := range authorities {
		if err := authority.Validate(); err != nil {
			return fmt.Errorf("authority[%d]: %w", i, err)
		}
		if _, exists := authorityByFamily[authority.FactFamily]; exists {
			return fmt.Errorf("duplicate authority fact family %q", authority.FactFamily)
		}
		authorityByFamily[authority.FactFamily] = authority
	}
	authorityRegistry = authorities
	return nil
}

// Authorities returns the immutable audit registry. The slice is copied so
// callers cannot mutate the shared contract.
func Authorities() ([]Authority, error) {
	authorityOnce.Do(func() { authorityErr = loadAuthorities() })
	if authorityErr != nil {
		return nil, authorityErr
	}
	return append([]Authority(nil), authorityRegistry...), nil
}

// AuthorityFor returns the registered authority for a fact family.
func AuthorityFor(factFamily string) (Authority, bool, error) {
	authorityOnce.Do(func() { authorityErr = loadAuthorities() })
	if authorityErr != nil {
		return Authority{}, false, authorityErr
	}
	authority, ok := authorityByFamily[factFamily]
	return authority, ok, nil
}

// Validate enforces source naming and prevents an unverified convention from
// masquerading as a source-backed authority.
func (a Authority) Validate() error {
	switch {
	case a.Domain == "":
		return fmt.Errorf("domain is empty")
	case a.FactFamily == "":
		return fmt.Errorf("fact family is empty")
	case a.PrimarySource == "":
		return fmt.Errorf("primary source is empty")
	case len([]rune(a.Scope)) < 2:
		return fmt.Errorf("scope %q is too short", a.Scope)
	}
	if !strings.HasPrefix(a.FactFamily, a.Domain+".") {
		return fmt.Errorf("fact family %q does not belong to domain %q", a.FactFamily, a.Domain)
	}

	switch a.Status {
	case StatusCanonical:
		if !strings.Contains(a.PrimarySource, "《") || !strings.Contains(a.PrimarySource, "》") {
			return fmt.Errorf("canonical authority %q requires a book source", a.FactFamily)
		}
	case StatusSourcedProjection, StatusCompatibilityProjection:
		if a.PrimarySource == "MingliGo" {
			return fmt.Errorf("sourced authority %q must name an external source", a.FactFamily)
		}
	case StatusProductProjection:
		if a.PrimarySource != "MingliGo" {
			return fmt.Errorf("disclosed authority %q must use MingliGo as source", a.FactFamily)
		}
	default:
		return fmt.Errorf("invalid authority status %q", a.Status)
	}
	return nil
}

// CheckFact binds one loaded manifest fact to its registered authority. It
// rejects both status drift and a row source that the authority does not cover.
func (a Authority) CheckFact(fact Fact) error {
	if fact.ID != a.FactFamily {
		return fmt.Errorf("fact %q is not authority %q", fact.ID, a.FactFamily)
	}
	return a.CheckEvidence(fact.Evidence)
}

// CheckEvidence binds a table row to a registered table-level authority when
// rows have their own stable rule IDs but belong to one audited fact family.
func (a Authority) CheckEvidence(evidence Evidence) error {
	if err := evidence.Validate(); err != nil {
		return err
	}
	wantStatus, ok := StatusForKind(evidence.Kind)
	if !ok {
		return fmt.Errorf("evidence has unmapped kind %q", evidence.Kind)
	}
	if a.Status != wantStatus {
		return fmt.Errorf("evidence status %q does not match authority %q", wantStatus, a.Status)
	}

	switch a.Status {
	case StatusCanonical, StatusCompatibilityProjection:
		covered := evidence.Source == a.PrimarySource
		if a.Status == StatusCanonical && !covered {
			for _, source := range strings.Split(a.PrimarySource, "；") {
				if evidence.Source == source {
					covered = true
					break
				}
			}
		}
		if !covered {
			return fmt.Errorf("evidence source %q is not authority source %q", evidence.Source, a.PrimarySource)
		}
	case StatusSourcedProjection:
		if evidence.Source == a.PrimarySource {
			return nil
		}
		for _, source := range strings.Split(a.PrimarySource, "；") {
			if evidence.Source == source {
				return nil
			}
		}
		return fmt.Errorf("evidence source %q is not covered by authority %q", evidence.Source, a.PrimarySource)
	case StatusProductProjection:
		if evidence.Source != "MingliGo 产品事件简表" {
			return fmt.Errorf("product evidence must use the disclosed MingliGo source")
		}
	}
	return nil
}
