package ziwei

import (
	"encoding/json"
	"testing"
)

func TestZiweiAtomicInputContractMatrix(t *testing.T) {
	tests := []struct {
		name      string
		schema    func() (json.RawMessage, error)
		required  []string
		forbidden []string
	}{
		{"liunian", LiunianInputSchema, []string{"subject", "standard_time"}, []string{"longitude", "scope"}},
		{"liuyue", LiuyueInputSchema, []string{"subject", "standard_time"}, []string{"longitude", "scope"}},
		{"liuri", LiuriInputSchema, []string{"subject", "standard_time"}, []string{"longitude", "scope"}},
		{"liushi", LiushiInputSchema, []string{"subject", "standard_time", "longitude"}, []string{"scope"}},
		{"xiaoxian", XiaoxianInputSchema, []string{"subject", "standard_time"}, []string{"longitude", "scope"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := tt.schema()
			if err != nil {
				t.Fatalf("input schema: %v", err)
			}
			var document struct {
				Properties   map[string]json.RawMessage `json:"properties"`
				Required     []string                   `json:"required"`
				HasOpenShape bool                       `json:"additionalProperties"`
			}
			if err := json.Unmarshal(raw, &document); err != nil {
				t.Fatalf("decode schema: %v", err)
			}
			if document.HasOpenShape {
				t.Fatalf("input schema must close additionalProperties")
			}
			for _, field := range tt.required {
				if _, ok := document.Properties[field]; !ok {
					t.Fatalf("missing required property %q", field)
				}
			}
			for _, field := range tt.forbidden {
				if _, ok := document.Properties[field]; ok {
					t.Fatalf("forbidden property %q is exposed", field)
				}
			}
		})
	}
}
