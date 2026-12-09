package bazi

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

//go:embed data/tiaohou.json

var tiaohouJSON []byte

//go:embed data/tiaohou_conditions.json

var tiaohouConditionsJSON []byte

//go:embed data/shensha.json

var shenshaJSON []byte

//go:embed data/shensha_provenance.json

var shenshaProvenanceJSON []byte

//go:embed data/ride_rigui.json

var rideRiguiJSON []byte

//go:embed data/kui_gang.json

var kuiGangJSON []byte

//go:embed data/self_he.json

var selfHeJSON []byte

//go:embed data/san_qi.json

var sanQiJSON []byte

//go:embed data/ten_god_strength_rules.json

var tenGodStrengthRulesJSON []byte

//go:embed data/yongji_rules.json

var yongjiRulesJSON []byte

//go:embed data/geju_rules.json

var gejuRulesJSON []byte

//go:embed data/xiaoyun_rules.json

var xiaoyunRulesJSON []byte

// ClassicEvidence is a machine-checkable citation for a rule projected from a
// classical text. Data loaders must reject entries without this contract.
type ClassicEvidence struct {
	Kind         string `json:"basis_kind"`
	Source       string `json:"basis_source"`
	Chapter      string `json:"basis_chapter"`
	Quote        string `json:"basis_quote"`
	ReviewStatus string `json:"review_status"`
}

// TiaoHouEvidence is row-level provenance for a 调候 primary/secondary choice.
type TiaoHouEvidence = ClassicEvidence

type tiaohouEntry struct {
	primary            ganzhi.Gan
	secondary          ganzhi.Gan
	secondaryCondition string
	evidence           TiaoHouEvidence
}

var lookupTiaohou map[tiaohouKey]tiaohouEntry

var lookupTiaohouConditions map[tiaohouKey][]tiaohouConditionRule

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
			{"tiaohou", loadTiaohou},
			{"tiaohou_conditions", loadTiaohouConditions},
			{"shensha", loadShensha},
			{"shensha_provenance", loadShenshaProvenance},
			{"ride_rigui", loadRideRigui},
			{"kui_gang", loadKuiGang},
			{"self_he", loadSelfHe},
			{"san_qi", loadSanQi},
			{"ten_god_strength_rules", loadTenGodStrengthRules},
			{"yongji_rules", loadYongJiRules},
			{"geju_rules", loadGeJuRules},
			{"xiaoyun_rules", loadXiaoYunRules},
			{"strength_rules", loadStrengthRules},
			{"congge_rules", loadCongGeRules},
		} {
			if err := load.fn(); err != nil {
				loadErr = fmt.Errorf("bazi: load %s: %w", load.name, err)
				return
			}
		}
	})
	return loadErr
}

var (
	loadOnce sync.Once
	loadErr  error
)

type xiaoYunRule struct {
	StartGan  int
	StartZhi  int
	Direction int // +1 顺行、-1 逆行
}

type xiaoYunSchool struct {
	Rules map[string]xiaoYunRule
	Basis ClassicEvidence
}

var xiaoYunRules map[string]xiaoYunSchool

var (
	riDeEvidence    ClassicEvidence
	riGuiEvidence   ClassicEvidence
	kuiGangEvidence ClassicEvidence
	kuiGangSet      map[[2]int]bool
	selfHeEvidence  ClassicEvidence
	selfHeSet       map[[2]int]bool
)

var (
	sanQiEvidence    ClassicEvidence
	sanQiPatternSets map[SanQiKind][3]ganzhi.Gan
)

func loadSanQi() error {
	var raw struct {
		Patterns []struct {
			Kind string   `json:"kind"`
			Gans []string `json:"gans"`
		} `json:"patterns"`
		ClassicEvidence
	}
	if err := json.Unmarshal(sanQiJSON, &raw); err != nil {
		return fmt.Errorf("unmarshal san_qi.json: %w", err)
	}
	if raw.Kind != "classic_core" || raw.ReviewStatus != "verified" {
		return fmt.Errorf("san qi kind/status=%q/%q", raw.Kind, raw.ReviewStatus)
	}
	if raw.Source != "《渊海子平》" || raw.Chapter == "" || raw.Quote == "" {
		return fmt.Errorf("san qi evidence incomplete: %+v", raw.ClassicEvidence)
	}
	if len(raw.Patterns) != 3 {
		return fmt.Errorf("san qi patterns=%d, want 3", len(raw.Patterns))
	}
	wantKinds := map[string]SanQiKind{
		"天上": sanQiTianShang,
		"地下": sanQiDiXia,
		"人中": sanQiRenZhong,
	}
	seenKinds := make(map[SanQiKind]bool, 3)
	sanQiPatternSets = make(map[SanQiKind][3]ganzhi.Gan, 3)
	for _, item := range raw.Patterns {
		kind, ok := wantKinds[item.Kind]
		if !ok || seenKinds[kind] {
			return fmt.Errorf("san qi pattern kind %q missing or duplicated", item.Kind)
		}
		if len(item.Gans) != 3 {
			return fmt.Errorf("san qi pattern %s has %d gans, want 3", item.Kind, len(item.Gans))
		}
		var gans [3]ganzhi.Gan
		for i, value := range item.Gans {
			gan, err := ganzhi.EncodeGan(value)
			if err != nil {
				return fmt.Errorf("san qi pattern %s gan %q: %w", item.Kind, value, err)
			}
			gans[i] = gan
		}
		sanQiPatternSets[kind] = gans
		seenKinds[kind] = true
	}
	if len(seenKinds) != 3 {
		return fmt.Errorf("san qi patterns=%d, want 3 kinds", len(seenKinds))
	}
	sanQiEvidence = raw.ClassicEvidence
	return nil
}

type classicDayPairTable struct {
	Pairs [][]string `json:"pairs"`
	ClassicEvidence
}

func parseClassicDayPairs(name string, table classicDayPairTable, expected int) (map[[2]int]bool, error) {
	if table.Kind != "classic_core" || table.ReviewStatus != "verified" {
		return nil, fmt.Errorf("%s kind/status=%q/%q, want classic_core/verified", name, table.Kind, table.ReviewStatus)
	}
	if table.Source != "《三命通会》" || table.Chapter == "" || table.Quote == "" {
		return nil, fmt.Errorf("%s evidence incomplete: %+v", name, table.ClassicEvidence)
	}
	if len(table.Pairs) != expected {
		return nil, fmt.Errorf("%s pairs=%d, want %d", name, len(table.Pairs), expected)
	}
	out := make(map[[2]int]bool, len(table.Pairs))
	for _, pair := range table.Pairs {
		if len(pair) != 2 {
			return nil, fmt.Errorf("%s pair %v is not gan/zhi", name, pair)
		}
		gan, err := ganzhi.EncodeGan(pair[0])
		if err != nil {
			return nil, fmt.Errorf("%s gan %q: %w", name, pair[0], err)
		}
		zhi, err := ganzhi.EncodeZhi(pair[1])
		if err != nil {
			return nil, fmt.Errorf("%s zhi %q: %w", name, pair[1], err)
		}
		key := [2]int{int(gan), int(zhi)}
		if out[key] {
			return nil, fmt.Errorf("%s duplicate pair %v", name, pair)
		}
		out[key] = true
	}
	return out, nil
}

func loadClassicDayPairs(name string, jsonBytes []byte, expected int) (map[[2]int]bool, ClassicEvidence, error) {
	var data classicDayPairTable
	if err := json.Unmarshal(jsonBytes, &data); err != nil {
		return nil, ClassicEvidence{}, fmt.Errorf("unmarshal %s.json: %w", name, err)
	}
	out, err := parseClassicDayPairs(name, data, expected)
	if err != nil {
		return nil, ClassicEvidence{}, err
	}
	return out, data.ClassicEvidence, nil
}

func loadKuiGang() error {
	pairs, evidence, err := loadClassicDayPairs("kui_gang", kuiGangJSON, 4)
	if err != nil {
		return err
	}
	kuiGangSet = pairs
	kuiGangEvidence = evidence
	return nil
}

func loadSelfHe() error {
	pairs, evidence, err := loadClassicDayPairs("self_he", selfHeJSON, 6)
	if err != nil {
		return err
	}
	selfHeSet = pairs
	selfHeEvidence = evidence
	return nil
}

func loadXiaoYunRules() error {
	var raw map[string]struct {
		Rules map[string]struct {
			Start     string `json:"start"`
			Direction string `json:"direction"`
		} `json:"rules"`
		ClassicEvidence
	}
	if err := json.Unmarshal(xiaoyunRulesJSON, &raw); err != nil {
		return fmt.Errorf("unmarshal xiaoyun_rules.json: %w", err)
	}

	wantSchools := map[string]bool{"san_ming_tong_hui": false, "xing_ping_hui_hai": false}
	wantSources := map[string]string{
		"san_ming_tong_hui": "《三命通会》",
		"xing_ping_hui_hai": "《星平会海》",
	}
	xiaoYunRules = make(map[string]xiaoYunSchool, len(wantSchools))
	for school, item := range raw {
		if _, ok := wantSchools[school]; !ok {
			return fmt.Errorf("unknown xiaoyun school %q", school)
		}
		wantSchools[school] = true
		if item.Kind != "classic_core" || item.ReviewStatus != "verified" {
			return fmt.Errorf("xiaoyun school %s kind/status=%q/%q", school, item.Kind, item.ReviewStatus)
		}
		if item.Source != wantSources[school] || item.Chapter == "" || item.Quote == "" {
			return fmt.Errorf("xiaoyun school %s evidence incomplete", school)
		}
		rules := make(map[string]xiaoYunRule, 2)
		for _, key := range []string{"male", "female"} {
			rawRule, ok := item.Rules[key]
			if !ok {
				return fmt.Errorf("xiaoyun school %s missing %s rule", school, key)
			}
			dir := 0
			switch school {
			case "san_ming_tong_hui":
				if rawRule.Start != "丙寅" && rawRule.Start != "壬申" {
					return fmt.Errorf("xiaoyun san_ming start %q", rawRule.Start)
				}
				switch rawRule.Direction {
				case "forward":
					dir = 1
				case "backward":
					dir = -1
				}
			case "xing_ping_hui_hai":
				if rawRule.Start != "时柱" || rawRule.Direction != map[string]string{
					"male":   "yang_year_forward",
					"female": "yang_year_backward",
				}[key] {
					return fmt.Errorf("xiaoyun xing_ping rule %s/%s", key, rawRule.Direction)
				}
				dir = map[string]int{"male": 1, "female": -1}[key]
			}
			if dir == 0 {
				return fmt.Errorf("xiaoyun school %s invalid direction %q", school, rawRule.Direction)
			}
			runes := []rune(rawRule.Start)
			if school == "san_ming_tong_hui" {
				gan, err := ganzhi.EncodeGan(string(runes[0]))
				if err != nil {
					return err
				}
				zhi, err := ganzhi.EncodeZhi(string(runes[1]))
				if err != nil {
					return err
				}
				rules[key] = xiaoYunRule{StartGan: int(gan), StartZhi: int(zhi), Direction: dir}
				continue
			}
			// Time-pillar start is resolved from the chart; only direction is table data.
			rules[key] = xiaoYunRule{Direction: dir}
		}
		xiaoYunRules[school] = xiaoYunSchool{Rules: rules, Basis: item.ClassicEvidence}
	}
	for school, seen := range wantSchools {
		if !seen {
			return fmt.Errorf("xiaoyun missing school %q", school)
		}
	}
	return nil
}

// geJuPattern 格局规则（《子平真诠》）：格神十神 → 格名与顺逆用。

type geJuPattern struct {
	Name  GeJuKind
	Usage string
	Basis ClassicEvidence
}

var geJuRules map[ganzhi.ShiShen]geJuPattern

var geJuEvidence ClassicEvidence

func loadGeJuRules() error {
	var raw struct {
		ClassicEvidence
		Patterns []struct {
			ShiShen string `json:"shishen"`
			Name    string `json:"name"`
			Usage   string `json:"usage"`
		} `json:"patterns"`
	}
	if err := json.Unmarshal(gejuRulesJSON, &raw); err != nil {
		return fmt.Errorf("unmarshal geju_rules.json: %w", err)
	}
	if raw.Kind != "classic_projection" || raw.ReviewStatus != "verified" {
		return fmt.Errorf("geju basis kind/status=%q/%q, want classic_projection/verified", raw.Kind, raw.ReviewStatus)
	}
	if raw.Source != "《子平真诠》" || raw.Chapter == "" || raw.Quote == "" {
		return fmt.Errorf("geju evidence incomplete: %+v", raw.ClassicEvidence)
	}
	geJuRules = make(map[ganzhi.ShiShen]geJuPattern, len(raw.Patterns))
	for _, p := range raw.Patterns {
		ss, err := ganzhi.EncodeShiShen(p.ShiShen)
		if err != nil {
			return fmt.Errorf("invalid geju shishen %q: %w", p.ShiShen, err)
		}
		kind, ok := encodeGeJuKind(p.Name)
		if !ok {
			return fmt.Errorf("invalid geju name %q", p.Name)
		}
		geJuRules[ss] = geJuPattern{Name: kind, Usage: p.Usage, Basis: raw.ClassicEvidence}
	}
	geJuEvidence = raw.ClassicEvidence
	return nil
}

// yongJiRule 扶抑喜忌规则（《子平真诠》）：身强/身弱 → 用/喜/忌的五行关系。

type yongJiRule struct {
	Yong      RelationKind
	Xi        RelationKind
	Ji        RelationKind
	RuleBasis RuleProvenance
}

var yongJiRules map[StrengthLevel]yongJiRule

func loadYongJiRules() error {
	var raw []struct {
		Strength     string `json:"strength"`
		Yong         string `json:"yong"`
		Xi           string `json:"xi"`
		Ji           string `json:"ji"`
		Basis        string `json:"basis"`
		BasisKind    string `json:"basis_kind"`
		BasisSource  string `json:"basis_source"`
		ReviewStatus string `json:"review_status"`
	}
	if err := json.Unmarshal(yongjiRulesJSON, &raw); err != nil {
		return fmt.Errorf("unmarshal yongji_rules.json: %w", err)
	}
	yongJiRules = make(map[StrengthLevel]yongJiRule, len(raw))
	for _, r := range raw {
		strength, ok := encodeStrengthLevel(r.Strength)
		if !ok {
			return fmt.Errorf("invalid yongji strength %q", r.Strength)
		}
		yong, ok := encodeRelationKind(r.Yong)
		if !ok {
			return fmt.Errorf("invalid yongji yong %q", r.Yong)
		}
		xi, ok := encodeRelationKind(r.Xi)
		if !ok {
			return fmt.Errorf("invalid yongji xi %q", r.Xi)
		}
		ji, ok := encodeRelationKind(r.Ji)
		if !ok {
			return fmt.Errorf("invalid yongji ji %q", r.Ji)
		}
		provenance := RuleProvenance{Kind: r.BasisKind, Source: r.BasisSource, ReviewStatus: r.ReviewStatus}
		if err := validateRuleProvenance(provenance); err != nil {
			return fmt.Errorf("yongji strength %q: %w", r.Strength, err)
		}
		yongJiRules[strength] = yongJiRule{Yong: yong, Xi: xi, Ji: ji, RuleBasis: provenance}
	}
	return nil
}

// tenGodStrengthRule 十神强度判定规则（《子平真诠》旺衰强弱）。
// 省略的字段为任意；season 取 element 的季节旺弱（strong/weak）。

type tenGodStrengthRule struct {
	Rule        int
	Kind        string
	Season      *bool
	Transparent *bool
	Rooted      *bool
	Source      string
	RuleBasis   RuleProvenance
}

var tenGodStrengthRules []tenGodStrengthRule

func loadTenGodStrengthRules() error {
	var raw []struct {
		Rule         int    `json:"rule"`
		Kind         string `json:"kind"`
		Season       string `json:"season,omitempty"`
		Transparent  bool   `json:"transparent,omitempty"`
		Rooted       bool   `json:"rooted,omitempty"`
		Source       string `json:"source"`
		BasisKind    string `json:"basis_kind"`
		BasisSource  string `json:"basis_source"`
		ReviewStatus string `json:"review_status"`
	}
	if err := json.Unmarshal(tenGodStrengthRulesJSON, &raw); err != nil {
		return fmt.Errorf("unmarshal ten_god_strength_rules.json: %w", err)
	}
	tenGodStrengthRules = make([]tenGodStrengthRule, 0, len(raw))
	for _, r := range raw {
		provenance := RuleProvenance{Kind: r.BasisKind, Source: r.BasisSource, ReviewStatus: r.ReviewStatus}
		if err := validateRuleProvenance(provenance); err != nil {
			return fmt.Errorf("ten god strength rule %d: %w", r.Rule, err)
		}
		rule := tenGodStrengthRule{Rule: r.Rule, Kind: r.Kind, Source: r.Source, RuleBasis: provenance}
		switch r.Season {
		case "strong":
			rule.Season = boolPtr(true)
		case "weak":
			rule.Season = boolPtr(false)
		}
		rule.Transparent = boolPtr(r.Transparent)
		rule.Rooted = boolPtr(r.Rooted)
		tenGodStrengthRules = append(tenGodStrengthRules, rule)
	}
	return nil
}

func boolPtr(v bool) *bool { return &v }

func loadTiaohou() error {
	var entries []struct {
		RiYuan             string `json:"ri_yuan"`
		MonthBranch        string `json:"month_branch"`
		Primary            string `json:"primary"`
		Secondary          string `json:"secondary"`
		SecondaryCondition string `json:"secondary_condition,omitempty"`
		TiaoHouEvidence
	}
	if err := json.Unmarshal(tiaohouJSON, &entries); err != nil {
		return err
	}
	if len(entries) != 120 {
		return fmt.Errorf("tiaohou entries = %d, want 120", len(entries))
	}
	lookupTiaohou = make(map[tiaohouKey]tiaohouEntry, len(entries))
	for _, e := range entries {
		dm, err := ganzhi.EncodeGan(e.RiYuan)
		if err != nil {
			return err
		}
		mb, err := ganzhi.EncodeZhi(e.MonthBranch)
		if err != nil {
			return err
		}
		pri, err := ganzhi.EncodeGan(e.Primary)
		if err != nil {
			return err
		}
		var sec ganzhi.Gan
		if e.Secondary != "" {
			sec, err = ganzhi.EncodeGan(e.Secondary)
			if err != nil {
				return err
			}
		}
		if sec != 0 && sec == pri {
			return fmt.Errorf("tiaohou %s%s primary and secondary are both %s", e.RiYuan, e.MonthBranch, e.Primary)
		}
		switch e.Kind {
		case "classic_core", "classic_projection":
			if e.ReviewStatus != "verified" {
				return fmt.Errorf("tiaohou %s%s classic evidence is %q, want verified", e.RiYuan, e.MonthBranch, e.ReviewStatus)
			}
			if !strings.Contains(e.Source, "窮通寶鑑") && !strings.Contains(e.Source, "穷通宝鉴") {
				return fmt.Errorf("tiaohou %s%s classic source = %q", e.RiYuan, e.MonthBranch, e.Source)
			}
			if e.Chapter == "" || len([]rune(e.Quote)) < 4 {
				return fmt.Errorf("tiaohou %s%s classic evidence requires chapter and quote", e.RiYuan, e.MonthBranch)
			}
		case "engine_model":
			if !strings.HasPrefix(e.Source, "MingliGo engine_model") {
				return fmt.Errorf("tiaohou %s%s engine source = %q", e.RiYuan, e.MonthBranch, e.Source)
			}
			if e.ReviewStatus != "disclosed" {
				return fmt.Errorf("tiaohou %s%s engine evidence is %q, want disclosed", e.RiYuan, e.MonthBranch, e.ReviewStatus)
			}
		default:
			return fmt.Errorf("tiaohou %s%s invalid basis_kind %q", e.RiYuan, e.MonthBranch, e.Kind)
		}
		key := tiaohouKey{int(dm), int(mb)}
		if _, exists := lookupTiaohou[key]; exists {
			return fmt.Errorf("tiaohou duplicate key %s%s", e.RiYuan, e.MonthBranch)
		}
		lookupTiaohou[tiaohouKey{int(dm), int(mb)}] = tiaohouEntry{
			primary:            pri,
			secondary:          sec,
			secondaryCondition: e.SecondaryCondition,
			evidence:           e.TiaoHouEvidence,
		}
	}
	return nil
}

func loadTiaohouConditions() error {
	var raw []rawTiaohouCondition
	decoder := json.NewDecoder(bytes.NewReader(tiaohouConditionsJSON))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&raw); err != nil {
		return err
	}
	lookupTiaohouConditions = make(map[tiaohouKey][]tiaohouConditionRule)
	seen := make(map[string]bool)
	for _, item := range raw {
		if item.ID == "" || seen[item.ID] {
			return fmt.Errorf("tiaohou condition id %q missing or duplicated", item.ID)
		}
		seen[item.ID] = true
		dm, err := ganzhi.EncodeGan(item.RiYuan)
		if err != nil {
			return err
		}
		mb, err := ganzhi.EncodeZhi(item.MonthBranch)
		if err != nil {
			return err
		}
		if _, ok := lookupTiaohou[tiaohouKey{int(dm), int(mb)}]; !ok {
			return fmt.Errorf("tiaohou condition %q has no base row", item.ID)
		}
		spec, err := decodeTiaohouConditionSpec(item)
		if err != nil {
			return fmt.Errorf("tiaohou condition %q: %w", item.ID, err)
		}
		pri, err := ganzhi.EncodeGan(item.Primary)
		if err != nil {
			return err
		}
		var sec ganzhi.Gan
		if item.Secondary != "" {
			sec, err = ganzhi.EncodeGan(item.Secondary)
			if err != nil {
				return err
			}
		}
		if sec != 0 && sec == pri {
			return fmt.Errorf("tiaohou condition %q primary and secondary are both %s", item.ID, item.Primary)
		}
		if item.Priority <= 0 {
			return fmt.Errorf("tiaohou condition %q priority = %d, want positive", item.ID, item.Priority)
		}
		if !spec.transparent.includeSelf {
			for _, stems := range [][]ganzhi.Gan{
				spec.transparent.any, spec.transparent.all,
			} {
				for _, stem := range stems {
					if stem == dm {
						return fmt.Errorf(
							"tiaohou condition %q uses non_self scope but lists day master %s",
							item.ID, item.RiYuan,
						)
					}
				}
			}
			for _, minimum := range spec.transparent.minimum {
				for _, stem := range minimum.gans {
					if stem == dm {
						return fmt.Errorf(
							"tiaohou condition %q uses non_self scope but counts day master %s",
							item.ID, item.RiYuan,
						)
					}
				}
			}
		}
		if item.ReviewStatus != "verified" ||
			(!strings.Contains(item.Source, "窮通寶鑑") && !strings.Contains(item.Source, "穷通宝鉴") ||
				item.Chapter == "" || len([]rune(item.Quote)) < 4) {
			return fmt.Errorf("tiaohou condition %q requires verified classic evidence", item.ID)
		}
		key := tiaohouKey{int(dm), int(mb)}
		lookupTiaohouConditions[key] = append(lookupTiaohouConditions[key], tiaohouConditionRule{
			id:                 item.ID,
			priority:           item.Priority,
			condition:          spec,
			primary:            pri,
			secondary:          sec,
			secondaryCondition: item.SecondaryCondition,
			evidence:           item.TiaoHouEvidence,
		})
	}
	for _, rules := range lookupTiaohouConditions {
		sort.Slice(rules, func(i, j int) bool {
			if rules[i].priority != rules[j].priority {
				return rules[i].priority > rules[j].priority
			}
			return rules[i].id < rules[j].id
		})
	}
	return nil
}

func loadShensha() error {
	var data struct {
		Triad       map[string]map[string]string   `json:"triad"`
		GanSingle   map[string]map[string]string   `json:"stem_single"`
		GanMulti    map[string]map[string][]string `json:"stem_multi"`
		ZhiSingle   map[string]map[string]string   `json:"branch_single"`
		MonthGroups map[string]map[string]struct {
			De  []string `json:"de"`
			Xiu []string `json:"xiu"`
		} `json:"month_groups"`
		DayPillars struct {
			YinChaYangCuo []string `json:"yin_cha_yang_cuo"`
		} `json:"day_pillars"`
		TongZi struct {
			Season map[string][]string `json:"season"`
			Nayin  map[string][]string `json:"nayin"`
		} `json:"tong_zi"`
		YueGan struct {
			TianDe map[string][]string `json:"tian_de"`
			YueDe  map[string]string   `json:"yue_de"`
			YueEn  map[string][]string `json:"yue_en"`
		} `json:"month_stems"`
		TianLuoDiWang map[string]string `json:"tian_luo_di_wang"`
		ShiEDaBai     []int             `json:"shi_e_da_bai"`
		Elements      struct {
			Yang map[string]string `json:"yang"`
			Yin  map[string]string `json:"yin"`
		} `json:"elements"`
	}
	if err := json.Unmarshal(shenshaJSON, &data); err != nil {
		return fmt.Errorf("unmarshal shensha.json: %w", err)
	}

	// --- triad maps (寅午戌 → individual zhi → target) ---

	taohuaZhiMap = make(map[ganzhi.Zhi]ganzhi.Zhi, 12)
	yimaZhiMap = make(map[ganzhi.Zhi]ganzhi.Zhi, 12)
	huagaiZhiMap = make(map[ganzhi.Zhi]ganzhi.Zhi, 12)
	jieshaZhi = make(map[ganzhi.Zhi]ganzhi.Zhi, 12)
	zaishaZhi = make(map[ganzhi.Zhi]ganzhi.Zhi, 12)
	jiangxingLookup = make(map[ganzhi.Zhi]ganzhi.Zhi, 12)

	loadTriad := func(dst map[ganzhi.Zhi]ganzhi.Zhi, src map[string]string) error {
		for triadKey, targetStr := range src {
			target, err := ganzhi.EncodeZhi(targetStr)
			if err != nil {
				return fmt.Errorf("triad target %q: %w", targetStr, err)
			}
			for _, r := range triadKey {
				zhi, err := ganzhi.EncodeZhi(string(r))
				if err != nil {
					return fmt.Errorf("triad member %q in %q: %w", string(r), triadKey, err)
				}
				dst[zhi] = target
			}
		}
		return nil
	}

	triadDsts := map[string]map[ganzhi.Zhi]ganzhi.Zhi{
		"taohua":    taohuaZhiMap,
		"yima":      yimaZhiMap,
		"huagai":    huagaiZhiMap,
		"jiesha":    jieshaZhi,
		"zaisha":    zaishaZhi,
		"jiangxing": jiangxingLookup,
	}
	for name, dst := range triadDsts {
		if err := loadTriad(dst, data.Triad[name]); err != nil {
			return fmt.Errorf("triad %s: %w", name, err)
		}
	}

	// --- gan → single zhi ---

	loadGanSingle := func(src map[string]string) (map[ganzhi.Gan]ganzhi.Zhi, error) {
		dst := make(map[ganzhi.Gan]ganzhi.Zhi, len(src))
		for ganStr, zhiStr := range src {
			gan, err := ganzhi.EncodeGan(ganStr)
			if err != nil {
				return nil, fmt.Errorf("gan %q: %w", ganStr, err)
			}
			zhi, err := ganzhi.EncodeZhi(zhiStr)
			if err != nil {
				return nil, fmt.Errorf("zhi %q: %w", zhiStr, err)
			}
			dst[gan] = zhi
		}
		return dst, nil
	}

	var err error
	ganSingleTables := []struct {
		name string
		dst  *map[ganzhi.Gan]ganzhi.Zhi
	}{
		{"yang_ren", &yangRenLookup},
		{"xue_ren", &xueRenLookup},
		{"fei_ren", &feiRenLookup},
	}
	for _, t := range ganSingleTables {
		loaded, err := loadGanSingle(data.GanSingle[t.name])
		if err != nil {
			return fmt.Errorf("%s: %w", t.name, err)
		}
		*t.dst = loaded
	}

	// --- gan → multi zhi ---

	loadGanMulti := func(src map[string][]string) (map[ganzhi.Gan][]ganzhi.Zhi, error) {
		dst := make(map[ganzhi.Gan][]ganzhi.Zhi, len(src))
		for ganStr, zhiStrs := range src {
			gan, err := ganzhi.EncodeGan(ganStr)
			if err != nil {
				return nil, fmt.Errorf("gan %q: %w", ganStr, err)
			}
			zhi := make([]ganzhi.Zhi, len(zhiStrs))
			for i, bs := range zhiStrs {
				b, err := ganzhi.EncodeZhi(bs)
				if err != nil {
					return nil, fmt.Errorf("zhi %q: %w", bs, err)
				}
				zhi[i] = b
			}
			dst[gan] = zhi
		}
		return dst, nil
	}

	ganMultiTables := []struct {
		name string
		dst  *map[ganzhi.Gan][]ganzhi.Zhi
	}{
		{"tian_yi", &tianYiLookup},
		{"wen_chang", &wenChangLookup},
		{"jin_yu", &jinyuLookup},
		{"tai_ji", &taiJiLookup},
		{"tian_chu", &tianChuLookup},
		{"fu_xing", &fuXingLookup},
		{"guo_yin", &guoYinLookup},
	}
	for _, t := range ganMultiTables {
		loaded, err := loadGanMulti(data.GanMulti[t.name])
		if err != nil {
			return fmt.Errorf("%s: %w", t.name, err)
		}
		*t.dst = loaded
	}

	// --- zhi → single zhi ---

	loadZhiSingle := func(src map[string]string) (map[ganzhi.Zhi]ganzhi.Zhi, error) {
		dst := make(map[ganzhi.Zhi]ganzhi.Zhi, len(src))
		for zhiStr, targetStr := range src {
			zhi, err := ganzhi.EncodeZhi(zhiStr)
			if err != nil {
				return nil, fmt.Errorf("zhi %q: %w", zhiStr, err)
			}
			target, err := ganzhi.EncodeZhi(targetStr)
			if err != nil {
				return nil, fmt.Errorf("target %q: %w", targetStr, err)
			}
			dst[zhi] = target
		}
		return dst, nil
	}

	wangShenZhi, err = loadZhiSingle(data.ZhiSingle["wang_shen"])
	if err != nil {
		return fmt.Errorf("wang_shen: %w", err)
	}

	hongluanLookup, err = loadZhiSingle(data.ZhiSingle["hong_luan"])
	if err != nil {
		return fmt.Errorf("hong_luan: %w", err)
	}
	tianxiLookup, err = loadZhiSingle(data.ZhiSingle["tian_xi"])
	if err != nil {
		return fmt.Errorf("tian_xi: %w", err)
	}

	// --- month zhi → gan (keys are zhi, values are gan) ---

	loadBranchToStems := func(src map[string][]string) (map[ganzhi.Zhi][]ganzhi.Gan, error) {
		dst := make(map[ganzhi.Zhi][]ganzhi.Gan, len(src))
		for zhiStr, ganStrs := range src {
			zhi, err := ganzhi.EncodeZhi(zhiStr)
			if err != nil {
				return nil, fmt.Errorf("zhi %q: %w", zhiStr, err)
			}
			gan := make([]ganzhi.Gan, len(ganStrs))
			for i, ss := range ganStrs {
				s, err := ganzhi.EncodeGan(ss)
				if err != nil {
					return nil, fmt.Errorf("gan %q: %w", ss, err)
				}
				gan[i] = s
			}
			dst[zhi] = gan
		}
		return dst, nil
	}

	// --- month zhi → 天德目标（天干型或地支型，如正月见丁、二月见申） ---

	loadBranchToTianDe := func(src map[string][]string) (map[ganzhi.Zhi][]tianDeTarget, error) {
		dst := make(map[ganzhi.Zhi][]tianDeTarget, len(src))
		for zhiStr, targetStrs := range src {
			zhi, err := ganzhi.EncodeZhi(zhiStr)
			if err != nil {
				return nil, fmt.Errorf("zhi %q: %w", zhiStr, err)
			}
			var tgts []tianDeTarget
			for _, ts := range targetStrs {
				if gan, err := ganzhi.EncodeGan(ts); err == nil {
					tgts = append(tgts, tianDeTarget{Gan: gan})
					continue
				}
				if zhi, err := ganzhi.EncodeZhi(ts); err == nil {
					tgts = append(tgts, tianDeTarget{IsZhi: true, Zhi: zhi})
					continue
				}
				return nil, fmt.Errorf("tian_de target %q: neither gan nor zhi", ts)
			}
			dst[zhi] = tgts
		}
		return dst, nil
	}

	tiandeTargets, err = loadBranchToTianDe(data.YueGan.TianDe)
	if err != nil {
		return fmt.Errorf("tian_de: %w", err)
	}
	yueEnGan, err = loadBranchToStems(data.YueGan.YueEn)
	if err != nil {
		return fmt.Errorf("yue_en: %w", err)
	}

	yuedeGan = make(map[ganzhi.Zhi]ganzhi.Gan, len(data.YueGan.YueDe))
	for zhiStr, ganStr := range data.YueGan.YueDe {
		zhi, err := ganzhi.EncodeZhi(zhiStr)
		if err != nil {
			return fmt.Errorf("yue_de zhi %q: %w", zhiStr, err)
		}
		gan, err := ganzhi.EncodeGan(ganStr)
		if err != nil {
			return fmt.Errorf("yue_de gan %q: %w", ganStr, err)
		}
		yuedeGan[zhi] = gan
	}

	deXiuByMonth = make(map[ganzhi.Zhi]deXiuStems, 12)
	for triadKey, group := range data.MonthGroups["de_xiu"] {
		de, err := parseGans(group.De)
		if err != nil {
			return fmt.Errorf("de_xiu de %q: %w", triadKey, err)
		}
		xiu, err := parseGans(group.Xiu)
		if err != nil {
			return fmt.Errorf("de_xiu xiu %q: %w", triadKey, err)
		}
		for _, r := range triadKey {
			zhi, err := ganzhi.EncodeZhi(string(r))
			if err != nil {
				return fmt.Errorf("de_xiu member %q in %q: %w", string(r), triadKey, err)
			}
			deXiuByMonth[zhi] = deXiuStems{De: de, Xiu: xiu}
		}
	}

	yinChaYangCuo = make(map[int]struct{}, len(data.DayPillars.YinChaYangCuo))
	for _, pair := range data.DayPillars.YinChaYangCuo {
		runes := []rune(pair)
		if len(runes) != 2 {
			return fmt.Errorf("yin_cha_yang_cuo: invalid pair %q", pair)
		}
		gan, err := ganzhi.EncodeGan(string(runes[0]))
		if err != nil {
			return fmt.Errorf("yin_cha_yang_cuo gan %q: %w", pair, err)
		}
		zhi, err := ganzhi.EncodeZhi(string(runes[1]))
		if err != nil {
			return fmt.Errorf("yin_cha_yang_cuo zhi %q: %w", pair, err)
		}
		yinChaYangCuo[ganzhi.SixtyCycleIndex(gan, zhi)] = struct{}{}
	}

	springAutumn, err := parseZhis(data.TongZi.Season["spring_autumn"])
	if err != nil {
		return fmt.Errorf("tong_zi season spring_autumn: %w", err)
	}
	summerWinter, err := parseZhis(data.TongZi.Season["summer_winter"])
	if err != nil {
		return fmt.Errorf("tong_zi season summer_winter: %w", err)
	}
	tongZiSeason = map[int][]ganzhi.Zhi{
		0: springAutumn,
		1: summerWinter,
		2: springAutumn,
		3: summerWinter,
	}
	tongZiNayin = make(map[ganzhi.Wuxing][]ganzhi.Zhi)
	for elements, branches := range data.TongZi.Nayin {
		zhis, err := parseZhis(branches)
		if err != nil {
			return fmt.Errorf("tong_zi nayin branches: %w", err)
		}
		for _, r := range elements {
			element, err := ganzhi.EncodeWuxing(string(r))
			if err != nil {
				return fmt.Errorf("tong_zi nayin element %q: %w", elements, err)
			}
			tongZiNayin[element] = zhis
		}
	}

	// --- tian luo di wang ---

	tianLuoDiWang = make(map[ganzhi.Zhi]ShenShaName, len(data.TianLuoDiWang))
	for zhiStr, label := range data.TianLuoDiWang {
		zhi, err := ganzhi.EncodeZhi(zhiStr)
		if err != nil {
			return fmt.Errorf("tian_luo_di_wang zhi %q: %w", zhiStr, err)
		}
		name, ok := encodeShenShaName(label)
		if !ok {
			return fmt.Errorf("tian_luo_di_wang unknown spirit %q", label)
		}
		tianLuoDiWang[zhi] = name
	}

	// --- shi e da bai ---

	shiEDaBai = make(map[int]struct{}, len(data.ShiEDaBai))
	for _, v := range data.ShiEDaBai {
		shiEDaBai[v] = struct{}{}
	}

	return nil
}

func parseGans(values []string) ([]ganzhi.Gan, error) {
	out := make([]ganzhi.Gan, 0, len(values))
	for _, value := range values {
		gan, err := ganzhi.EncodeGan(value)
		if err != nil {
			return nil, err
		}
		out = append(out, gan)
	}
	return out, nil
}

func parseZhis(values []string) ([]ganzhi.Zhi, error) {
	out := make([]ganzhi.Zhi, 0, len(values))
	for _, value := range values {
		zhi, err := ganzhi.EncodeZhi(value)
		if err != nil {
			return nil, fmt.Errorf("bazi: parse zhi %q: %w", value, err)
		}
		out = append(out, zhi)
	}
	return out, nil
}

// shenshaProvenance is the machine-checkable citation table for evidence-backed
// shensha rules. It is keyed by stable rule IDs and may not contain entries
// that no loader/output rule consumes.
var shenshaProvenance map[string]ClassicEvidence

// auditedShenshaRuleIDs is the loader-side rule contract. Adding an ID here
// means that an output rule must consume the citation; removing one forces the
// corresponding production rule to be removed or explicitly reclassified.
var auditedShenshaRuleIDs = map[string]struct{}{
	"bazi.shensha.natal.triad.taohua":           {},
	"bazi.shensha.natal.triad.yima":             {},
	"bazi.shensha.natal.triad.huagai":           {},
	"bazi.shensha.natal.triad.jiangxing":        {},
	"bazi.shensha.natal.triad.jiesha":           {},
	"bazi.shensha.natal.branch.wang_shen":       {},
	"bazi.shensha.natal.triad.zaisha":           {},
	"bazi.shensha.natal.nayin.xuetang":          {},
	"bazi.shensha.natal.stem.tian_chu":          {},
	"bazi.shensha.natal.branch.hong_luan":       {},
	"bazi.shensha.natal.branch.tian_xi":         {},
	"bazi.shensha.natal.day.shi_e_da_bai":       {},
	"bazi.shensha.natal.stem.fei_ren.yang":      {},
	"bazi.shensha.natal.stem.tian_yi":           {},
	"bazi.shensha.natal.stem.tai_ji":            {},
	"bazi.shensha.natal.month.de_xiu":           {},
	"bazi.shensha.natal.month.tian_de":          {},
	"bazi.shensha.natal.month.tian_de_he":       {},
	"bazi.shensha.natal.month.yue_de":           {},
	"bazi.shensha.natal.month.yue_de_he":        {},
	"bazi.shensha.natal.month.yue_en":           {},
	"bazi.shensha.natal.stem.lu_shen":           {},
	"bazi.shensha.natal.stem.wen_chang":         {},
	"bazi.shensha.natal.stem.jin_yu":            {},
	"bazi.shensha.natal.stem.yang_ren":          {},
	"bazi.shensha.natal.stem.fei_ren.yin":       {},
	"bazi.shensha.natal.stem.guo_yin":           {},
	"bazi.shensha.natal.stem.fu_xing":           {},
	"bazi.shensha.natal.day.yin_cha_yang_cuo":   {},
	"bazi.shensha.natal.stem.xue_ren":           {},
	"bazi.shensha.natal.day.tian_she":           {},
	"bazi.shensha.natal.day.si_fei":             {},
	"bazi.shensha.natal.nayin.ci_guan":          {},
	"bazi.shensha.natal.branch.gu_chen":         {},
	"bazi.shensha.natal.branch.gua_su":          {},
	"bazi.shensha.natal.branch.gou_shen":        {},
	"bazi.shensha.natal.branch.jiao_shen":       {},
	"bazi.shensha.natal.branch.di_wang":         {},
	"bazi.shensha.natal.branch.yuan_chen":       {},
	"bazi.shensha.natal.branch.tian_luo":        {},
	"bazi.shensha.natal.day.tong_zi":            {},
	"bazi.shensha.flow.annual.triad.taohua":     {},
	"bazi.shensha.flow.annual.triad.yima":       {},
	"bazi.shensha.flow.annual.triad.huagai":     {},
	"bazi.shensha.flow.annual.triad.jiesha":     {},
	"bazi.shensha.flow.annual.triad.zaisha":     {},
	"bazi.shensha.flow.annual.branch.hong_luan": {},
	"bazi.shensha.flow.annual.branch.tian_xi":   {},
	"bazi.shensha.flow.annual.branch.bing_fu":   {},
	"bazi.shensha.flow.annual.branch.sang_men":  {},
	"bazi.shensha.flow.annual.branch.diao_ke":   {},
	"bazi.shensha.flow.annual.branch.da_hao":    {},
	"bazi.shensha.flow.annual.stem.tian_yi":     {},
	"bazi.shensha.flow.annual.stem.yang_ren":    {},
	"bazi.shensha.flow.month.triad.taohua":      {},
	"bazi.shensha.flow.month.triad.yima":        {},
	"bazi.shensha.flow.month.triad.huagai":      {},
	"bazi.shensha.flow.month.triad.jiesha":      {},
	"bazi.shensha.flow.month.triad.zaisha":      {},
	"bazi.shensha.flow.month.branch.hong_luan":  {},
	"bazi.shensha.flow.month.branch.tian_xi":    {},
	"bazi.shensha.flow.month.stem.tian_yi":      {},
	"bazi.shensha.flow.month.stem.yang_ren":     {},
	"bazi.shensha.flow.daily.stem.tian_yi":      {},
	"bazi.shensha.flow.daily.stem.wen_chang":    {},
	"bazi.shensha.flow.daily.triad.yima":        {},
	"bazi.shensha.flow.daily.triad.taohua":      {},
	"bazi.shensha.flow.daily.triad.huagai":      {},
}

func loadShenshaProvenance() error {
	rules, err := parseShenshaProvenance(shenshaProvenanceJSON)
	if err != nil {
		return err
	}

	expected := auditedShenshaRuleIDs
	if len(rules) != len(expected) {
		return fmt.Errorf("shensha provenance rules=%d, want %d", len(rules), len(expected))
	}
	for id := range rules {
		if _, ok := expected[id]; !ok {
			return fmt.Errorf("orphan shensha provenance rule %q", id)
		}
	}
	shenshaProvenance = rules
	return nil
}

func parseShenshaProvenance(data []byte) (map[string]ClassicEvidence, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := expectJSONDelimiter(dec, json.Delim('{')); err != nil {
		return nil, err
	}
	var schemaVersion *int
	rules := make(map[string]ClassicEvidence)
	for dec.More() {
		keyToken, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := keyToken.(string)
		if !ok {
			return nil, fmt.Errorf("unexpected provenance object key %T", keyToken)
		}
		switch key {
		case "schema_version":
			var value int
			if err := dec.Decode(&value); err != nil {
				return nil, err
			}
			schemaVersion = &value
		case "rules":
			if err := parseShenshaProvenanceRules(dec, rules); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("unknown provenance field %q", key)
		}
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if schemaVersion == nil || *schemaVersion != 1 {
		value := 0
		if schemaVersion != nil {
			value = *schemaVersion
		}
		return nil, fmt.Errorf("schema_version=%d, want 1", value)
	}
	if len(rules) == 0 {
		return nil, fmt.Errorf("rules are empty")
	}
	for id, evidence := range rules {
		if err := validateClassicShenshaEvidence(id, evidence); err != nil {
			return nil, err
		}
	}
	return rules, nil
}

func parseShenshaProvenanceRules(dec *json.Decoder, rules map[string]ClassicEvidence) error {
	if err := expectJSONDelimiter(dec, json.Delim('{')); err != nil {
		return err
	}
	for dec.More() {
		idToken, err := dec.Token()
		if err != nil {
			return err
		}
		id, ok := idToken.(string)
		if !ok {
			return fmt.Errorf("unexpected rule ID %T", idToken)
		}
		if _, exists := rules[id]; exists {
			return fmt.Errorf("duplicate provenance rule %q", id)
		}
		var evidence ClassicEvidence
		if err := dec.Decode(&evidence); err != nil {
			return err
		}
		rules[id] = evidence
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	return nil
}

func validateClassicShenshaEvidence(ruleID string, evidence ClassicEvidence) error {
	switch evidence.Kind {
	case "classic_core", "classic_projection", "modern_core", "modern_projection":
		if evidence.ReviewStatus != "verified" {
			return fmt.Errorf("shensha %s review status %q, want verified", ruleID, evidence.ReviewStatus)
		}
	case "engine_model":
		if evidence.ReviewStatus != "disclosed" {
			return fmt.Errorf("shensha %s review status %q, want disclosed", ruleID, evidence.ReviewStatus)
		}
		if !strings.HasPrefix(evidence.Source, "MingliGo engine_model") {
			return fmt.Errorf("shensha %s engine model requires MingliGo engine_model source", ruleID)
		}
	default:
		return fmt.Errorf("shensha %s invalid basis_kind %q", ruleID, evidence.Kind)
	}
	if evidence.Source == "" || evidence.Chapter == "" || len([]rune(evidence.Quote)) < 4 {
		return fmt.Errorf("shensha %s requires source, chapter, and quote", ruleID)
	}
	return nil
}

func expectJSONDelimiter(dec *json.Decoder, want json.Delim) error {
	token, err := dec.Token()
	if err != nil {
		return err
	}
	got, ok := token.(json.Delim)
	if !ok || got != want {
		return fmt.Errorf("JSON delimiter %v, want %v", token, want)
	}
	return nil
}

func loadRideRigui() error {
	var data map[string]classicDayPairTable
	if err := json.Unmarshal(rideRiguiJSON, &data); err != nil {
		return fmt.Errorf("unmarshal ride_rigui.json: %w", err)
	}
	if len(data) != 2 {
		return fmt.Errorf("ride_rigui keys=%d, want ri_de and ri_gui", len(data))
	}

	riDeTable, ok := data["ri_de"]
	if !ok {
		return fmt.Errorf("ride_rigui missing ri_de")
	}
	riGuiTable, ok := data["ri_gui"]
	if !ok {
		return fmt.Errorf("ride_rigui missing ri_gui")
	}
	riDe, err := parseClassicDayPairs("ri_de", riDeTable, 5)
	if err != nil {
		return err
	}
	riGui, err := parseClassicDayPairs("ri_gui", riGuiTable, 4)
	if err != nil {
		return err
	}
	for key := range riDe {
		if riGui[key] {
			return fmt.Errorf("ri_de and ri_gui overlap at %v", key)
		}
	}
	riDeSet = riDe
	riGuiSet = riGui
	riDeEvidence = riDeTable.ClassicEvidence
	riGuiEvidence = riGuiTable.ClassicEvidence
	return nil
}
