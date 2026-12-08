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

//go:embed data/ride_rigui.json

var rideRiguiJSON []byte

//go:embed data/ten_god_strength_rules.json

var tenGodStrengthRulesJSON []byte

//go:embed data/yongji_rules.json

var yongjiRulesJSON []byte

//go:embed data/geju_rules.json

var gejuRulesJSON []byte

//go:embed data/xiaoyun_rules.json

var xiaoyunRulesJSON []byte

// TiaoHouEvidence is row-level provenance for a 调候 primary/secondary choice.
type TiaoHouEvidence struct {
	Kind         string `json:"basis_kind"`
	Source       string `json:"basis_source"`
	Chapter      string `json:"basis_chapter"`
	Quote        string `json:"basis_quote"`
	ReviewStatus string `json:"review_status"`
}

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
			{"ride_rigui", loadRideRigui},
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

// xiaoYunRule 小运起例（《三命通会》）：男女起运干支与顺逆。

type xiaoYunRule struct {
	StartGan  int
	StartZhi  int
	Direction int // +1 顺行、-1 逆行
}

var xiaoYunRules map[string]xiaoYunRule

func loadXiaoYunRules() error {
	var raw struct {
		Start     map[string]string `json:"start"`
		Direction map[string]string `json:"direction"`
	}
	if err := json.Unmarshal(xiaoyunRulesJSON, &raw); err != nil {
		return fmt.Errorf("unmarshal xiaoyun_rules.json: %w", err)
	}
	xiaoYunRules = make(map[string]xiaoYunRule, 2)
	for _, key := range []string{"male", "female"} {
		ganZhi := raw.Start[key]
		if len([]rune(ganZhi)) != 2 {
			return fmt.Errorf("xiaoyun start %q 无效", ganZhi)
		}
		gan, err := ganzhi.EncodeGan(string([]rune(ganZhi)[0]))
		if err != nil {
			return err
		}
		zhi, err := ganzhi.EncodeZhi(string([]rune(ganZhi)[1]))
		if err != nil {
			return err
		}
		dir := 1
		if raw.Direction[key] == "backward" {
			dir = -1
		}
		xiaoYunRules[key] = xiaoYunRule{StartGan: int(gan), StartZhi: int(zhi), Direction: dir}
	}
	return nil
}

// geJuPattern 格局规则（《子平真诠》）：格神十神 → 格名与顺逆用。

type geJuPattern struct {
	Name  GeJuKind
	Usage string
}

var geJuRules map[ganzhi.ShiShen]geJuPattern

func loadGeJuRules() error {
	var raw struct {
		Patterns []struct {
			ShiShen string `json:"shishen"`
			Name    string `json:"name"`
			Usage   string `json:"usage"`
		} `json:"patterns"`
	}
	if err := json.Unmarshal(gejuRulesJSON, &raw); err != nil {
		return fmt.Errorf("unmarshal geju_rules.json: %w", err)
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
		geJuRules[ss] = geJuPattern{Name: kind, Usage: p.Usage}
	}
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

func loadRideRigui() error {
	var data struct {
		RiDe  [][]string `json:"ri_de"`
		RiGui [][]string `json:"ri_gui"`
	}
	if err := json.Unmarshal(rideRiguiJSON, &data); err != nil {
		return fmt.Errorf("unmarshal ride_rigui.json: %w", err)
	}

	riDeSet = make(map[[2]int]bool, len(data.RiDe))
	for _, pair := range data.RiDe {
		if len(pair) != 2 {
			continue
		}
		gan, err := ganzhi.EncodeGan(pair[0])
		if err != nil {
			return fmt.Errorf("ri_de gan %q: %w", pair[0], err)
		}
		zhi, err := ganzhi.EncodeZhi(pair[1])
		if err != nil {
			return fmt.Errorf("ri_de zhi %q: %w", pair[1], err)
		}
		riDeSet[[2]int{int(gan), int(zhi)}] = true
	}

	riGuiSet = make(map[[2]int]bool, len(data.RiGui))
	for _, pair := range data.RiGui {
		if len(pair) != 2 {
			continue
		}
		gan, err := ganzhi.EncodeGan(pair[0])
		if err != nil {
			return fmt.Errorf("ri_gui gan %q: %w", pair[0], err)
		}
		zhi, err := ganzhi.EncodeZhi(pair[1])
		if err != nil {
			return fmt.Errorf("ri_gui zhi %q: %w", pair[1], err)
		}
		riGuiSet[[2]int{int(gan), int(zhi)}] = true
	}

	return nil
}
