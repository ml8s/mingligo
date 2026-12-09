// Package luoshu holds the shared 洛书九宫（后天八卦）知识表：
// 宫号(1-9) ↔ 卦名 ↔ 方位 ↔ 五行，及卦名→宫号。
//
// 数据文件 data/luoshu.json 是单一事实源（engine 知识表统一以 embedded data 维护）。
// 它是风水（八宅 bazhai、玄空 xuankong）与奇门（qimen）共用的术数基础，
// 不归任何单一术数域。飞星（紫白）与 24 山等风水专有表不在此包。
package luoshu

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/ml8s/mingligo/pkg/evidence"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

//go:embed data/luoshu.json
var luoshuJSON []byte

//go:embed data/evidence.json
var evidenceJSON []byte

// Palace is one of the nine Luoshu palaces. Field names/tags are the shared
// wire contract consumed by fengshui, bazhai, xuankong and qimen.
type Palace struct {
	Number    int           `json:"number"`
	Name      string        `json:"name"`
	Direction string        `json:"direction"`
	Element   ganzhi.Wuxing `json:"wuxing"`
	YinYang   string        `json:"yin_yang,omitempty"`
}

var requiredEvidence = []string{
	"luoshu.structure",
	"luoshu.palace_sequence",
	"luoshu.palace_yinyang",
	"luoshu.palace_attributes",
}

// ErrInvalidPalace marks a Luoshu palace number outside [1,9].
var ErrInvalidPalace = errors.New("invalid luoshu palace")

// palaceTable holds all nine palaces indexed by palace number (1-9). It is
// unexported so callers cannot mutate the shared loader state.
var palaceTable [10]Palace
var evidenceBundle *evidence.Bundle

var (
	loadOnce sync.Once
	loadErr  error
)

// Palaces returns a copy of the validated table. Loader state is not exposed.
func Palaces() ([]Palace, error) {
	if err := Load(); err != nil {
		return nil, err
	}
	if evidenceBundle == nil {
		return nil, fmt.Errorf("luoshu evidence bundle is empty")
	}
	return append([]Palace(nil), palaceTable[1:10]...), nil
}

// PalaceByNumber returns the palace for 1-9 and classifies out-of-range input.
func PalaceByNumber(n int) (Palace, error) {
	if err := Load(); err != nil {
		return Palace{}, err
	}
	if n < 1 || n > 9 {
		return Palace{}, fmt.Errorf("%w: %d", ErrInvalidPalace, n)
	}
	return palaceTable[n], nil
}

// PalaceAt returns the palace for 1-9 or the zero value. Use PalaceByNumber
// when an out-of-range selector must be classified as input error.
func PalaceAt(n int) Palace {
	palace, _ := PalaceByNumber(n)
	return palace
}

// Load parses and validates the embedded luoshu table. Idempotent and
// fail-closed; globals are installed only after a complete parse.
func Load() error {
	loadOnce.Do(func() {
		facts, err := evidence.Load(evidenceJSON, requiredEvidence...)
		if err != nil {
			loadErr = fmt.Errorf("luoshu evidence: %w", err)
			return
		}
		bundle, err := evidence.NewBundle(facts)
		if err != nil {
			loadErr = fmt.Errorf("luoshu evidence: %w", err)
			return
		}
		table, err := parseLuoshu(luoshuJSON)
		if err != nil {
			loadErr = fmt.Errorf("luoshu: %w", err)
			return
		}
		palaceTable = table
		evidenceBundle = bundle
	})
	return loadErr
}

func parseLuoshu(raw []byte) ([10]Palace, error) {
	var table [10]Palace
	var rows []struct {
		Number    int    `json:"number"`
		Name      string `json:"name"`
		Direction string `json:"direction"`
		Wuxing    string `json:"wuxing"`
		YinYang   string `json:"yin_yang"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return table, fmt.Errorf("parse data/luoshu.json: %w", err)
	}
	seenNames := make(map[string]bool, 9)
	seenDirections := make(map[string]bool, 9)
	for _, row := range rows {
		if row.Number < 1 || row.Number > 9 {
			return table, fmt.Errorf("palace number %d outside [1,9]", row.Number)
		}
		if table[row.Number] != (Palace{}) {
			return table, fmt.Errorf("duplicate palace number %d", row.Number)
		}
		if row.Name == "" || seenNames[row.Name] {
			return table, fmt.Errorf("palace %d name %q is empty or duplicate", row.Number, row.Name)
		}
		seenNames[row.Name] = true
		if row.Direction == "" || seenDirections[row.Direction] {
			return table, fmt.Errorf("palace %d direction %q is empty or duplicate", row.Number, row.Direction)
		}
		seenDirections[row.Direction] = true
		element, err := ganzhi.EncodeWuxing(row.Wuxing)
		if err != nil {
			return table, fmt.Errorf("palace %d: %w", row.Number, err)
		}
		if row.Number == 5 {
			if row.Name != "中" || row.Direction != "中" || row.YinYang != "" {
				return table, fmt.Errorf("palace 5 must be the empty center")
			}
		} else {
			if _, ok := EncodeTrigram(row.Name); !ok {
				return table, fmt.Errorf("palace %d has invalid trigram %q", row.Number, row.Name)
			}
			if _, err := ganzhi.EncodeYinYang(row.YinYang); err != nil {
				return table, fmt.Errorf("palace %d: %w", row.Number, err)
			}
		}
		table[row.Number] = Palace{
			Number: row.Number, Name: row.Name, Direction: row.Direction,
			Element: element, YinYang: row.YinYang,
		}
	}
	if len(rows) != 9 {
		return table, fmt.Errorf("data has %d palaces, want 9", len(rows))
	}
	return table, nil
}

// TrigramNumber returns the palace number for a Trigram symbol. Unknown
// symbols and loader failures are classified as errors instead of silently
// becoming palace zero.
func TrigramNumber(trigram Trigram) (int, error) {
	if err := Load(); err != nil {
		return 0, fmt.Errorf("luoshu: %w", err)
	}
	if _, ok := EncodeTrigram(string(trigram)); !ok {
		return 0, fmt.Errorf("%w: trigram %q", ErrInvalidPalace, trigram)
	}
	for _, palace := range palaceTable[1:10] {
		if Trigram(palace.Name) == trigram {
			return palace.Number, nil
		}
	}
	return 0, fmt.Errorf("%w: trigram %q", ErrInvalidPalace, trigram)
}
