package ganzhi

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/ml8s/mingligo/pkg/evidence"
)

//go:embed data/he_hua.json

var heHuaJSON []byte

//go:embed data/chong_xing_hai.json

var chongXingHaiJSON []byte

//go:embed data/gan_chong.json

var ganChongJSON []byte

//go:embed data/nayin.json

var nayinJSON []byte

//go:embed data/hidden_stems.json

var cangGanJSON []byte

//go:embed data/chang_sheng.json

var lifeStagesJSON []byte

//go:embed data/ren_yuan.json

var renYuanJSON []byte

//go:embed data/evidence.json

var evidenceJSON []byte

// ganZhiTables owns the loaded relation and cycle tables. It is unexported so
// callers cannot mutate shared loader state.
type ganZhiTables struct {
	evidence   *evidence.Bundle
	nayin      map[int]string
	ganHe      []GanHe
	zhiHe      []ZhiHe
	tripleHe   []SanHeHui
	tripleHui  []SanHeHui
	chong      []ZhiPair
	xing       []Xing
	hai        []ZhiPair
	ganChong   []GanPair
	cangGan    map[Zhi]CangGan
	changSheng map[Gan][]Zhi
	renYuan    map[Zhi][]RenYuanSiLingFenYe
}

var tables ganZhiTables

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

// LifeStageName returns the canonical 十二长生 name for index 0-11.
func LifeStageName(index int) (string, error) {
	if index < 0 || index >= len(lifeStageNames) {
		return "", fmt.Errorf("%w: life-stage index %d outside [0,11]", ErrUnknownSymbol, index)
	}
	return lifeStageNames[index], nil
}

// LifeStageNames returns a copy of the canonical 十二长生 names.
func LifeStageNames() []string {
	return append([]string(nil), lifeStageNames[:]...)
}

var lifeStageNames = [12]string{
	"长生", "沐浴", "冠带", "临官", "帝旺",
	"衰", "病", "死", "墓", "绝", "胎", "养",
}

// RenYuanSiLingFenYe is one phase in the 人元司令分野 table.
type RenYuanSiLingFenYe struct {
	Gan     Gan    `json:"gan"`
	GanName string `json:"gan_name"`
	Days    int    `json:"days"`
}

// GanHeTable returns a copy of the 天干五合 rows.
func GanHeTable() []GanHe { return append([]GanHe(nil), tables.ganHe...) }

// ZhiHeTable returns a copy of the 地支六合 rows.
func ZhiHeTable() []ZhiHe { return append([]ZhiHe(nil), tables.zhiHe...) }

// TripleHeTable returns a copy of the 三合 rows.
func TripleHeTable() []SanHeHui { return cloneSanHeHui(tables.tripleHe) }

// TripleHuiTable returns a copy of the 三会 rows.
func TripleHuiTable() []SanHeHui { return cloneSanHeHui(tables.tripleHui) }

// ChongTable returns a copy of the 六冲 rows.
func ChongTable() []ZhiPair { return append([]ZhiPair(nil), tables.chong...) }

// XingTable returns a copy of the 相刑 groups, including copied branch slices.
func XingTable() []Xing {
	out := make([]Xing, len(tables.xing))
	for i, group := range tables.xing {
		out[i] = Xing{Type: group.Type, Zhi: append([]Zhi(nil), group.Zhi...)}
	}
	return out
}

// HaiTable returns a copy of the 六害 rows.
func HaiTable() []ZhiPair { return append([]ZhiPair(nil), tables.hai...) }

// GanChongTable returns a copy of the 天干相冲 rows.
func GanChongTable() []GanPair { return append([]GanPair(nil), tables.ganChong...) }

func cloneSanHeHui(rows []SanHeHui) []SanHeHui {
	out := make([]SanHeHui, len(rows))
	for i, row := range rows {
		out[i] = SanHeHui{Zhi: append([]Zhi(nil), row.Zhi...), Element: row.Element}
	}
	return out
}

// ChangShengStages returns a copy of the twelve branch positions for one stem.
func ChangShengStages(g Gan) ([]Zhi, error) {
	stages, ok := tables.changSheng[g]
	if !ok {
		return nil, fmt.Errorf("%w: unknown life-stage stem %q", ErrUnknownSymbol, g.String())
	}
	return append([]Zhi(nil), stages...), nil
}

// GanHe describes a 天干五合 pair and its resulting element.
type GanHe struct {
	A, B   Gan
	Result Wuxing
}

// ZhiHe describes a 地支六合 pair and its resulting element.
type ZhiHe struct {
	A, B Zhi
	// Result is set only for the five classical five-element transformations.
	Result    Wuxing
	HasResult bool
	// SunMoon marks the separately named 午未 pair in 《钦定协纪辨方书》;
	// the text names 日/月 rather than projecting it into a five-element result.
	SunMoon bool
}

// ZhiPair describes a pair of zhi (used for 六冲, 六害, 破).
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
		tables = ganZhiTables{}
		for _, load := range []struct {
			name string
			fn   func() error
		}{
			{"he_hua", loadHeHua},
			{"chong_xing_hai", loadChongXingHai},
			{"gan_chong", loadGanChong},
			{"nayin", loadNayin},
			{"cang_gan", loadCangGan},
			{"life_stages", loadLifeStages},
			{"ren_yuan", loadRenYuan},
			{"evidence", loadEvidence},
		} {
			if err := load.fn(); err != nil {
				loadErr = fmt.Errorf("ganzhi: load %s: %w", load.name, err)
				tables = ganZhiTables{}
				return
			}
		}
		if err := tables.Validate(); err != nil {
			loadErr = fmt.Errorf("ganzhi: validate: %w", err)
			tables = ganZhiTables{}
			return
		}
	})
	return loadErr
}

// Validate closes the table dimensions before any domain consumes loader state.
func (t ganZhiTables) Validate() error {
	dimension := func(ok bool, name string, got, want int) error {
		if !ok {
			return fmt.Errorf("%s has %d rows, want %d", name, got, want)
		}
		return nil
	}
	if err := dimension(len(t.nayin) == 60, "nayin", len(t.nayin), 60); err != nil {
		return err
	}
	if err := dimension(len(t.ganHe) == 5, "stem he", len(t.ganHe), 5); err != nil {
		return err
	}
	if err := dimension(len(t.zhiHe) == 6, "branch he", len(t.zhiHe), 6); err != nil {
		return err
	}
	if err := dimension(len(t.tripleHe) == 4, "triple he", len(t.tripleHe), 4); err != nil {
		return err
	}
	if err := dimension(len(t.tripleHui) == 4, "triple hui", len(t.tripleHui), 4); err != nil {
		return err
	}
	if err := dimension(len(t.chong) == 6, "chong", len(t.chong), 6); err != nil {
		return err
	}
	if err := dimension(len(t.xing) == 4, "xing", len(t.xing), 4); err != nil {
		return err
	}
	if err := dimension(len(t.hai) == 6, "hai", len(t.hai), 6); err != nil {
		return err
	}
	if err := dimension(len(t.ganChong) == 4, "gan chong", len(t.ganChong), 4); err != nil {
		return err
	}
	if err := dimension(len(t.cangGan) == 12, "hidden stems", len(t.cangGan), 12); err != nil {
		return err
	}
	if err := dimension(len(t.changSheng) == 10, "life stages", len(t.changSheng), 10); err != nil {
		return err
	}
	if err := dimension(len(t.renYuan) == 12, "ren yuan", len(t.renYuan), 12); err != nil {
		return err
	}
	if t.evidence == nil {
		return fmt.Errorf("evidence manifest is empty")
	}
	return nil
}

func parseGan(s string) (Gan, error) {
	g, err := EncodeGan(s)
	if err != nil {
		return 0, fmt.Errorf("ganzhi: embedded data has invalid gan %q: %w", s, err)
	}
	return g, nil
}

var requiredEvidence = []string{
	"ganzhi.stem_he",
	"ganzhi.nayin",
	"ganzhi.triple_he",
	"ganzhi.branch_he_pairs",
	"ganzhi.branch_he_wuxing_projection",
	"ganzhi.branch_he_sun_moon",
	"ganzhi.triple_hui",
	"ganzhi.chong",
	"ganzhi.xing",
	"ganzhi.hai",
	"ganzhi.gan_chong",
	"ganzhi.hidden_stems",
	"ganzhi.hidden_stem_order",
	"ganzhi.ren_yuan_si_ling",
	"ganzhi.chang_sheng",
}

func loadEvidence() error {
	facts, err := evidence.Load(evidenceJSON, requiredEvidence...)
	if err != nil {
		return fmt.Errorf("ganzhi: %w", err)
	}
	bundle, err := evidence.NewBundle(facts)
	if err != nil {
		return fmt.Errorf("ganzhi: evidence bundle: %w", err)
	}
	tables.evidence = bundle
	return nil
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
			Pairs []struct {
				A       string `json:"a"`
				B       string `json:"b"`
				Wuxing  string `json:"wuxing"`
				SunMoon bool   `json:"sun_moon"`
			} `json:"pairs"`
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
	tables.ganHe = make([]GanHe, len(cfg.GanHeCfg.Pairs))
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
		tables.ganHe[i] = GanHe{A: a, B: b, Result: result}
	}
	tables.zhiHe = make([]ZhiHe, len(cfg.ZhiHeCfg.Pairs))
	for i, p := range cfg.ZhiHeCfg.Pairs {
		if p.Wuxing == "" && !p.SunMoon {
			return fmt.Errorf("zhi he %s%s has neither wuxing nor sun-moon designation", p.A, p.B)
		}
		if p.Wuxing != "" && p.SunMoon {
			return fmt.Errorf("zhi he %s%s cannot be both wuxing and sun-moon", p.A, p.B)
		}
		a, err := parseZhi(p.A)
		if err != nil {
			return err
		}
		b, err := parseZhi(p.B)
		if err != nil {
			return err
		}
		var result Wuxing
		if p.Wuxing != "" {
			result, err = parseWuxing(p.Wuxing)
			if err != nil {
				return err
			}
		}
		tables.zhiHe[i] = ZhiHe{
			A: a, B: b, Result: result, HasResult: p.Wuxing != "", SunMoon: p.SunMoon,
		}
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
		tables.tripleHe = append(tables.tripleHe, SanHeHui{Zhi: zhi, Element: element})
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
		tables.tripleHui = append(tables.tripleHui, SanHeHui{Zhi: zhi, Element: element})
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
	tables.chong = make([]ZhiPair, len(cfg.Chong.Pairs))
	for i, p := range cfg.Chong.Pairs {
		a, err := parseZhi(p[0])
		if err != nil {
			return err
		}
		b, err := parseZhi(p[1])
		if err != nil {
			return err
		}
		tables.chong[i] = ZhiPair{A: a, B: b}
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
		tables.xing = append(tables.xing, Xing{Type: xingKind, Zhi: zhi})
	}
	tables.hai = make([]ZhiPair, len(cfg.Hai.Pairs))
	for i, p := range cfg.Hai.Pairs {
		a, err := parseZhi(p[0])
		if err != nil {
			return err
		}
		b, err := parseZhi(p[1])
		if err != nil {
			return err
		}
		tables.hai[i] = ZhiPair{A: a, B: b}
	}
	return nil
}

func loadGanChong() error {
	var cfg struct {
		Pairs [][2]string `json:"pairs"`
	}
	if err := json.Unmarshal(ganChongJSON, &cfg); err != nil {
		return err
	}
	tables.ganChong = make([]GanPair, len(cfg.Pairs))
	for i, p := range cfg.Pairs {
		a, err := parseGan(p[0])
		if err != nil {
			return err
		}
		b, err := parseGan(p[1])
		if err != nil {
			return err
		}
		tables.ganChong[i] = GanPair{A: a, B: b}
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
	tables.nayin = cfg.Nayin
	return nil
}

// NayinLabel returns the NaYin name for a gan-zhi combination.

// NayinLabel returns the 纳音 name for a stem/branch pair.
func NayinLabel(s Gan, b Zhi) string {
	idx := SixtyCycleIndex(s, b)
	if idx >= 0 && idx < 60 && tables.nayin != nil {
		if name, ok := tables.nayin[idx]; ok {
			return name
		}
	}
	return "未知"
}

// NayinRows returns a copy of all 60 甲子纳音 rows.
func NayinRows() map[int]string {
	out := make(map[int]string, len(tables.nayin))
	for idx, name := range tables.nayin {
		out[idx] = name
	}
	return out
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
	tables.cangGan = make(map[Zhi]CangGan, len(cfg.Zhi))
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
		tables.cangGan[z] = hs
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
	tables.changSheng = make(map[Gan][]Zhi, len(cfg.Gan))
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
		tables.changSheng[g] = stages
	}
	return nil
}

// CangGanForZhi returns the hidden gan (藏干) for a zhi.

// CangGanForZhi returns the hidden stems for an earthly branch.
func CangGanForZhi(b Zhi) CangGan {
	if hs, ok := tables.cangGan[b]; ok {
		return cloneCangGan(hs)
	}
	return CangGan{}
}

func cloneCangGan(hs CangGan) CangGan {
	out := CangGan{}
	if hs.Main != nil {
		gan := *hs.Main
		out.Main = &gan
	}
	if hs.Mid != nil {
		gan := *hs.Mid
		out.Mid = &gan
	}
	if hs.Minor != nil {
		gan := *hs.Minor
		out.Minor = &gan
	}
	return out
}

func loadRenYuan() error {
	var cfg struct {
		Months map[string][]struct {
			Gan     string `json:"gan,omitempty"`
			GanName string `json:"gan_name,omitempty"`
			Days    int    `json:"days"`
		} `json:"months"`
	}
	if err := json.Unmarshal(renYuanJSON, &cfg); err != nil {
		return err
	}
	if len(cfg.Months) != 12 {
		return fmt.Errorf("ren yuan has %d months, want 12", len(cfg.Months))
	}
	tables.renYuan = make(map[Zhi][]RenYuanSiLingFenYe, len(cfg.Months))
	for k, v := range cfg.Months {
		z, err := parseZhi(k)
		if err != nil {
			return err
		}
		phases := make([]RenYuanSiLingFenYe, len(v))
		totalDays := 0
		for i, p := range v {
			if p.Days <= 0 {
				return fmt.Errorf("ren yuan %s phase %d days=%d must be positive", ZhiName(z), i, p.Days)
			}
			totalDays += p.Days
			var g Gan
			var name string
			switch {
			case p.Gan != "":
				parsed, err := parseGan(p.Gan)
				if err != nil {
					return err
				}
				if p.GanName != "" && p.GanName != GanName(parsed) {
					return fmt.Errorf("ren yuan %s phase %d: gan_name %q does not match gan %q", ZhiName(z), i, p.GanName, p.Gan)
				}
				g, name = parsed, GanName(parsed)
			case p.GanName != "":
				name = p.GanName
				for _, r := range p.GanName {
					if _, err := parseGan(string(r)); err != nil {
						return fmt.Errorf("ren yuan %s phase %d: composite gan_name %q: %w", ZhiName(z), i, p.GanName, err)
					}
				}
			default:
				return fmt.Errorf("ren yuan %s phase %d has neither gan nor gan_name", ZhiName(z), i)
			}
			phases[i] = RenYuanSiLingFenYe{Gan: g, GanName: name, Days: p.Days}
		}
		if totalDays != 30 {
			return fmt.Errorf("ren yuan %s total days=%d, want 30", ZhiName(z), totalDays)
		}
		tables.renYuan[z] = phases
	}
	return nil
}

// RenYuanSiLingFenYeForZhi returns the 人元司令分野 phases for a month zhi.

// RenYuanSiLingFenYeForZhi returns the 人元司令分野 phases for a month branch.
func RenYuanSiLingFenYeForZhi(zhi Zhi) []RenYuanSiLingFenYe {
	if phases, ok := tables.renYuan[zhi]; ok {
		return append([]RenYuanSiLingFenYe(nil), phases...)
	}
	return nil
}
