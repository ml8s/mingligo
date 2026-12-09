package xuankong

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/fengshui"
	"github.com/ml8s/mingligo/pkg/luoshu"
)

//go:embed data/xing_jiahui.json
var xingJiaHuiJSON []byte

//go:embed data/evidence.json
var evidenceJSON []byte

var xingJiaHuiTable map[[2]int]xingJiaHui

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

// Load parses the embedded xuankong tables. Idempotent; call from main/TestMain.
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
		if err := loadXingJiaHui(); err != nil {
			loadErr = fmt.Errorf("xuankong: load xing_jiahui: %w", err)
			return
		}
		if err := loadEvidence(); err != nil {
			loadErr = fmt.Errorf("xuankong: load evidence: %w", err)
			return
		}
	})
	return loadErr
}

func loadEvidence() error {
	facts, err := evidence.Load(evidenceJSON,
		"xuankong.lower_plate_forward", "xuankong.four_situations",
		"xuankong.fu_yin_fan_yin", "xuankong.star_combinations",
		"xuankong.shou_shan_chu_sha",
	)
	if err != nil {
		return err
	}
	evidenceManifest = facts
	return nil
}

func loadXingJiaHui() error {
	var entries []struct {
		Shan    int    `json:"shan"`
		Xiang   int    `json:"xiang"`
		Name    string `json:"name"`
		Meaning string `json:"meaning"`
	}
	if err := json.Unmarshal(xingJiaHuiJSON, &entries); err != nil {
		return err
	}
	xingJiaHuiTable = make(map[[2]int]xingJiaHui, len(entries))
	for _, e := range entries {
		xingJiaHuiTable[[2]int{e.Shan, e.Xiang}] = xingJiaHui{
			ShanNum:  e.Shan,
			XiangNum: e.Xiang,
			Name:     e.Name,
			Meaning:  e.Meaning,
		}
	}
	return nil
}
