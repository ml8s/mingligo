package ziwei

// Pattern is one named 紫微格局 matched on a chart.
type Pattern struct {
	Name string `json:"name"`
	// Evidence separates the matched pattern from its provenance. A classic
	// citation is emitted only when the condition is tied to the quoted text.
	Evidence PatternEvidence `json:"evidence"`
}

// PatternEvidence identifies the source class and exact citation or disclosure.
// engine_model is not an ancient-text claim.
type PatternEvidence struct {
	Kind         string `json:"basis_kind"`
	Source       string `json:"basis_source"`
	Chapter      string `json:"basis_chapter,omitempty"`
	Quote        string `json:"basis_quote,omitempty"`
	ReviewStatus string `json:"review_status"`
}

var (
	ziWeiChaoYuanEvidence = verifiedClassic(
		"紫微天府全依辅弼之功紫府得辅弼同垣，及三方拱照嘉会，终身富贵。",
		"卷三·论诸星同垣各司所宜分别富贵贫贱夭寿第九十七",
	)
	riLiZhongTianEvidence = verifiedClassic(
		"太阳居午，谓之日丽中天，有专权之贵，敌国之富。",
		"卷一·定贵局",
	)
	fuBiGongZhuEvidence = verifiedClassic(
		"辅弼拱主紫微守命二星来拱是也，夹之亦然。",
		"卷一·定贵局",
	)
	riYueFanBeiEvidence = verifiedClassic(
		"日月最嫌反背……若反背日戌月辰，子月午。",
		"卷一·定贵局",
	)
)

func verifiedClassic(quote, chapter string) PatternEvidence {
	return PatternEvidence{
		Kind:         "classic_core",
		Source:       "《紫微斗数全书》",
		Chapter:      chapter,
		Quote:        quote,
		ReviewStatus: "verified",
	}
}

func disclosedPatternEvidence(scope string) PatternEvidence {
	source := "MingliGo engine_model：紫微格局现代判定口径，未取得可逐条核对的原典原文，不标为经典；口径=" + scope
	return PatternEvidence{
		Kind:         "engine_model",
		Source:       source,
		ReviewStatus: "disclosed",
	}
}

func findPatterns(palaces [12]Gong) []Pattern {
	var p patterns
	ming := palaces[0]
	sf := sanFang(0)

	// --- A.1 命宫三维 ---
	if starWith(ming, ZiWei) &&
		sfDistinctCount(palaces, sf, ZuoFu, YouBi, TianKui, TianYue, WenChang, WenQu, LuCun) >= 2 {
		p.add("紫微朝垣", ziWeiChaoYuanEvidence)
	}
	if ming.Zhi == 7 && starWith(ming, TaiYang) {
		p.add("日丽中天", riLiZhongTianEvidence)
	}
	if ming.Zhi == 12 && starWith(ming, TaiYin) {
		p.add("月朗天门", disclosedPatternEvidence("太阴守亥命"))
	}
	if sunMoonBright(palaces) {
		p.add("日月并明", disclosedPatternEvidence("命财官迁日月俱旺"))
	}
	if sunMoonDark(palaces) {
		p.add("日月反背", riYueFanBeiEvidence)
	}
	if starWith(ming, HuoXing) && starWith(ming, TanLang) && !isXian(ming.Zhi, TanLang) {
		p.add("火贪格", disclosedPatternEvidence("火贪守命，贪狼不陷"))
	}
	if starWith(ming, LingXing) && starWith(ming, TanLang) && !isXian(ming.Zhi, TanLang) {
		p.add("铃贪格", disclosedPatternEvidence("铃贪守命，贪狼不陷"))
	}
	if starWith(ming, JuMen) && starWith(ming, TaiYang) {
		p.add("巨日同宫", disclosedPatternEvidence("巨日同守命宫"))
	}
	if starWith(ming, JuMen) && starWith(ming, TianJi) {
		p.add("巨机同宫", disclosedPatternEvidence("巨机同守命宫"))
	}
	if starWith(ming, LianZhen) && starWith(ming, QiSha) {
		p.add("廉杀同宫", disclosedPatternEvidence("廉杀同守命宫"))
	}
	if starWith(ming, LianZhen) && (ming.Zhi == 8 || ming.Zhi == 9) && noSixMalefic(ming) {
		p.add("雄宿朝元", disclosedPatternEvidence("廉贞居辰戌，命宫无六煞"))
	}

	// --- A.2 命宫三方 ---
	if !starWith(ming, TianFu) && !starWith(ming, TianXiang) &&
		anyInSF(palaces, sf, TianFu) && anyInSF(palaces, sf, TianXiang) {
		p.add("府相朝垣", disclosedPatternEvidence("命宫非府相，府相分居三方"))
	}
	if anyInSF(palaces, sf, QiSha) && anyInSF(palaces, sf, PoJun) && anyInSF(palaces, sf, TanLang) {
		p.add("杀破狼", disclosedPatternEvidence("命三方四正齐见杀破狼"))
	}
	if sfCount(palaces, sf, TianJi, TaiYin, TianTong, TianLiang) == 4 {
		p.add("机月同梁", disclosedPatternEvidence("命三方四正齐见机月同梁"))
	}
	if anyInSF(palaces, sf, WenChang) && anyInSF(palaces, sf, WenQu) {
		p.add("文星拱命", disclosedPatternEvidence("命三方四正昌曲俱见"))
	}
	if starWith(ming, ZiWei) && anyInSF(palaces, sf, ZuoFu) && anyInSF(palaces, sf, YouBi) {
		p.add("辅弼拱主", fuBiGongZhuEvidence)
	}
	// 夹: 命宫 index 0, 左右是 1(兄弟) 和 11(父母)
	if (starAt(palaces[1], TianKui) && starAt(palaces[11], TianYue)) ||
		(starAt(palaces[1], TianYue) && starAt(palaces[11], TianKui)) {
		p.add("魁钺夹命", disclosedPatternEvidence("魁钺分居兄弟父母夹命"))
	}
	if (starAt(palaces[1], ZuoFu) && starAt(palaces[11], YouBi)) ||
		(starAt(palaces[1], YouBi) && starAt(palaces[11], ZuoFu)) {
		p.add("左右夹命", disclosedPatternEvidence("辅弼分居兄弟父母夹命"))
	}
	if sfLuCount(palaces, sf) >= 2 {
		p.add("双禄朝垣", disclosedPatternEvidence("命三方四正禄曜计二"))
	}
	if anyInSF(palaces, sf, LuCun) && anyInSF(palaces, sf, TianMa) {
		p.add("禄马交驰", disclosedPatternEvidence("命三方四正禄马俱见"))
	}
	if anyInSF(palaces, sf, TaiYang) && anyInSF(palaces, sf, TianLiang) && anyInSF(palaces, sf, WenChang) &&
		(sfSiHuaCount(palaces, sf, HuaLu) >= 1 || anyInSF(palaces, sf, LuCun)) {
		p.add("阳梁昌禄", disclosedPatternEvidence("命三方四正阳梁昌加禄"))
	}

	// --- A.3 财荫夹印 ---
	if hasCaiYinJiaYin(palaces) {
		p.add("财荫夹印", disclosedPatternEvidence("禄财与天梁夹天相"))
	}
	if majorCount(ming) == 1 && starWith(ming, TaiYang) && ming.Zhi == 7 && isMiao(ming.Zhi, TaiYang) {
		p.add("金灿光辉", disclosedPatternEvidence("太阳独守午宫庙旺"))
	}

	// --- A.4 单星 ---
	if starWith(ming, QingYang) && qingYangMiao(ming.Zhi) {
		p.add("擎羊入庙", disclosedPatternEvidence("擎羊居辰戌丑未"))
	}

	// --- A.5 巨火羊: 巨门+火星+擎羊同宫，是非官非 ---
	if starWith(ming, JuMen) && starWith(ming, HuoXing) && starWith(ming, QingYang) {
		p.add("巨火羊", disclosedPatternEvidence("巨门火星擎羊同守命宫"))
	}

	// --- A.6 刑忌夹印: 天相被化忌星+天刑夹制 ---
	if !starWith(palaces[0], TianXiang) {
		return p.list
	}
	prev, next := palaces[11], palaces[1]

	prevHasJi, nextHasJi := false, false
	for _, s := range prev.Stars {
		if s.SiHua == HuaJi {
			prevHasJi = true
		}
	}
	for _, s := range next.Stars {
		if s.SiHua == HuaJi {
			nextHasJi = true
		}
	}

	prevHasXing, nextHasXing := false, false
	for _, zy := range prev.ZaYao {
		if zy == ssTianXing {
			prevHasXing = true
		}
	}
	for _, zy := range next.ZaYao {
		if zy == ssTianXing {
			nextHasXing = true
		}
	}

	// 必须分居两侧才算"夹"
	huaJiFound := (prevHasJi && !nextHasJi) || (nextHasJi && !prevHasJi)
	tianXingFound := (prevHasXing && !nextHasXing) || (nextHasXing && !prevHasXing)

	oppositeSides := (prevHasJi && nextHasXing) || (nextHasJi && prevHasXing)
	if huaJiFound && tianXingFound && oppositeSides {
		p.add("刑忌夹印", disclosedPatternEvidence("化忌与天刑分居两侧夹天相"))
	}

	return p.list
}

type patterns struct{ list []Pattern }

func (p *patterns) add(name string, evidence PatternEvidence) {
	p.list = append(p.list, Pattern{Name: name, Evidence: evidence})
}

// ------ helpers ------

func starAt(pa Gong, star StarIndex) bool { return starWith(pa, star) }
func starWith(pa Gong, star StarIndex) bool {
	for _, s := range pa.Stars {
		if s.Star == star {
			return true
		}
	}
	return false
}

func majorCount(pa Gong) int {
	count := 0
	for _, item := range pa.Stars {
		if mainStars[item.Star] {
			count++
		}
	}
	return count
}

func noSixMalefic(pa Gong) bool {
	for _, item := range pa.Stars {
		switch item.Star {
		case QingYang, TuoLuo, HuoXing, LingXing, DiKong, DiJie:
			return false
		}
	}
	return true
}

func sfLuCount(bz [12]Gong, sf [4]GongIndex) int {
	count := 0
	for _, pi := range sf {
		for _, s := range bz[pi].Stars {
			if s.Star == LuCun || s.SiHua == HuaLu {
				count++
			}
		}
	}
	return count
}

func hasCaiYinJiaYin(palaces [12]Gong) bool {
	if !starWith(palaces[0], TianXiang) {
		return false
	}
	prev, next := palaces[11], palaces[1]
	hasLuCai := func(pa Gong) bool {
		for _, item := range pa.Stars {
			if item.Star == LuCun || item.SiHua == HuaLu {
				return true
			}
		}
		return false
	}
	return (hasLuCai(prev) && starWith(next, TianLiang)) ||
		(starWith(prev, TianLiang) && hasLuCai(next))
}

func isMiao(z Zhi, star StarIndex) bool { return miaoWang(star, z) <= Wang }
func isXian(z Zhi, star StarIndex) bool { return miaoWang(star, z) == Xian }

func qingYangMiao(z Zhi) bool {
	switch z {
	case 5, 11, 2, 8: // 辰戌丑未=5,11,2,8
		return true
	}
	return false
}

func sunMoonBright(palaces [12]Gong) bool {
	sunBright := false
	moonBright := false
	brightPalaces := []GongIndex{0, 4, 6, 8} // 命财官迁（三方四正）
	for _, bp := range brightPalaces {
		for _, s := range palaces[bp].Stars {
			if s.Star == TaiYang && miaoWang(TaiYang, palaces[bp].Zhi) <= Wang {
				sunBright = true
			}
			if s.Star == TaiYin && miaoWang(TaiYin, palaces[bp].Zhi) <= Wang {
				moonBright = true
			}
		}
	}
	return sunBright && moonBright
}

func sunMoonDark(palaces [12]Gong) bool {
	// 《紫微斗数全书·卷三》：“日月最嫌反背……若反背日戌月辰，子月午。”
	// 这里只取原文明确结构，不把命宫三方四正任意双落陷泛化为反背。
	var sunZhis, moonZhis []Zhi
	for _, cp := range []GongIndex{0, 4, 6, 8} { // 命财官迁（三方四正）
		for _, s := range palaces[cp].Stars {
			if s.Star == TaiYang {
				sunZhis = append(sunZhis, palaces[cp].Zhi)
			}
			if s.Star == TaiYin {
				moonZhis = append(moonZhis, palaces[cp].Zhi)
			}
		}
	}
	for _, sun := range sunZhis {
		for _, moon := range moonZhis {
			if (sun == zhiXu && moon == zhiChen) || (sun == zhiZi && moon == zhiWu) {
				return true
			}
		}
	}
	return false
}

func sanFang(ming GongIndex) [4]GongIndex {
	return [4]GongIndex{ming, (ming + 4) % 12, (ming + 8) % 12, (ming + 6) % 12}
}

func anyInSF(bz [12]Gong, sf [4]GongIndex, star StarIndex) bool {
	for _, pi := range sf {
		if starAt(bz[pi], star) {
			return true
		}
	}
	return false
}

func sfCount(bz [12]Gong, sf [4]GongIndex, stars ...StarIndex) int {
	count := 0
	for _, pi := range sf {
		for _, s := range stars {
			if starAt(bz[pi], s) {
				count++
			}
		}
	}
	return count
}

func sfDistinctCount(bz [12]Gong, sf [4]GongIndex, stars ...StarIndex) int {
	count := 0
	for _, star := range stars {
		if anyInSF(bz, sf, star) {
			count++
		}
	}
	return count
}

func sfSiHuaCount(bz [12]Gong, sf [4]GongIndex, h SiHua) int {
	count := 0
	for _, pi := range sf {
		for _, s := range bz[pi].Stars {
			if s.SiHua == h {
				count++
			}
		}
	}
	return count
}
