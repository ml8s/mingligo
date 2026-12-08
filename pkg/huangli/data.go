package huangli

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/ml8s/mingligo/pkg/ganzhi"

	"gopkg.in/yaml.v3"
)

var huangDaoStars [12]huangDaoStar
var qingLongStart map[ganzhi.Zhi]ganzhi.Zhi

//go:embed data/jianchu.yaml

var jianchuYAML []byte

//go:embed data/huangdao.json

var huangdaoJSON []byte

var jianChuCfg jianchuConfig

var (
	loadOnce sync.Once
	loadErr  error
)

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
		} {
			if err := load.fn(); err != nil {
				loadErr = fmt.Errorf("huangli: load %s: %w", load.name, err)
				return
			}
		}
	})
	return loadErr
}

func loadJianchu() error {
	// Parse into anonymous struct — yaml.v3 skips map values with named types.

	var raw struct {
		Jianchu struct {
			Sequence   []string `yaml:"sequence"`
			Provenance struct {
				Sequence   evidence `yaml:"sequence"`
				Suitable   evidence `yaml:"suitable"`
				Forbidden  evidence `yaml:"forbidden"`
				EventRules evidence `yaml:"event_rules"`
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
	if cfg.Provenance.Sequence.BasisKind != "classic_core" {
		return fmt.Errorf("jianchu sequence basis_kind = %q, want classic_core", cfg.Provenance.Sequence.BasisKind)
	}
	if cfg.Provenance.Sequence.Source == "" || cfg.Provenance.Sequence.Quote == "" {
		return fmt.Errorf("jianchu sequence classic_core evidence is incomplete")
	}
	for name, ev := range map[string]evidence{
		"suitable":    cfg.Provenance.Suitable,
		"forbidden":   cfg.Provenance.Forbidden,
		"event_rules": cfg.Provenance.EventRules,
	} {
		if ev.BasisKind != "product_projection" {
			return fmt.Errorf("jianchu %s basis_kind = %q, want product_projection", name, ev.BasisKind)
		}
		if ev.Source == "" {
			return fmt.Errorf("jianchu %s product_projection source is empty", name)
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
