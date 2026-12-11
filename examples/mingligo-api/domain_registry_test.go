package main

import (
	"encoding/json"
	"os"
	"testing"
)

type domainDefinition struct {
	SemanticID       string   `json:"semantic_id"`
	Entity           string   `json:"entity"`
	Concept          string   `json:"concept"`
	CanonicalKey     string   `json:"canonical_key"`
	JSONType         string   `json:"json_type"`
	Description      string   `json:"description"`
	ForbiddenAliases []string `json:"forbidden_aliases"`
}

type domainRegistry struct {
	Kind        string             `json:"kind"`
	Version     int                `json:"version"`
	Owner       string             `json:"owner"`
	Definitions []domainDefinition `json:"definitions"`
}

func loadDomainRegistry(t *testing.T) domainRegistry {
	t.Helper()
	raw, err := os.ReadFile("../../docs/domain-registry.json")
	if err != nil {
		t.Fatal(err)
	}
	var registry domainRegistry
	if err := json.Unmarshal(raw, &registry); err != nil {
		t.Fatal(err)
	}
	if registry.Kind != "mingligo-domain-registry" || registry.Version != 1 || registry.Owner != "mingligo" {
		t.Fatalf("invalid registry header: %+v", registry)
	}
	seen := make(map[string]bool)
	for _, definition := range registry.Definitions {
		if definition.SemanticID == "" || definition.Entity == "" || definition.Concept == "" ||
			definition.CanonicalKey == "" || definition.JSONType == "" || definition.Description == "" {
			t.Fatalf("incomplete domain definition: %+v", definition)
		}
		if seen[definition.SemanticID] {
			t.Fatalf("duplicate semantic_id: %s", definition.SemanticID)
		}
		seen[definition.SemanticID] = true
		for _, alias := range definition.ForbiddenAliases {
			if alias == definition.CanonicalKey {
				t.Fatalf("%s: canonical key %q is also forbidden", definition.SemanticID, alias)
			}
		}
	}
	if len(seen) == 0 {
		t.Fatal("domain registry is empty")
	}
	return registry
}

func requireDefinition(t *testing.T, registry domainRegistry, semanticID string) domainDefinition {
	t.Helper()
	for _, definition := range registry.Definitions {
		if definition.SemanticID == semanticID {
			return definition
		}
	}
	t.Fatalf("domain registry missing %s", semanticID)
	return domainDefinition{}
}

func TestDomainRegistryHasUniqueSemanticIDs(t *testing.T) {
	loadDomainRegistry(t)
}

func TestLiuyaoChartAndConflictFactsUseCanonicalKeys(t *testing.T) {
	registry := loadDomainRegistry(t)
	chartDefinition := requireDefinition(t, registry, "liki.domain.liuyao.chart")
	conflictDefinition := requireDefinition(t, registry, "liki.domain.liuyao.conflict_signal.facts")
	if chartDefinition.CanonicalKey != "chart" || conflictDefinition.CanonicalKey != "facts" {
		t.Fatalf("canonical keys changed: chart=%q facts=%q",
			chartDefinition.CanonicalKey, conflictDefinition.CanonicalKey)
	}

	raw, err := os.ReadFile("openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}
	output, ok := document.Components.Schemas["LiuyaoChartOutput"]
	if !ok {
		t.Fatal("openapi missing LiuyaoChartOutput")
	}
	var chartSchema struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(rawJSON(output.Properties["chart"]), &chartSchema); err != nil {
		t.Fatal(err)
	}
	var conflictContainerSchema struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(
		rawJSON(chartSchema.Properties["mao_dun_xin_hao"]), &conflictContainerSchema,
	); err != nil {
		t.Fatal(err)
	}
	var signalsSchema struct {
		Items struct {
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"items"`
	}
	if err := json.Unmarshal(
		rawJSON(conflictContainerSchema.Properties["signals"]), &signalsSchema,
	); err != nil {
		t.Fatal(err)
	}
	conflict := signalsSchema.Items.Properties
	if _, ok := conflict["facts"]; !ok {
		t.Fatal("liuyao conflict signal schema missing canonical facts key")
	}
	if _, ok := conflict["guan_xi"]; ok {
		t.Fatal("liuyao conflict signal schema still uses forbidden guan_xi alias")
	}
}

func rawJSON(raw json.RawMessage) json.RawMessage {
	if raw == nil {
		return json.RawMessage("{}")
	}
	return raw
}
