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

var evidenceManifest []evidence.Fact

func evidenceFacts(ids ...string) []evidence.Fact {
	byID := make(map[string]evidence.Fact, len(evidenceManifest))
	for _, fact := range evidenceManifest {
		byID[fact.ID] = fact
	}
	facts := make([]evidence.Fact, 0, len(ids))
	for _, id := range ids {
		if fact, ok := byID[id]; ok {
			facts = append(facts, fact)
		}
	}
	return facts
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
	evidenceManifest = facts
	return nil
}

func loadBazhai() error {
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
	if err := json.Unmarshal(bazhaiJSON, &data); err != nil {
		return err
	}

	eightMansionPatterns = make(map[int]dirPattern, 8)
	for name, p := range data.Patterns {
		trigram, ok := luoshu.EncodeTrigram(name)
		if !ok {
			return fmt.Errorf("bazhai: unknown gua name %q", name)
		}
		num := luoshu.TrigramNumber(trigram)
		if num == 0 {
			return fmt.Errorf("bazhai: gua %q has no palace", name)
		}
		eightMansionPatterns[num] = dirPattern{
			shengQi: p.ShengQi, tianYi: p.TianYi, yanNian: p.YanNian, fuWei: p.FuWei,
			huoHai: p.HuoHai, wuGui: p.WuGui, liuSha: p.LiuSha, jueMing: p.JueMing,
		}
	}

	westGroup = make(map[int]bool, len(data.WestGroup))
	for _, v := range data.WestGroup {
		westGroup[v] = true
	}

	if len(data.YouXingRatings) != 8 {
		return fmt.Errorf("bazhai: youxing_ratings has %d entries, want 8", len(data.YouXingRatings))
	}
	youxingRatings = make(map[YouXing]Rating, len(data.YouXingRatings))
	for name, rating := range data.YouXingRatings {
		youxingRatings[YouXing(name)] = Rating(rating)
	}

	return nil
}
