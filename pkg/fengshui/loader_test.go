package fengshui

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type mountainRow struct {
	Index    int    `json:"index"`
	Name     string `json:"name"`
	Angle    int    `json:"angle"`
	Wuxing   string `json:"wuxing"`
	YinYang  string `json:"yin_yang"`
	Gua      string `json:"gua"`
	YuanLong string `json:"yuan_long"`
}

type purpleWhiteDoc struct {
	Stars []struct {
		Number int    `json:"number"`
		Color  string `json:"color"`
		Name   string `json:"name"`
		Wuxing string `json:"wuxing"`
	} `json:"stars"`
	FlightOrder []int `json:"flight_order"`
}

func TestParseFengshuiTables_RejectsIncompleteContracts(t *testing.T) {
	raw, err := os.ReadFile("data/mountains24.json")
	if err != nil {
		t.Fatal(err)
	}
	var valid []mountainRow
	if err := json.Unmarshal(raw, &valid); err != nil {
		t.Fatal(err)
	}
	if _, err := parseFengshuiTables(raw, purpleWhiteJSON, evidenceJSON); err != nil {
		t.Fatalf("valid tables: %v", err)
	}

	tests := []struct {
		name  string
		mutFn func([]mountainRow)
		want  string
	}{
		{
			name:  "duplicate index",
			mutFn: func(rows []mountainRow) { rows[1].Index = rows[0].Index },
			want:  "duplicate mountain index 0",
		},
		{
			name:  "duplicate name",
			mutFn: func(rows []mountainRow) { rows[1].Name = rows[0].Name },
			want:  `name "子" is empty or duplicate`,
		},
		{
			name:  "wrong angle",
			mutFn: func(rows []mountainRow) { rows[1].Angle = 20 },
			want:  "mountain \"癸\" angle 20, want 15",
		},
		{
			name:  "invalid gua",
			mutFn: func(rows []mountainRow) { rows[1].Gua = "门" },
			want:  `unknown gua "门"`,
		},
		{
			name:  "invalid yuan long",
			mutFn: func(rows []mountainRow) { rows[1].YuanLong = "test" },
			want:  `unknown yuan_long "test"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := append([]mountainRow(nil), valid...)
			tt.mutFn(rows)
			mutated, err := json.Marshal(rows)
			if err != nil {
				t.Fatal(err)
			}
			_, err = parseFengshuiTables(mutated, purpleWhiteJSON, evidenceJSON)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err=%v, want containing %q", err, tt.want)
			}
		})
	}
}

func TestParsePurpleWhiteTables_RejectsIncompleteContracts(t *testing.T) {
	mountainRaw, err := os.ReadFile("data/mountains24.json")
	if err != nil {
		t.Fatal(err)
	}
	var valid purpleWhiteDoc
	if err := json.Unmarshal(purpleWhiteJSON, &valid); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name  string
		mutFn func(*purpleWhiteDoc)
		want  string
	}{
		{
			name:  "missing star",
			mutFn: func(doc *purpleWhiteDoc) { doc.Stars = doc.Stars[:8] },
			want:  "purple_white stars has 8 rows, want 9",
		},
		{
			name:  "duplicate star",
			mutFn: func(doc *purpleWhiteDoc) { doc.Stars[1].Number = doc.Stars[0].Number },
			want:  "purple_white star number 1 is invalid or duplicate",
		},
		{
			name:  "empty star name",
			mutFn: func(doc *purpleWhiteDoc) { doc.Stars[0].Name = "" },
			want:  "purple_white star 1 has empty color or name",
		},
		{
			name:  "invalid star wuxing",
			mutFn: func(doc *purpleWhiteDoc) { doc.Stars[0].Wuxing = "test" },
			want:  "purple_white star 1:",
		},
		{
			name:  "flight order includes center",
			mutFn: func(doc *purpleWhiteDoc) { doc.FlightOrder[0] = 5 },
			want:  "purple_white flight_order[0]=5 is invalid or duplicate",
		},
		{
			name:  "flight order duplicate",
			mutFn: func(doc *purpleWhiteDoc) { doc.FlightOrder[1] = doc.FlightOrder[0] },
			want:  "purple_white flight_order[1]=6 is invalid or duplicate",
		},
		{
			name:  "flight order wrong length",
			mutFn: func(doc *purpleWhiteDoc) { doc.FlightOrder = doc.FlightOrder[:7] },
			want:  "purple_white flight_order has 7 entries, want 8",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var doc purpleWhiteDoc
			if err := json.Unmarshal(purpleWhiteJSON, &doc); err != nil {
				t.Fatal(err)
			}
			tt.mutFn(&doc)
			mutated, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			_, err = parseFengshuiTables(mountainRaw, mutated, evidenceJSON)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err=%v, want containing %q", err, tt.want)
			}
		})
	}
}
