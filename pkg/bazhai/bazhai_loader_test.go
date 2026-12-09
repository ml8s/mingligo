package bazhai

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseBazhaiTables_RejectsIncompleteContracts(t *testing.T) {
	valid := `{
		"eight_mansion_patterns": {
			"坎":{"sheng_qi":4,"tian_yi":3,"yan_nian":9,"fu_wei":1,"huo_hai":7,"wu_gui":8,"liu_sha":6,"jue_ming":2},
			"坤":{"sheng_qi":8,"tian_yi":7,"yan_nian":6,"fu_wei":2,"huo_hai":3,"wu_gui":4,"liu_sha":9,"jue_ming":1},
			"震":{"sheng_qi":9,"tian_yi":1,"yan_nian":4,"fu_wei":3,"huo_hai":2,"wu_gui":6,"liu_sha":8,"jue_ming":7},
			"巽":{"sheng_qi":1,"tian_yi":9,"yan_nian":3,"fu_wei":4,"huo_hai":6,"wu_gui":2,"liu_sha":7,"jue_ming":8},
			"乾":{"sheng_qi":7,"tian_yi":8,"yan_nian":2,"fu_wei":6,"huo_hai":4,"wu_gui":3,"liu_sha":1,"jue_ming":9},
			"兑":{"sheng_qi":6,"tian_yi":2,"yan_nian":8,"fu_wei":7,"huo_hai":1,"wu_gui":9,"liu_sha":4,"jue_ming":3},
			"艮":{"sheng_qi":2,"tian_yi":6,"yan_nian":7,"fu_wei":8,"huo_hai":9,"wu_gui":1,"liu_sha":3,"jue_ming":4},
			"离":{"sheng_qi":3,"tian_yi":4,"yan_nian":1,"fu_wei":9,"huo_hai":8,"wu_gui":7,"liu_sha":2,"jue_ming":6}
		},
		"west_group":[2,6,7,8],
		"youxing_ratings":{"生气":"大吉","天医":"吉","延年":"吉","伏位":"小吉","祸害":"凶","五鬼":"凶","六煞":"凶","绝命":"大凶"}
	}`
	if _, err := parseBazhaiTables([]byte(valid)); err != nil {
		t.Fatalf("valid tables: %v", err)
	}

	tests := []struct {
		name  string
		mutFn func(raw map[string]any)
		want  string
	}{
		{
			name: "missing gua",
			mutFn: func(raw map[string]any) {
				patterns := raw["eight_mansion_patterns"].(map[string]any)
				delete(patterns, "离")
			},
			want: "eight_mansion_patterns has 7 entries",
		},
		{
			name: "center palace target",
			mutFn: func(raw map[string]any) {
				patterns := raw["eight_mansion_patterns"].(map[string]any)
				kan := patterns["坎"].(map[string]any)
				kan["sheng_qi"] = 5
			},
			want: "坎 has invalid target palace 5",
		},
		{
			name: "repeated target",
			mutFn: func(raw map[string]any) {
				patterns := raw["eight_mansion_patterns"].(map[string]any)
				kan := patterns["坎"].(map[string]any)
				kan["tian_yi"] = 4
			},
			want: "坎 repeats target palace 4",
		},
		{
			name: "non-self fu wei",
			mutFn: func(raw map[string]any) {
				patterns := raw["eight_mansion_patterns"].(map[string]any)
				kan := patterns["坎"].(map[string]any)
				kan["fu_wei"] = 4
			},
			want: "坎 伏位=4",
		},
		{
			name: "wrong canonical west group",
			mutFn: func(raw map[string]any) {
				raw["west_group"] = []any{1, 6, 7, 8}
			},
			want: "west_group=1",
		},
		{
			name: "unknown star",
			mutFn: func(raw map[string]any) {
				ratings := raw["youxing_ratings"].(map[string]any)
				delete(ratings, "生气")
				ratings["生气错"] = "大吉"
			},
			want: `unknown youxing "生气错"`,
		},
		{
			name: "invalid rating",
			mutFn: func(raw map[string]any) {
				ratings := raw["youxing_ratings"].(map[string]any)
				ratings["生气"] = "特别吉"
			},
			want: `生气 has invalid rating "特别吉"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var raw map[string]any
			if err := json.Unmarshal([]byte(valid), &raw); err != nil {
				t.Fatal(err)
			}
			tt.mutFn(raw)
			rawJSON, err := json.Marshal(raw)
			if err != nil {
				t.Fatal(err)
			}
			_, err = parseBazhaiTables(rawJSON)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error=%v, want containing %q", err, tt.want)
			}
		})
	}
}
