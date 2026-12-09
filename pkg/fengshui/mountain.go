package fengshui

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/luoshu"
)

// Mountain24 represents one of the 24 directional mountains (二十四山).
// Each mountain spans 15° of the compass (360° / 24 = 15°).
// Attribute fields are domain symbols; text is produced only at the boundary.
type Mountain24 struct {
	Index    int            `json:"index"` // 0-23, starting from 子=0°
	Name     string         `json:"name"`  // 24山标识（查表 key，不参与运算）
	Angle    int            `json:"angle"` // degrees, 0-345 in 15° steps
	Element  ganzhi.Wuxing  `json:"wuxing"`
	YinYang  ganzhi.YinYang `json:"-"`
	Trigram  luoshu.Trigram `json:"-"`
	YuanLong YuanLong       `json:"-"`
}

//go:embed data/mountains24.json

var mountains24JSON []byte

//go:embed data/evidence.json

var evidenceJSON []byte

//go:embed data/purple_white.json

var purpleWhiteJSON []byte

var (
	loadOnce sync.Once
	loadErr  error

	mountains24Table [24]Mountain24
	evidenceBundle   *evidence.Bundle
	starTable        [10]FlyingStar
	luoshuFlyOrder   [8]int
)

// ErrInvalidMountain marks a 24-mountain index outside the closed domain.
var ErrInvalidMountain = errors.New("invalid 24-mountain index")

// Mountains24 returns a copy of the validated 24-mountain table. The domain
// never exposes its mutable loader state.
func Mountains24() ([]Mountain24, error) {
	if err := Load(); err != nil {
		return nil, err
	}
	out := append([]Mountain24(nil), mountains24Table[:]...)
	return out, nil
}

// MountainByIndex returns one validated mountain. Out-of-range input yields a
// closed-domain error instead of indexing loader state.
func MountainByIndex(index int) (Mountain24, error) {
	if err := Load(); err != nil {
		return Mountain24{}, err
	}
	if index < 0 || index >= len(mountains24Table) {
		return Mountain24{}, fmt.Errorf("%w: index %d outside [0,23]", ErrInvalidMountain, index)
	}
	return mountains24Table[index], nil
}

// MountainAt returns one validated mountain. Out-of-range input returns the
// closed-domain zero value; callers that need to classify input errors should
// use MountainByIndex.
func MountainAt(index int) Mountain24 {
	mountain, _ := MountainByIndex(index)
	return mountain
}

// Load parses and validates the embedded tables (idempotent, fail-closed).
// Globals are replaced only after all directional tables and the evidence
// manifest are complete.
func Load() error {
	loadOnce.Do(func() {
		if err := luoshu.Load(); err != nil {
			loadErr = fmt.Errorf("fengshui: luoshu: %w", err)
			return
		}
		tables, err := parseFengshuiTables(mountains24JSON, purpleWhiteJSON, evidenceJSON)
		if err != nil {
			loadErr = fmt.Errorf("fengshui: %w", err)
			return
		}
		mountains24Table = tables.mountains
		starTable = tables.stars
		luoshuFlyOrder = tables.flightOrder
		bundle, err := evidence.NewBundle(tables.evidence)
		if err != nil {
			loadErr = fmt.Errorf("fengshui: evidence: %w", err)
			return
		}
		evidenceBundle = bundle
	})
	return loadErr
}

// fengshuiTables is a complete, validated loader state. Building it in a pure
// parser allows malformed-table tests without poisoning package globals.
type fengshuiTables struct {
	mountains   [24]Mountain24
	stars       [10]FlyingStar
	flightOrder [8]int
	evidence    []evidence.Fact
}

func parseFengshuiTables(mountainRaw, purpleWhiteRaw, evidenceRaw []byte) (fengshuiTables, error) {
	var rows []struct {
		Index    int    `json:"index"`
		Name     string `json:"name"`
		Angle    int    `json:"angle"`
		Wuxing   string `json:"wuxing"`
		YinYang  string `json:"yin_yang"`
		Gua      string `json:"gua"`
		YuanLong string `json:"yuan_long"`
	}
	if err := json.Unmarshal(mountainRaw, &rows); err != nil {
		return fengshuiTables{}, fmt.Errorf("parse mountains24: %w", err)
	}
	var tables fengshuiTables
	seenNames := make(map[string]bool, 24)
	for _, row := range rows {
		if row.Index < 0 || row.Index >= 24 {
			return fengshuiTables{}, fmt.Errorf("mountain index %d outside [0,23]", row.Index)
		}
		if tables.mountains[row.Index] != (Mountain24{}) {
			return fengshuiTables{}, fmt.Errorf("duplicate mountain index %d", row.Index)
		}
		if row.Name == "" || seenNames[row.Name] {
			return fengshuiTables{}, fmt.Errorf("mountain name %q is empty or duplicate", row.Name)
		}
		seenNames[row.Name] = true
		if row.Angle != row.Index*15 {
			return fengshuiTables{}, fmt.Errorf("mountain %q angle %d, want %d", row.Name, row.Angle, row.Index*15)
		}
		elem, err := ganzhi.EncodeWuxing(row.Wuxing)
		if err != nil {
			return fengshuiTables{}, fmt.Errorf("mountain %s unknown wuxing %q", row.Name, row.Wuxing)
		}
		yinYang, err := ganzhi.EncodeYinYang(row.YinYang)
		if err != nil {
			return fengshuiTables{}, fmt.Errorf("mountain %s: %w", row.Name, err)
		}
		trigram, ok := luoshu.EncodeTrigram(row.Gua)
		if !ok {
			return fengshuiTables{}, fmt.Errorf("mountain %s unknown gua %q", row.Name, row.Gua)
		}
		yuanLong, ok := encodeYuanLong(row.YuanLong)
		if !ok {
			return fengshuiTables{}, fmt.Errorf("mountain %s unknown yuan_long %q", row.Name, row.YuanLong)
		}
		tables.mountains[row.Index] = Mountain24{
			Index:    row.Index,
			Name:     row.Name,
			Angle:    row.Angle,
			Element:  elem,
			YinYang:  yinYang,
			Trigram:  trigram,
			YuanLong: yuanLong,
		}
	}
	if len(rows) != 24 {
		return fengshuiTables{}, fmt.Errorf("mountains24 has %d rows, want 24", len(rows))
	}
	var purpleWhite struct {
		Stars []struct {
			Number int    `json:"number"`
			Color  string `json:"color"`
			Name   string `json:"name"`
			Wuxing string `json:"wuxing"`
		} `json:"stars"`
		FlightOrder []int `json:"flight_order"`
	}
	if err := json.Unmarshal(purpleWhiteRaw, &purpleWhite); err != nil {
		return fengshuiTables{}, fmt.Errorf("parse purple_white: %w", err)
	}
	if len(purpleWhite.Stars) != 9 {
		return fengshuiTables{}, fmt.Errorf("purple_white stars has %d rows, want 9", len(purpleWhite.Stars))
	}
	seenStars := make(map[int]bool, 9)
	for _, row := range purpleWhite.Stars {
		if row.Number < 1 || row.Number > 9 || seenStars[row.Number] {
			return fengshuiTables{}, fmt.Errorf("purple_white star number %d is invalid or duplicate", row.Number)
		}
		seenStars[row.Number] = true
		if row.Color == "" || row.Name == "" {
			return fengshuiTables{}, fmt.Errorf("purple_white star %d has empty color or name", row.Number)
		}
		element, err := ganzhi.EncodeWuxing(row.Wuxing)
		if err != nil {
			return fengshuiTables{}, fmt.Errorf("purple_white star %d: %w", row.Number, err)
		}
		tables.stars[row.Number] = FlyingStar{
			Number: row.Number, Color: row.Color, Name: row.Name, Element: element,
		}
	}
	if len(purpleWhite.FlightOrder) != 8 {
		return fengshuiTables{}, fmt.Errorf("purple_white flight_order has %d entries, want 8", len(purpleWhite.FlightOrder))
	}
	seenPalaces := make(map[int]bool, 8)
	for i, palace := range purpleWhite.FlightOrder {
		if palace < 1 || palace > 9 || palace == 5 || seenPalaces[palace] {
			return fengshuiTables{}, fmt.Errorf("purple_white flight_order[%d]=%d is invalid or duplicate", i, palace)
		}
		seenPalaces[palace] = true
		tables.flightOrder[i] = palace
	}
	requiredEvidence := []string{
		"fengshui.annual_purple_white",
		"fengshui.mountains24_sequence",
		"fengshui.mountains24_gua_groups",
		"fengshui.mountains24_yin_yang",
		"fengshui.mountains24_yuan_long",
		"fengshui.mountains24_angles",
		"fengshui.purple_white_stars",
		"fengshui.purple_white_flight_order",
	}
	facts, err := evidence.Load(evidenceRaw, requiredEvidence...)
	if err != nil {
		return fengshuiTables{}, fmt.Errorf("evidence: %w", err)
	}
	tables.evidence = facts
	return tables, nil
}

func annualEvidence() (evidence.Fact, error) {
	if err := Load(); err != nil {
		return evidence.Fact{}, err
	}
	return evidenceBundle.Fact("fengshui.annual_purple_white")
}
