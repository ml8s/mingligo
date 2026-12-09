// Package evidence is the shared provenance language for domain rules.
// It carries no transport, product, or persistence dependency.
package evidence

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Kind identifies whether a rule is classical, sourced modern, compatibility,
// or a product projection. Values are stable wire facts.
type Kind string

const (
	// KindClassicCore means the implementation condition follows the quoted rule.
	KindClassicCore Kind = "classic_core"
	// KindClassicProjection projects a cited rule into a typed domain fact.
	KindClassicProjection Kind = "classic_projection"
	// KindModernCore is a sourced modern rule.
	KindModernCore Kind = "modern_core"
	// KindModernProjection projects a sourced modern convention.
	KindModernProjection Kind = "modern_projection"
	// KindCompatibilityProjection records a source-library compatibility fact.
	KindCompatibilityProjection Kind = "compatibility_projection"
	// KindProductProjection is a product-level mapping, not a metaphysical rule.
	KindProductProjection Kind = "product_projection"
)

// Evidence is the one provenance value shared by domain packages. Domain
// aliases must not redefine the wire shape; they may only add stricter
// domain-specific validation for their own fact families.
type Evidence struct {
	Kind         Kind   `json:"basis_kind" yaml:"basis_kind"`
	Source       string `json:"basis_source" yaml:"source"`
	Chapter      string `json:"basis_chapter,omitempty" yaml:"basis_chapter,omitempty"`
	Quote        string `json:"basis_quote,omitempty" yaml:"quote,omitempty"`
	ReviewStatus string `json:"review_status" yaml:"review_status"`
}

// Fact binds table/rule provenance to a stable domain identifier.
type Fact struct {
	ID       string   `json:"id" yaml:"id"`
	Evidence Evidence `json:"evidence" yaml:"evidence"`
}

// ClassicCore creates a verified direct classic rule.
func ClassicCore(source, chapter, quote string) Evidence {
	return Evidence{
		Kind: KindClassicCore, Source: source, Chapter: chapter,
		Quote: quote, ReviewStatus: "verified",
	}
}

// ClassicProjection creates a verified projection of a cited classic rule.
func ClassicProjection(source, chapter, quote string) Evidence {
	return Evidence{
		Kind: KindClassicProjection, Source: source, Chapter: chapter,
		Quote: quote, ReviewStatus: "verified",
	}
}

// ModernProjection creates a verified projection of a named modern source.
func ModernProjection(source, scope, quote string) Evidence {
	return Evidence{
		Kind: KindModernProjection, Source: source,
		Quote: scope + "；" + quote, ReviewStatus: "verified",
	}
}

// CompatibilityProjection creates a verified source-library compatibility fact.
func CompatibilityProjection(source, scope string) Evidence {
	return Evidence{
		Kind: KindCompatibilityProjection, Source: source,
		Quote: scope, ReviewStatus: "verified",
	}
}

// Product creates a disclosed product mapping.
func Product(scope string) Evidence {
	return Evidence{
		Kind:         KindProductProjection,
		Source:       "MingliGo 产品事件简表",
		Quote:        scope,
		ReviewStatus: "disclosed",
	}
}

// Validate enforces the evidence contract at loader/output boundaries.
func (e Evidence) Validate() error {
	switch e.Kind {
	case KindClassicCore, KindClassicProjection, KindModernCore, KindModernProjection:
		if e.ReviewStatus != "verified" || e.Source == "" || e.Quote == "" {
			return fmt.Errorf("sourced evidence %q requires verified source and quote", e.Kind)
		}
		if (e.Kind == KindClassicCore || e.Kind == KindClassicProjection) &&
			(e.Chapter == "" || !strings.Contains(e.Source, "《") || !strings.Contains(e.Source, "》")) {
			return fmt.Errorf("classic evidence requires chapter and book source")
		}
	case KindCompatibilityProjection:
		if e.ReviewStatus != "verified" || e.Source == "" || e.Quote == "" {
			return fmt.Errorf("compatibility evidence requires verified source and scope")
		}
	case KindProductProjection:
		if e.ReviewStatus != "disclosed" || e.Source != "MingliGo 产品事件简表" {
			return fmt.Errorf("product evidence must be disclosed product projection")
		}
	default:
		return fmt.Errorf("invalid evidence kind %q", e.Kind)
	}
	return nil
}

// Validate validates the bound identifier and evidence.
func (f Fact) Validate() error {
	if f.ID == "" {
		return fmt.Errorf("evidence id is empty")
	}
	return f.Evidence.Validate()
}

// Load parses and validates an embedded evidence manifest. It rejects
// duplicate ids and fails closed when a domain-required id is absent.
func Load(data []byte, required ...string) ([]Fact, error) {
	var facts []Fact
	if err := json.Unmarshal(data, &facts); err != nil {
		return nil, fmt.Errorf("decode evidence manifest: %w", err)
	}
	seen := make(map[string]bool, len(facts))
	for i := range facts {
		if err := facts[i].Validate(); err != nil {
			return nil, fmt.Errorf("evidence[%d]: %w", i, err)
		}
		if seen[facts[i].ID] {
			return nil, fmt.Errorf("duplicate evidence id %q", facts[i].ID)
		}
		seen[facts[i].ID] = true
	}
	for _, id := range required {
		if !seen[id] {
			return nil, fmt.Errorf("missing required evidence id %q", id)
		}
	}
	return facts, nil
}

// Bundle is an immutable, indexed view of one domain's validated evidence
// manifest. Domains select facts through it so an unknown ID cannot silently
// disappear from output.
type Bundle struct {
	facts []Fact
	byID  map[string]Fact
}

// NewBundle validates and indexes a loaded manifest.
func NewBundle(facts []Fact) (*Bundle, error) {
	bundle := &Bundle{
		facts: append([]Fact(nil), facts...),
		byID:  make(map[string]Fact, len(facts)),
	}
	for i, fact := range bundle.facts {
		if err := fact.Validate(); err != nil {
			return nil, fmt.Errorf("evidence[%d]: %w", i, err)
		}
		if _, exists := bundle.byID[fact.ID]; exists {
			return nil, fmt.Errorf("duplicate evidence id %q", fact.ID)
		}
		bundle.byID[fact.ID] = fact
	}
	return bundle, nil
}

// Facts returns a copy of the complete manifest in loader order.
func (b *Bundle) Facts() []Fact {
	if b == nil {
		return nil
	}
	return append([]Fact(nil), b.facts...)
}

// Fact returns one manifest fact by stable ID.
func (b *Bundle) Fact(id string) (Fact, error) {
	if b == nil {
		return Fact{}, fmt.Errorf("evidence bundle is empty")
	}
	fact, ok := b.byID[id]
	if !ok {
		return Fact{}, fmt.Errorf("unknown evidence id %q", id)
	}
	return fact, nil
}

// Select returns facts in caller order and rejects every missing ID.
func (b *Bundle) Select(ids ...string) ([]Fact, error) {
	if b == nil {
		return nil, fmt.Errorf("evidence bundle is empty")
	}
	facts := make([]Fact, 0, len(ids))
	for _, id := range ids {
		fact, err := b.Fact(id)
		if err != nil {
			return nil, err
		}
		facts = append(facts, fact)
	}
	return facts, nil
}
