package bazi

import (
	"encoding/json"
	"testing"
)

func TestBaziAtomicInputContractMatrix(t *testing.T) {
	tests := []struct {
		name      string
		schema    func() (json.RawMessage, error)
		required  []string
		forbidden []string
	}{
		{"liunian", LiunianInputSchema, []string{"subject", "standard_time"}, []string{"longitude", "scope"}},
		{"liuyue", LiuyueInputSchema, []string{"subject", "standard_time"}, []string{"longitude", "scope"}},
		{"liuri", LiuriInputSchema, []string{"subject", "standard_time", "longitude"}, []string{"scope"}},
		{"liushi", LiushiInputSchema, []string{"subject", "standard_time", "longitude"}, []string{"scope"}},
		{"xiaoyun", XiaoyunInputSchema, []string{"subject"}, []string{"standard_time", "longitude", "scope"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := tt.schema()
			if err != nil {
				t.Fatalf("input schema: %v", err)
			}
			var document struct {
				Properties           map[string]json.RawMessage `json:"properties"`
				Required             []string                   `json:"required"`
				AdditionalProperties bool                       `json:"additionalProperties"`
			}
			if err := json.Unmarshal(raw, &document); err != nil {
				t.Fatalf("decode schema: %v", err)
			}
			if document.AdditionalProperties {
				t.Fatalf("input schema must close additionalProperties")
			}
			for _, field := range tt.required {
				if _, ok := document.Properties[field]; !ok {
					t.Fatalf("missing required property %q", field)
				}
				found := false
				for _, name := range document.Required {
					if name == field {
						found = true
					}
				}
				if !found {
					t.Fatalf("required %q missing from required list %#v", field, document.Required)
				}
			}
			for _, field := range tt.forbidden {
				if _, ok := document.Properties[field]; ok {
					t.Fatalf("forbidden property %q is exposed", field)
				}
			}
			if _, ok := document.Properties["count"]; !ok {
				t.Fatalf("count is missing")
			}
		})
	}
}

func TestBaziAtomicOutputContractMatrix(t *testing.T) {
	tests := []struct {
		name   string
		root   string
		schema func() (json.RawMessage, error)
	}{
		{"liunian", "liu_nian", LiunianOutputSchema},
		{"liuyue", "liu_yue", LiuyueOutputSchema},
		{"liuri", "liu_ri", LiuriOutputSchema},
		{"liushi", "liu_shi", LiushiOutputSchema},
		{"xiaoyun", "xiao_yun", XiaoyunOutputSchema},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := tt.schema()
			if err != nil {
				t.Fatalf("output schema: %v", err)
			}
			var document struct {
				Properties map[string]struct {
					Type     string `json:"type"`
					MinItems *int   `json:"minItems"`
					MaxItems *int   `json:"maxItems"`
				} `json:"properties"`
				MinProperties *int `json:"minProperties"`
				MaxProperties *int `json:"maxProperties"`
			}
			if err := json.Unmarshal(raw, &document); err != nil {
				t.Fatalf("decode schema: %v", err)
			}
			property, ok := document.Properties[tt.root]
			if !ok {
				t.Fatalf("missing root %q", tt.root)
			}
			if property.Type != "array" || property.MinItems == nil || *property.MinItems < 1 || property.MaxItems == nil {
				t.Fatalf("invalid series schema: %#v", property)
			}
			if document.MinProperties == nil || *document.MinProperties != 1 || document.MaxProperties == nil || *document.MaxProperties != 1 {
				t.Fatalf("output must expose exactly one root: %#v", document)
			}
		})
	}
}
