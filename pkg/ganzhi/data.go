package ganzhi

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

//go:embed data/he_hua.json

var heHuaJSON []byte

//go:embed data/chong_xing_hai.json

var chongXingHaiJSON []byte

//go:embed data/nayin.json

var nayinJSON []byte

//go:embed data/hidden_stems.json

var cangGanJSON []byte

//go:embed data/chang_sheng.json

var lifeStagesJSON []byte

//go:embed data/ren_yuan.json

var renYuanJSON []byte

// NayinTable maps sexagenary index (1-60) to nayin name.
var NayinTable map[int]string

// GanHes, ZhiHes, TripleHeList, TripleHuiList, ChongPairs, XingGroups, and
// HaiPairs hold the relation tables loaded from the embedded JSON files.
var (
	GanHes        []GanHe
	ZhiHes        []ZhiHe
	TripleHeList  []SanHeHui
	TripleHuiList []SanHeHui
	ChongPairs    []ZhiPair
	XingGroups    []Xing
	HaiPairs      []ZhiPair
)

// CangGan holds the hidden (藏干) gan for a zhi.
type CangGan struct {
	Main  *Gan
	Mid   *Gan
	Minor *Gan
}

// Slice returns the three hidden gan as a [3]*Gan for indexed access.
func (h CangGan) Slice() [3]*Gan {
	return [3]*Gan{h.Main, h.Mid, h.Minor}
}

// CangGanTable maps zhi to its hidden gan.
var CangGanTable map[Zhi]CangGan

// ChangShengTable maps gan to the 12 zhi positions for 十二长生.
var ChangShengTable map[Gan][]Zhi

// StageNamesZH is the Chinese names for the 12 life stages.
var StageNamesZH = [12]string{
	"长生", "沐浴", "冠带", "临官", "帝旺",
	"衰", "病", "死", "墓", "绝", "胎", "养",
}

// RenYuanSiLingFenYe is one phase in the 人元司令分野 table.
type RenYuanSiLingFenYe struct {
	Gan     Gan    `json:"gan"`
	GanName string `json:"gan_name"`
	Days    int    `json:"days"`
}

// RenYuanTable maps month zhi to its governing gan phases (人元司令分野).

var renYuanTable map[Zhi][]RenYuanSiLingFenYe

// GanHe describes a 天干五合 pair and its resulting element.
type GanHe struct {
	A, B   Gan
	Result Wuxing
}

// ZhiHe describes a 地支六合 pair and its resulting element.
type ZhiHe struct {
	A, B   Zhi
	Result Wuxing
}

// ZhiPair describes a pair of zhi (used for 六冲, 六害, 暗合, 破).
type ZhiPair struct {
	A, B Zhi
}

// GanPair describes a pair of gan (used for 天干相冲).
type GanPair struct {
	A, B Gan
}

// SanHeHui describes a triple-zhi configuration (三合 or 三会).
type SanHeHui struct {
	Zhi     []Zhi
	Element Wuxing
}

// Xing describes a 相刑 group.
type Xing struct {
	Type XingKind
	Zhi  []Zhi
}

var (
	loadOnce sync.Once
	loadErr  error
)

// Load parses the embedded ganzhi data tables. It is idempotent; call it from
// main (or a test's TestMain) before using the package. It does not call
// os.Exit: the caller decides how to report a failure.

// Load loads and validates the embedded data tables.
func Load() error {
	loadOnce.Do(func() {
		for _, load := range []struct {
			name string
			fn   func() error
		}{
			{"he_hua", loadHeHua},
			{"chong_xing_hai", loadChongXingHai},
			{"nayin", loadNayin},
			{"cang_gan", loadCangGan},
			{"life_stages", loadLifeStages},
			{"ren_yuan", loadRenYuan},
		} {
			if err := load.fn(); err != nil {
				loadErr = fmt.Errorf("ganzhi: load %s: %w", load.name, err)
				return
			}
		}
	})
	return loadErr
}

func parseGan(s string) (Gan, error) {
	g, err := EncodeGan(s)
	if err != nil {
		return 0, fmt.Errorf("ganzhi: embedded data has invalid gan %q: %w", s, err)
	}
	return g, nil
}

func parseZhi(s string) (Zhi, error) {
	z, err := EncodeZhi(s)
	if err != nil {
		return 0, fmt.Errorf("ganzhi: embedded data has invalid zhi %q: %w", s, err)
	}
	return z, nil
}

func parseWuxing(s string) (Wuxing, error) {
	w, err := EncodeWuxing(s)
	if err != nil {
		return 0, fmt.Errorf("ganzhi: embedded data has invalid wuxing %q: %w", s, err)
	}
	return w, nil
}

func loadHeHua() error {
	var cfg struct {
		GanHeCfg struct {
			Pairs [][3]string `json:"pairs"`
		} `json:"stem_he"`
		ZhiHeCfg struct {
			Pairs [][3]string `json:"pairs"`
		} `json:"branch_he"`
		TripleHe []struct {
			Zhi     []string `json:"zhi"`
			Element string   `json:"wuxing"`
		} `json:"triple_he"`
		TripleHui []struct {
			Zhi     []string `json:"zhi"`
			Element string   `json:"wuxing"`
		} `json:"triple_hui"`
	}
	if err := json.Unmarshal(heHuaJSON, &cfg); err != nil {
		return err
	}
	GanHes = make([]GanHe, len(cfg.GanHeCfg.Pairs))
	for i, p := range cfg.GanHeCfg.Pairs {
		a, err := parseGan(p[0])
		if err != nil {
			return err
		}
		b, err := parseGan(p[1])
		if err != nil {
			return err
		}
		result, err := parseWuxing(p[2])
		if err != nil {
			return err
		}
		GanHes[i] = GanHe{A: a, B: b, Result: result}
	}
	ZhiHes = make([]ZhiHe, len(cfg.ZhiHeCfg.Pairs))
	for i, p := range cfg.ZhiHeCfg.Pairs {
		a, err := parseZhi(p[0])
		if err != nil {
			return err
		}
		b, err := parseZhi(p[1])
		if err != nil {
			return err
		}
		result, err := parseWuxing(p[2])
		if err != nil {
			return err
		}
		ZhiHes[i] = ZhiHe{A: a, B: b, Result: result}
	}
	for _, th := range cfg.TripleHe {
		zhi := make([]Zhi, len(th.Zhi))
		for i, s := range th.Zhi {
			z, err := parseZhi(s)
			if err != nil {
				return err
			}
			zhi[i] = z
		}
		element, err := parseWuxing(th.Element)
		if err != nil {
			return err
		}
		TripleHeList = append(TripleHeList, SanHeHui{Zhi: zhi, Element: element})
	}
	for _, th := range cfg.TripleHui {
		zhi := make([]Zhi, len(th.Zhi))
		for i, s := range th.Zhi {
			z, err := parseZhi(s)
			if err != nil {
				return err
			}
			zhi[i] = z
		}
		element, err := parseWuxing(th.Element)
		if err != nil {
			return err
		}
		TripleHuiList = append(TripleHuiList, SanHeHui{Zhi: zhi, Element: element})
	}
	return nil
}

func loadChongXingHai() error {
	var cfg struct {
		Chong struct {
			Pairs [][2]string `json:"pairs"`
		} `json:"chong"`
		Xing []struct {
			Type string   `json:"type"`
			Zhi  []string `json:"zhi"`
		} `json:"xing"`
		Hai struct {
			Pairs [][2]string `json:"pairs"`
		} `json:"hai"`
	}
	if err := json.Unmarshal(chongXingHaiJSON, &cfg); err != nil {
		return err
	}
	ChongPairs = make([]ZhiPair, len(cfg.Chong.Pairs))
	for i, p := range cfg.Chong.Pairs {
		a, err := parseZhi(p[0])
		if err != nil {
			return err
		}
		b, err := parseZhi(p[1])
		if err != nil {
			return err
		}
		ChongPairs[i] = ZhiPair{A: a, B: b}
	}
	for _, x := range cfg.Xing {
		zhi := make([]Zhi, len(x.Zhi))
		for i, s := range x.Zhi {
			z, err := parseZhi(s)
			if err != nil {
				return err
			}
			zhi[i] = z
		}
		xingKind, ok := encodeXingKind(x.Type)
		if !ok {
			return fmt.Errorf("load: unknown xing type %q", x.Type)
		}
		XingGroups = append(XingGroups, Xing{Type: xingKind, Zhi: zhi})
	}
	HaiPairs = make([]ZhiPair, len(cfg.Hai.Pairs))
	for i, p := range cfg.Hai.Pairs {
		a, err := parseZhi(p[0])
		if err != nil {
			return err
		}
		b, err := parseZhi(p[1])
		if err != nil {
			return err
		}
		HaiPairs[i] = ZhiPair{A: a, B: b}
	}
	return nil
}

// --- query functions ---

// -- nayin --

func loadNayin() error {
	var cfg struct {
		Nayin map[int]string `json:"nayin"`
	}
	if err := json.Unmarshal(nayinJSON, &cfg); err != nil {
		return err
	}
	NayinTable = cfg.Nayin
	return nil
}

// NayinLabel returns the NaYin name for a gan-zhi combination.

// NayinLabel returns the 纳音 name for a stem/branch pair.
func NayinLabel(s Gan, b Zhi) string {
	idx := SixtyCycleIndex(s, b)
	if idx < 60 && NayinTable != nil {
		if name, ok := NayinTable[idx]; ok {
			return name
		}
	}
	return "未知"
}

// NayinWuxing extracts the five-element from a nayin name by its last character.

// NayinWuxing returns the 五行 element for a stem/branch pair's 纳音.
func NayinWuxing(nayin string) Wuxing {
	rs := []rune(nayin)
	if len(rs) == 0 {
		return 0
	}
	wx, err := EncodeWuxing(string(rs[len(rs)-1]))
	if err != nil {
		return 0
	}
	return wx
}

// NayinWuxingOf returns the nayin five-element directly from a gan-zhi pair,
// keeping callers on the typed Wuxing symbol without a name roundtrip.

// NayinWuxingOf returns the 纳音 五行 for a 60-cycle index.
func NayinWuxingOf(s Gan, b Zhi) Wuxing {
	return NayinWuxing(NayinLabel(s, b))
}

// -- hidden gan --

func loadCangGan() error {
	var cfg struct {
		Zhi map[string]struct {
			Main  string  `json:"main"`
			Mid   *string `json:"mid"`
			Minor *string `json:"minor"`
		} `json:"zhi"`
	}
	if err := json.Unmarshal(cangGanJSON, &cfg); err != nil {
		return err
	}
	CangGanTable = make(map[Zhi]CangGan, len(cfg.Zhi))
	for k, v := range cfg.Zhi {
		z, err := parseZhi(k)
		if err != nil {
			return err
		}
		mainGan, err := parseGan(v.Main)
		if err != nil {
			return err
		}
		hs := CangGan{Main: &mainGan}
		if v.Mid != nil {
			mg, err := parseGan(*v.Mid)
			if err != nil {
				return err
			}
			hs.Mid = &mg
		}
		if v.Minor != nil {
			mg, err := parseGan(*v.Minor)
			if err != nil {
				return err
			}
			hs.Minor = &mg
		}
		CangGanTable[z] = hs
	}
	return nil
}

func loadLifeStages() error {
	var cfg struct {
		Gan map[string]struct {
			Stages []string `json:"stages"`
		} `json:"gan"`
	}
	if err := json.Unmarshal(lifeStagesJSON, &cfg); err != nil {
		return err
	}
	ChangShengTable = make(map[Gan][]Zhi, len(cfg.Gan))
	for k, v := range cfg.Gan {
		g, err := parseGan(k)
		if err != nil {
			return err
		}
		stages := make([]Zhi, len(v.Stages))
		for i, s := range v.Stages {
			z, err := parseZhi(s)
			if err != nil {
				return err
			}
			stages[i] = z
		}
		ChangShengTable[g] = stages
	}
	return nil
}

// CangGanForZhi returns the hidden gan (藏干) for a zhi.

// CangGanForZhi returns the hidden stems for an earthly branch.
func CangGanForZhi(b Zhi) CangGan {
	if hs, ok := CangGanTable[b]; ok {
		return hs
	}
	return CangGan{}
}

func loadRenYuan() error {
	var cfg struct {
		Months map[string][]struct {
			Gan  string `json:"gan"`
			Days int    `json:"days"`
		} `json:"months"`
	}
	if err := json.Unmarshal(renYuanJSON, &cfg); err != nil {
		return err
	}
	renYuanTable = make(map[Zhi][]RenYuanSiLingFenYe, len(cfg.Months))
	for k, v := range cfg.Months {
		z, err := parseZhi(k)
		if err != nil {
			return err
		}
		phases := make([]RenYuanSiLingFenYe, len(v))
		for i, p := range v {
			g, err := parseGan(p.Gan)
			if err != nil {
				return err
			}
			phases[i] = RenYuanSiLingFenYe{Gan: g, GanName: GanName(g), Days: p.Days}
		}
		renYuanTable[z] = phases
	}
	return nil
}

// RenYuanSiLingFenYeForZhi returns the 人元司令分野 phases for a month zhi.

// RenYuanSiLingFenYeForZhi returns the 人元司令分野 phases for a month branch.
func RenYuanSiLingFenYeForZhi(zhi Zhi) []RenYuanSiLingFenYe {
	if phases, ok := renYuanTable[zhi]; ok {
		return phases
	}
	return nil
}
