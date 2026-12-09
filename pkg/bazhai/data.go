package bazhai

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/fengshui"
	"github.com/ml8s/mingligo/pkg/luoshu"
)

//go:embed data/bazhai.json
var bazhaiJSON []byte

//go:embed data/evidence.json
var evidenceJSON []byte

var (
	eightMansionPatterns map[int]dirPattern
	westGroup            map[int]bool
	youxingRatings       map[YouXing]Rating
)

var (
	loadOnce sync.Once
	loadErr  error
)

var evidenceBundle *evidence.Bundle

func evidenceFacts(ids ...string) ([]evidence.Fact, error) {
	return evidenceBundle.Select(ids...)
}

// Load parses the embedded bazhai table and builds the 命卦 table (which reads
// luoshu). Idempotent; call from main/TestMain.
func Load() error {
	loadOnce.Do(func() {
		if err := luoshu.Load(); err != nil {
			loadErr = err
			return
		}
		if err := fengshui.Load(); err != nil {
			loadErr = err
			return
		}
		buildGuaTable()
		if err := loadBazhai(); err != nil {
			loadErr = fmt.Errorf("bazhai: load bazhai: %w", err)
			return
		}
		if err := loadEvidence(); err != nil {
			loadErr = fmt.Errorf("bazhai: load evidence: %w", err)
			return
		}
	})
	return loadErr
}

func loadEvidence() error {
	facts, err := evidence.Load(evidenceJSON,
		"bazhai.ming_gua_formula", "bazhai.east_west_groups",
		"bazhai.you_xing_patterns", "bazhai.you_xing_ratings",
		"bazhai.door_master_stove", "bazhai.annual_purple_white",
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

func loadBazhai() error {
	tables, err := parseBazhaiTables(bazhaiJSON)
	if err != nil {
		return err
	}
	eightMansionPatterns = tables.patterns
	westGroup = tables.westGroup
	youxingRatings = tables.ratings
	return nil
}

// bazhaiTables is the validated, immutable-in-intent view of the embedded
// Eight Mansions tables. Parsing completes before any package globals change.
type bazhaiTables struct {
	patterns  map[int]dirPattern
	westGroup map[int]bool
	ratings   map[YouXing]Rating
}

// parseBazhaiTables is pure so malformed embedded data can be tested without
// poisoning the package-wide loader state.
func parseBazhaiTables(raw []byte) (bazhaiTables, error) {
	var data struct {
		Patterns map[string]struct {
			ShengQi int `json:"sheng_qi"`
			TianYi  int `json:"tian_yi"`
			YanNian int `json:"yan_nian"`
			FuWei   int `json:"fu_wei"`
			HuoHai  int `json:"huo_hai"`
			WuGui   int `json:"wu_gui"`
			LiuSha  int `json:"liu_sha"`
			JueMing int `json:"jue_ming"`
		} `json:"eight_mansion_patterns"`
		WestGroup      []int             `json:"west_group"`
		YouXingRatings map[string]string `json:"youxing_ratings"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		return bazhaiTables{}, fmt.Errorf("parse bazhai: %w", err)
	}

	if len(data.Patterns) != 8 {
		return bazhaiTables{}, fmt.Errorf("eight_mansion_patterns has %d entries, want 8", len(data.Patterns))
	}
	patterns := make(map[int]dirPattern, 8)
	for name, p := range data.Patterns {
		trigram, ok := luoshu.EncodeTrigram(name)
		if !ok {
			return bazhaiTables{}, fmt.Errorf("unknown gua name %q", name)
		}
		num, err := luoshu.TrigramNumber(trigram)
		if err != nil {
			return bazhaiTables{}, fmt.Errorf("gua %q: %w", name, err)
		}
		if !isEightMansionGua(num) {
			return bazhaiTables{}, fmt.Errorf("gua %q has invalid palace %d", name, num)
		}
		if _, exists := patterns[num]; exists {
			return bazhaiTables{}, fmt.Errorf("duplicate gua palace %d", num)
		}
		if p.FuWei != num {
			return bazhaiTables{}, fmt.Errorf("%s 伏位=%d, want its own palace %d", name, p.FuWei, num)
		}
		seen := make(map[int]bool, 8)
		for _, target := range []int{
			p.ShengQi, p.TianYi, p.YanNian, p.FuWei,
			p.HuoHai, p.WuGui, p.LiuSha, p.JueMing,
		} {
			if !isEightMansionGua(target) {
				return bazhaiTables{}, fmt.Errorf("%s has invalid target palace %d", name, target)
			}
			if seen[target] {
				return bazhaiTables{}, fmt.Errorf("%s repeats target palace %d", name, target)
			}
			seen[target] = true
		}
		patterns[num] = dirPattern{
			shengQi: p.ShengQi, tianYi: p.TianYi, yanNian: p.YanNian, fuWei: p.FuWei,
			huoHai: p.HuoHai, wuGui: p.WuGui, liuSha: p.LiuSha, jueMing: p.JueMing,
		}
	}
	westGroup := make(map[int]bool, len(data.WestGroup))
	for _, v := range data.WestGroup {
		if !isEightMansionGua(v) {
			return bazhaiTables{}, fmt.Errorf("west_group has invalid gua palace %d", v)
		}
		if westGroup[v] {
			return bazhaiTables{}, fmt.Errorf("west_group repeats gua palace %d", v)
		}
		westGroup[v] = true
	}
	if len(westGroup) != 4 {
		return bazhaiTables{}, fmt.Errorf("west_group has %d palaces, want 4", len(westGroup))
	}
	// 《八宅明镜·东西四命》 direct core: 坤乾兑艮 are West; the remaining four
	// non-center palaces are East. Pin the canonical partition here so a table
	// typo cannot silently invert every group decision.
	canonicalWest := map[int]bool{2: true, 6: true, 7: true, 8: true}
	for _, num := range []int{1, 2, 3, 4, 6, 7, 8, 9} {
		wantWest := canonicalWest[num]
		if westGroup[num] != wantWest {
			return bazhaiTables{}, fmt.Errorf("west_group=%d, want %t", num, wantWest)
		}
	}

	if len(data.YouXingRatings) != 8 {
		return bazhaiTables{}, fmt.Errorf("youxing_ratings has %d entries, want 8", len(data.YouXingRatings))
	}
	ratings := make(map[YouXing]Rating, len(data.YouXingRatings))
	for name, rating := range data.YouXingRatings {
		star := YouXing(name)
		switch star {
		case YouXingShengQi, YouXingTianYi, YouXingYanNian, YouXingFuWei,
			YouXingHuoHai, YouXingWuGui, YouXingLiuSha, YouXingJueMing:
		default:
			return bazhaiTables{}, fmt.Errorf("unknown youxing %q", name)
		}
		switch Rating(rating) {
		case RatingGreatLucky, RatingLucky, RatingSmallLucky, RatingPlain, RatingBad, RatingGreatBad:
		default:
			return bazhaiTables{}, fmt.Errorf("%s has invalid rating %q", name, rating)
		}
		ratings[star] = Rating(rating)
	}
	return bazhaiTables{patterns: patterns, westGroup: westGroup, ratings: ratings}, nil
}

func isEightMansionGua(num int) bool {
	return num >= 1 && num <= 9 && num != 5
}
