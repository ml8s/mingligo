package huangli

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"

	foundevidence "github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/ganzhi"

	"gopkg.in/yaml.v3"
)

var huangDaoStars [12]huangDaoStar
var qingLongStart map[ganzhi.Zhi]ganzhi.Zhi

//go:embed data/jianchu.yaml

var jianchuYAML []byte

//go:embed data/huangdao.json

var huangdaoJSON []byte

//go:embed data/evidence.json

var evidenceJSON []byte

var jianChuCfg jianchuConfig

var (
	loadOnce sync.Once
	loadErr  error
)

var evidenceManifest []foundevidence.Fact

func evidenceFacts(ids ...string) []foundevidence.Fact {
	byID := make(map[string]foundevidence.Fact, len(evidenceManifest))
	for _, fact := range evidenceManifest {
		byID[fact.ID] = fact
	}
	facts := make([]foundevidence.Fact, 0, len(ids))
	for _, id := range ids {
		if fact, ok := byID[id]; ok {
			facts = append(facts, fact)
		}
	}
	return facts
}

// Load parses the embedded huangli tables. Idempotent; call from main/TestMain.

// Load loads and validates the embedded data tables.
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
			{"jianchu", loadJianchu},
			{"huangdao", loadHuangdao},
			{"evidence", loadEvidence},
		} {
			if err := load.fn(); err != nil {
				loadErr = fmt.Errorf("huangli: load %s: %w", load.name, err)
				return
			}
		}
	})
	return loadErr
}

func loadEvidence() error {
	facts, err := foundevidence.Load(evidenceJSON,
		"huangli.jianchu_sequence", "huangli.jianchu_events", "huangli.huangdao_stars",
		"huangli.huangdao_start", "huangli.xi_shen_direction",
		"huangli.cai_shen_direction", "huangli.fu_shen_direction", "huangli.peng_zu",
		"huangli.mansions", "huangli.shi_chen",
	)
	if err != nil {
		return err
	}
	evidenceManifest = facts
	return nil
}

func loadJianchu() error {
	// Parse into anonymous struct — yaml.v3 skips map values with named types.

	var raw struct {
		Jianchu struct {
			Sequence   []string `yaml:"sequence"`
			Provenance struct {
				Sequence   foundevidence.Evidence `yaml:"sequence"`
				Suitable   foundevidence.Evidence `yaml:"suitable"`
				Forbidden  foundevidence.Evidence `yaml:"forbidden"`
				EventRules foundevidence.Evidence `yaml:"event_rules"`
			} `yaml:"provenance"`
			Suitable   map[string][]string `yaml:"suitable"`
			Forbidden  map[string][]string `yaml:"forbidden"`
			EventRules map[string]struct {
				Label     string   `yaml:"label"`
				Suitable  []string `yaml:"suitable"`
				Forbidden []string `yaml:"forbidden"`
			} `yaml:"event_rules"`
		} `yaml:"jianchu"`
	}
	if err := yaml.Unmarshal(jianchuYAML, &raw); err != nil {
		return err
	}

	cfg := raw.Jianchu
	c := &jianChuCfg
	if err := cfg.Provenance.Sequence.Validate(); err != nil {
		return fmt.Errorf("jianchu sequence: %w", err)
	}
	for name, ev := range map[string]foundevidence.Evidence{
		"suitable":    cfg.Provenance.Suitable,
		"forbidden":   cfg.Provenance.Forbidden,
		"event_rules": cfg.Provenance.EventRules,
	} {
		if err := ev.Validate(); err != nil {
			return fmt.Errorf("jianchu %s: %w", name, err)
		}
	}
	c.Provenance = provenance{
		Sequence:   cfg.Provenance.Sequence,
		Suitable:   cfg.Provenance.Suitable,
		Forbidden:  cfg.Provenance.Forbidden,
		EventRules: cfg.Provenance.EventRules,
	}
	seq, err := encodeJianChuList(cfg.Sequence)
	if err != nil {
		return err
	}
	c.Sequence = seq
	c.Suitable = make(map[JianChu][]string, len(cfg.Suitable))
	for k, v := range cfg.Suitable {
		jc, err := encodeJianChu(k)
		if err != nil {
			return err
		}
		c.Suitable[jc] = v
	}
	c.Forbidden = make(map[JianChu][]string, len(cfg.Forbidden))
	for k, v := range cfg.Forbidden {
		jc, err := encodeJianChu(k)
		if err != nil {
			return err
		}
		c.Forbidden[jc] = v
	}

	c.EventRules = make(map[string]eventRule, len(cfg.EventRules)*2)
	for k, v := range cfg.EventRules {
		suitable, err := encodeJianChuList(v.Suitable)
		if err != nil {
			return err
		}
		forbidden, err := encodeJianChuList(v.Forbidden)
		if err != nil {
			return err
		}
		r := eventRule{Label: v.Label, Suitable: suitable, Forbidden: forbidden}
		c.EventRules[k] = r
		c.EventRules[v.Label] = r
	}

	return nil
}

func encodeJianChuList(values []string) ([]JianChu, error) {
	out := make([]JianChu, 0, len(values))
	for _, v := range values {
		jc, err := encodeJianChu(v)
		if err != nil {
			return nil, err
		}
		out = append(out, jc)
	}
	return out, nil
}

func loadHuangdao() error {
	var data struct {
		Stars []struct {
			Name string `json:"name"`
			Path string `json:"path"`
		} `json:"stars"`
		QingLongStart map[string]string `json:"qing_long_start"`
	}
	if err := json.Unmarshal(huangdaoJSON, &data); err != nil {
		return err
	}

	for i, s := range data.Stars {
		huangDaoStars[i] = huangDaoStar{
			Index:    i,
			Name:     s.Name,
			Path:     s.Path,
			Sequence: i,
		}
	}

	qingLongStart = make(map[ganzhi.Zhi]ganzhi.Zhi, len(data.QingLongStart))
	for zhiStr, startStr := range data.QingLongStart {
		zhi, err := ganzhi.EncodeZhi(zhiStr)
		if err != nil {
			return err
		}
		start, err := ganzhi.EncodeZhi(startStr)
		if err != nil {
			return err
		}
		qingLongStart[zhi] = start
	}

	return nil
}
