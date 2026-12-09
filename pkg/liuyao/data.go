package liuyao

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/ganzhi"
)

//go:embed data/hexagrams.json
var hexagramsJSON []byte

//go:embed data/evidence.json
var evidenceJSON []byte

var (
	guaTable   [64]guaMeta
	naGanTable [8][2]ganzhi.Gan // 纳甲天干：[内卦干, 外卦干]（京房：乾内甲外壬、坤内乙外癸，余宫内外同）
	naZhiTable [8][6]ganzhi.Zhi
)

var (
	loadOnce sync.Once
	loadErr  error
)

var evidenceBundle *evidence.Bundle

func evidenceFacts(ids ...string) ([]evidence.Fact, error) {
	return evidenceBundle.Select(ids...)
}

// Load parses the embedded liuyao tables. Idempotent; call from main/TestMain.
func Load() error {
	loadOnce.Do(func() {
		if err := ganzhi.Load(); err != nil {
			loadErr = err
			return
		}
		for _, load := range []struct {
			name string
			fn   func() error
		}{
			{"hexagrams", loadHexagrams},
			{"zhouyi", loadZhouyi},
			{"evidence", loadEvidence},
		} {
			if err := load.fn(); err != nil {
				loadErr = fmt.Errorf("liuyao: load %s: %w", load.name, err)
				return
			}
		}
	})
	return loadErr
}

func loadEvidence() error {
	facts, err := evidence.Load(evidenceJSON,
		"liuyao.casting_contract", "liuyao.palace_and_world", "liuyao.najia",
		"liuyao.zhou_yi_text", "liuyao.tomb_school", "liuyao.timing_candidates",
		"liuyao.yong_shen_selection",
		"liuyao.patterns.xun_kong", "liuyao.patterns.yue_po",
		"liuyao.patterns.fei_fu", "liuyao.patterns.jin_tui",
		"liuyao.patterns.chong_he", "liuyao.patterns.fan_yin",
		"liuyao.patterns.fu_yin", "liuyao.patterns.sui_gui_ru_mu",
		"liuyao.patterns.du_fa_du_jing", "liuyao.patterns.liang_xian",
	)
	if err != nil {
		return err
	}
	bundle, err := evidence.NewBundle(facts)
	if err != nil {
		return err
	}
	evidenceBundle = bundle
	return nil
}

func loadHexagrams() error {
	var data struct {
		Palaces   []string `json:"palaces"`
		Hexagrams []struct {
			Name   string `json:"name"`
			Palace string `json:"gong"`
			ShiPos int    `json:"shi_pos"`
		} `json:"hexagrams"`
		NaGan map[string]any      `json:"na_gan"`
		NaZhi map[string][]string `json:"na_zhi"`
	}
	if err := json.Unmarshal(hexagramsJSON, &data); err != nil {
		return err
	}

	palaceIdx := make(map[string]int, 8)
	for i, name := range data.Palaces {
		palaceIdx[name] = i
	}

	for i, h := range data.Hexagrams {
		pi, ok := palaceIdx[h.Palace]
		if !ok {
			return fmt.Errorf("liuyao: unknown palace %q in hexagram %q", h.Palace, h.Name)
		}
		guaTable[i] = guaMeta{Name: h.Name, PalaceIdx: pi, ShiPos: h.ShiPos}
	}

	for palaceName, ganVal := range data.NaGan {
		pi, ok := palaceIdx[palaceName]
		if !ok {
			return fmt.Errorf("liuyao: unknown palace %q in na_gan", palaceName)
		}
		ganPair, err := parseGanPair(ganVal)
		if err != nil {
			return err
		}
		naGanTable[pi] = ganPair
	}

	for palaceName, zhiNames := range data.NaZhi {
		pi, ok := palaceIdx[palaceName]
		if !ok {
			return fmt.Errorf("liuyao: unknown palace %q in na_zhi", palaceName)
		}
		for j, zn := range zhiNames {
			z, err := ganzhi.EncodeZhi(zn)
			if err != nil {
				return err
			}
			naZhiTable[pi][j] = z
		}
	}

	return nil
}

// parseGanPair parses a palace's 纳甲天干 pair (内卦干, 外卦干).
// JSON 存单干或双干（乾=甲壬、坤=乙癸，余宫单干内外相同）。
func parseGanPair(v interface{}) ([2]ganzhi.Gan, error) {
	var out [2]ganzhi.Gan
	switch t := v.(type) {
	case string:
		g, err := ganzhi.EncodeGan(t)
		if err != nil {
			return out, err
		}
		out = [2]ganzhi.Gan{g, g}
	case []interface{}:
		for i, item := range t {
			name, ok := item.(string)
			if !ok || i >= 2 {
				return out, fmt.Errorf("invalid na_gan entry")
			}
			g, err := ganzhi.EncodeGan(name)
			if err != nil {
				return out, err
			}
			out[i] = g
		}
	default:
		return out, fmt.Errorf("invalid na_gan entry")
	}
	return out, nil
}
