// Package evidence is the shared provenance language for domain rules.
// It carries no transport, product, or persistence dependency.
package evidence

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Kind identifies whether a rule is classical, sourced modern, compatibility,
// product, or an explicit engine projection. Values are stable wire facts.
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
	// KindEngineModel is an unlabeled implementation convention.
	KindEngineModel Kind = "engine_model"
	// KindProductProjection is a product-level mapping, not a metaphysical rule.
	KindProductProjection Kind = "product_projection"
)

// Evidence is the one provenance value shared by domain packages.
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

// Engine creates a disclosed implementation convention. Scope must name the
// actual condition; it must not imply an external source.
func Engine(scope string) Evidence {
	return Evidence{
		Kind:         KindEngineModel,
		Source:       "MingliGo engine_model：" + scope + "；未取得可核对原文，不标为经典或外部文献",
		ReviewStatus: "disclosed",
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
	case KindEngineModel:
		if e.ReviewStatus != "disclosed" || !strings.HasPrefix(e.Source, "MingliGo engine_model") {
			return fmt.Errorf("engine evidence must be disclosed and prefixed")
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
