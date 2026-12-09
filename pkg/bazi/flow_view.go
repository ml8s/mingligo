package bazi

import "github.com/ml8s/mingligo/pkg/ganzhi"

func ganPtr(value ganzhi.Gan) *ganzhi.Gan { return &value }

func zhiPtr(value ganzhi.Zhi) *ganzhi.Zhi { return &value }

func encodeZhi(value string) ganzhi.Zhi {

	// Domain-owned output views of the bazi flow series. Each flow layer is
	// aggregated by命理子域 (流期干支/日主作用/神煞/伏吟反吟/干支关系/历法界),
	// not a flat bag of fields. jsonschema tags are inert metadata.

	zhi, err := ganzhi.EncodeZhi(value)
	if err != nil {
		return 0
	}
	return zhi
}

// LiuNianResolvedView locates the flow year in the observer's standard frame.
type LiuNianResolvedView struct {
	LiuNianStandardTime string `json:"standard_time" jsonschema:"流年选择器时区标准时间（无 DST）。"`
	LiuNianStartDate    string `json:"start_date" jsonschema:"按当地标准日取的流年选择日期。"`
	LichunYear          int    `json:"lichun_year" jsonschema:"该日期所在的立春年。"`
	LichunStart         string `json:"lichun_start" jsonschema:"立春年起始公历日（含）。"`
	LichunEnd           string `json:"lichun_end" jsonschema:"下一立春日（不含）。"`
	BoundaryDay         bool   `json:"boundary_day" jsonschema:"输入日期是否为立春边界日（归入新年）。"`
}

// LiuNianShenShaName is the closed 神煞 name set used by flow series output.
type LiuNianShenShaName string

// SeriesShenshaItemView is one 神煞 fact inside a flow-series output.
type SeriesShenshaItemView struct {
	Name        LiuNianShenShaName `json:"name" jsonschema:"名称。"`
	Category    string             `json:"category" jsonschema:"类别。"`
	Description *string            `json:"description,omitempty" jsonschema:"神煞取象说明。"`
	RuleID      *string            `json:"rule_id,omitempty" jsonschema:"证据化命理规则ID。"`
	Basis       *ClassicEvidence   `json:"basis,omitempty" jsonschema:"神煞取法经典证据。"`
}

// LiuNianFuyinFanyinItemView is one 伏吟/反吟 finding against a natal pillar.
type LiuNianFuyinFanyinItemView struct {
	Explanation *string `json:"relation_explanation" jsonschema:"关系解释。"`
	NatalIndex  *int    `json:"natal_index" jsonschema:"命局四柱索引：0 年、1 月、2 日、3 时。"`
	Kind        *string `json:"relation_kind" jsonschema:"类型。"`
}

// LiuNianDayunInteractionsItemView aggregates 流年↔大运 stem/branch interactions.
type LiuNianDayunInteractionsItemView struct {
	GanRels  []LiuNianDayunInteractionsItemGanRelsItemView `json:"gan_rels" jsonschema:"天干关系列表。"`
	ZhuLabel *string                                       `json:"zhu_label" jsonschema:"参照柱（命局/大运）标签。"`
	ZhiRels  []LiuNianDayunInteractionsItemZhiRelsItemView `json:"zhi_rels" jsonschema:"地支关系列表。"`
}

// LiuNianDayunInteractionsItemGanRelsItemView is one stem pair relation.
type LiuNianDayunInteractionsItemGanRelsItemView struct {
	GanA     *ganzhi.Gan `json:"gan_a" jsonschema:"甲干。"`
	GanB     *ganzhi.Gan `json:"gan_b" jsonschema:"乙干。"`
	Relation *string     `json:"relation" jsonschema:"关系。"`
	Kind     *string     `json:"relation_kind" jsonschema:"类型。"`
}

// LiuNianDayunInteractionsItemZhiRelsItemView is one branch pair relation.
type LiuNianDayunInteractionsItemZhiRelsItemView struct {
	Explanation *string     `json:"relation_explanation" jsonschema:"关系解释。"`
	Kind        *string     `json:"relation_kind" jsonschema:"类型。"`
	ZhiA        *ganzhi.Zhi `json:"zhi_a" jsonschema:"甲支。"`
	ZhiB        *ganzhi.Zhi `json:"zhi_b" jsonschema:"乙支。"`
}

// LiuNianNatalInteractionsItemView aggregates 流年↔命局 interactions.
type LiuNianNatalInteractionsItemView struct {
	GanRels  []SeriesGanRelationItemView `json:"gan_rels" jsonschema:"天干关系列表。"`
	ZhuLabel *string                     `json:"zhu_label" jsonschema:"参照柱（命局/大运）标签。"`
	ZhiRels  []SeriesZhiRelationItemView `json:"zhi_rels" jsonschema:"地支关系列表。"`
}

// SeriesGanRelationItemView is one stem relation against the natal chart.
type SeriesGanRelationItemView struct {
	GanA     *string     `json:"gan_a" jsonschema:"甲干。"`
	GanB     *ganzhi.Gan `json:"gan_b" jsonschema:"乙干。"`
	Relation *string     `json:"relation" jsonschema:"关系。"`
	Kind     *string     `json:"relation_kind" jsonschema:"类型。"`
}

// SeriesZhiRelationItemView is one branch relation against the natal chart.
type SeriesZhiRelationItemView struct {
	Explanation *string     `json:"relation_explanation" jsonschema:"关系解释。"`
	Kind        *string     `json:"relation_kind" jsonschema:"类型。"`
	ZhiA        *string     `json:"zhi_a" jsonschema:"甲支。"`
	ZhiB        *ganzhi.Zhi `json:"zhi_b" jsonschema:"乙支。"`
}

// LiuYueJieQiView locates the flow month between solar-term instants.
type LiuYueJieQiView struct {
	LiuYueStandardTime string `json:"standard_time" jsonschema:"流月选择器时区标准时间（无 DST）。"`
	LiuYueStartDate    string `json:"start_date" jsonschema:"按当地标准日取的流月选择日期。"`
	JieqiStart         string `json:"jieqi_start" jsonschema:"节气月起日（节，含）。"`
	JieqiEnd           string `json:"jieqi_end" jsonschema:"下一节（不含）。"`
	BoundaryDay        bool   `json:"boundary_day" jsonschema:"输入日期是否为节边界日（归入新月）。"`
}

// LiuRiJieView locates the flow day on the standard civil date.
type LiuRiJieView struct {
	LiuRiStandardTime string `json:"standard_time" jsonschema:"流日选择器时区标准时间（无 DST）。"`
	LiuRiStandardDate string `json:"standard_date" jsonschema:"流日选择器的时区标准日（无 DST）。"`
}

// ZhuInteractionView is the two-layer (gan+zhi) interaction with one reference
// pillar; shared by flow-day/flow-hour upper-layer facts.
type ZhuInteractionView struct {
	ZhuLabel string                      `json:"zhu_label" jsonschema:"参照柱标签。"`
	GanRels  []SeriesGanRelationItemView `json:"gan_rels" jsonschema:"天干关系。"`
	ZhiRels  []SeriesZhiRelationItemView `json:"zhi_rels" jsonschema:"地支关系。"`
}

// LiuShiChenView locates the flow hour on its standard instant.
type LiuShiChenView struct {
	LiuShiStandardTime string     `json:"standard_time" jsonschema:"流时选择器时区标准时间（无 DST）。"`
	LiuShiStandardDate string     `json:"standard_date" jsonschema:"流时选择器的时区标准日（无 DST）。"`
	Shichen            ganzhi.Zhi `json:"shichen" jsonschema:"真太阳时时辰。"`
}

// XiaoYunItemView is one 小运 set for a virtual age range.
type XiaoYunItemView struct {
	LiuPai string                    `json:"liu_pai" jsonschema:"小运流派。"`
	QiFa   ClassicEvidence           `json:"qi_fa" jsonschema:"小运起法经典依据。"`
	Zhus   []XiaoYunItemZhusItemView `json:"zhus" jsonschema:"该学派小运柱列表。"`
}

// XiaoYunItemZhusItemView is one pillar inside a 小运 set.
type XiaoYunItemZhusItemView struct {
	Age     int             `json:"age" jsonschema:"虚岁。"`
	Gan     ganzhi.Gan      `json:"gan" jsonschema:"天干。"`
	Zhi     ganzhi.Zhi      `json:"zhi" jsonschema:"地支。"`
	Name    string          `json:"name" jsonschema:"名称。"`
	ShiShen *ganzhi.ShiShen `json:"shi_shen,omitempty" jsonschema:"十神。"`
}

// LiuQiView groups 流期干支 facts (干/支/五行/纳音/十神).
type LiuQiView struct {
	Gan       *ganzhi.Gan    `json:"gan,omitempty" jsonschema:"流期天干。"`
	Zhi       *ganzhi.Zhi    `json:"zhi,omitempty" jsonschema:"流期地支。"`
	GanWuxing *string        `json:"gan_wuxing,omitempty" jsonschema:"流期天干五行。"`
	NaYin     *string        `json:"na_yin,omitempty" jsonschema:"流期干支纳音。"`
	ShiShen   ganzhi.ShiShen `json:"shi_shen" jsonschema:"流期十神。"`
}

// RiZhuZuoYongView groups 流期对日主的生扶克制 (命理事实).
type RiZhuZuoYongView struct {
	Sheng int `json:"sheng" jsonschema:"流期是否生扶日主：0/1。"`
	Ke    int `json:"ke" jsonschema:"流期是否克制/耗泄日主：0/1。"`
}

// FlowGuanXiView groups 流期与命局/大运/流年/流日的干支关系. All four flow
// layers publish the same four keys, so one consumer path works across them.
type FlowGuanXiView struct {
	MingJuGuanXi  *[]ZhuInteractionView `json:"ming_ju_guan_xi,omitempty" jsonschema:"与命局的干支关系。"`
	DaYunGuanXi   *[]ZhuInteractionView `json:"da_yun_guan_xi,omitempty" jsonschema:"与大运的干支关系。"`
	LiuNianGuanXi *[]ZhuInteractionView `json:"liu_nian_guan_xi,omitempty" jsonschema:"与流年的干支关系。"`
	LiuRiGuanXi   *[]ZhuInteractionView `json:"liu_ri_guan_xi,omitempty" jsonschema:"与流日的干支关系。"`
}

// GongLiView groups 公历定位 (日历坐标), not命理边界.
type GongLiView struct {
	Year      int    `json:"nian,omitempty" jsonschema:"流期公历年。"`
	Month     int    `json:"yue,omitempty" jsonschema:"流期公历月。"`
	Date      string `json:"ri,omitempty" jsonschema:"流期公历日。"`
	HourRange string `json:"shi_chen_fan_wei,omitempty" jsonschema:"流时时辰区间。"`
}

// JieXianView groups 命理边界 (立春年界/节气月界/干支日界/真太阳时辰).
type JieXianView struct {
	NianJie *LiuNianResolvedView `json:"nian_jie,omitempty" jsonschema:"立春年界。"`
	JieQi   *LiuYueJieQiView     `json:"jie_qi,omitempty" jsonschema:"节气月界。"`
	RiJie   *LiuRiJieView        `json:"ri_jie,omitempty" jsonschema:"流日日界。"`
	ShiChen *LiuShiChenView      `json:"shi_chen,omitempty" jsonschema:"真太阳时辰。"`
}

// LiuNianOutputView aggregates 流年 by命理子域.
type LiuNianOutputView struct {
	LiuQi        LiuQiView                     `json:"liu_qi" jsonschema:"流年干支。"`
	RiZhuZuoYong RiZhuZuoYongView              `json:"ri_zhu_zuo_yong" jsonschema:"生扶克制日主。"`
	ShenSha      *[]SeriesShenshaItemView      `json:"shen_sha,omitempty" jsonschema:"流年神煞。"`
	FuYinFanYin  *[]LiuNianFuyinFanyinItemView `json:"fu_yin_fan_yin,omitempty" jsonschema:"伏吟反吟。"`
	GuanXi       FlowGuanXiView                `json:"guan_xi" jsonschema:"干支关系。"`
	GongLi       GongLiView                    `json:"gong_li" jsonschema:"公历定位。"`
	JieXian      JieXianView                   `json:"jie_xian" jsonschema:"命理边界。"`
}

// LiuYueOutputView aggregates 流月 by命理子域.
type LiuYueOutputView struct {
	LiuQi        LiuQiView                `json:"liu_qi" jsonschema:"流月干支。"`
	RiZhuZuoYong RiZhuZuoYongView         `json:"ri_zhu_zuo_yong" jsonschema:"生扶克制日主。"`
	ShenSha      *[]SeriesShenshaItemView `json:"shen_sha,omitempty" jsonschema:"流月神煞。"`
	GuanXi       FlowGuanXiView           `json:"guan_xi" jsonschema:"干支关系。"`
	GongLi       GongLiView               `json:"gong_li" jsonschema:"公历定位。"`
	JieXian      JieXianView              `json:"jie_xian" jsonschema:"命理边界。"`
}

// LiuRiOutputView aggregates 流日 by命理子域.
type LiuRiOutputView struct {
	LiuQi        LiuQiView                `json:"liu_qi" jsonschema:"流日干支。"`
	RiZhuZuoYong RiZhuZuoYongView         `json:"ri_zhu_zuo_yong" jsonschema:"生扶克制日主。"`
	ShenSha      *[]SeriesShenshaItemView `json:"shen_sha,omitempty" jsonschema:"流日神煞。"`
	GuanXi       FlowGuanXiView           `json:"guan_xi" jsonschema:"干支关系。"`
	GongLi       GongLiView               `json:"gong_li" jsonschema:"公历定位。"`
	JieXian      JieXianView              `json:"jie_xian" jsonschema:"命理边界。"`
}

// LiuShiOutputView aggregates 流时 by命理子域.
type LiuShiOutputView struct {
	LiuQi        LiuQiView        `json:"liu_qi" jsonschema:"流时干支。"`
	RiZhuZuoYong RiZhuZuoYongView `json:"ri_zhu_zuo_yong" jsonschema:"生扶克制日主。"`
	GuanXi       FlowGuanXiView   `json:"guan_xi" jsonschema:"干支关系。"`
	GongLi       GongLiView       `json:"gong_li" jsonschema:"公历定位。"`
	JieXian      JieXianView      `json:"jie_xian" jsonschema:"命理边界。"`
}

func encodeShiShenName(name string) ganzhi.ShiShen {
	for v := ganzhi.ShiShen(1); v <= 10; v++ {
		if ganzhi.DecodeShiShen(v) == name {
			return v
		}
	}
	return 0
}

func liuQiView(gan ganzhi.Gan, zhi ganzhi.Zhi, wuxing, naYin string, shiShen ganzhi.ShiShen) LiuQiView {
	g, z := gan, zhi
	w, n := wuxing, naYin
	return LiuQiView{
		Gan: &g, Zhi: &z,
		GanWuxing: &w, NaYin: &n,
		ShiShen: shiShen,
	}
}

func zhiInteractions(v []zhuInteraction) *[]ZhuInteractionView {
	if v == nil {
		return nil
	}
	out := make([]ZhuInteractionView, 0, len(v))
	for _, item := range v {
		out = append(out, zhuInteractionView(item))
	}
	return &out
}

func oneZhiInteraction(v zhuInteraction) *[]ZhuInteractionView {
	if v.ZhuLabel == "" && len(v.GanRels) == 0 && len(v.ZhiRels) == 0 {
		return nil
	}
	item := zhuInteractionView(v)
	return &[]ZhuInteractionView{item}
}

func natalGuanXi(ganRels *[]SeriesGanRelationItemView, zhiRels *[]SeriesZhiRelationItemView) *[]ZhuInteractionView {
	if ganRels == nil && zhiRels == nil {
		return nil
	}
	item := ZhuInteractionView{ZhuLabel: "命局"}
	if ganRels != nil {
		item.GanRels = *ganRels
	}
	if zhiRels != nil {
		item.ZhiRels = *zhiRels
	}
	return &[]ZhuInteractionView{item}
}

func shenShaView(v []ShenShaProjection) *[]SeriesShenshaItemView {
	if v == nil {
		return nil
	}
	out := make([]SeriesShenshaItemView, 0, len(v))
	for _, item := range v {
		out = append(out, shenshaItemView(item))
	}
	return &out
}

func fuYinFanYinView(v []FuYinFanYin) *[]LiuNianFuyinFanyinItemView {
	if v == nil {
		return nil
	}
	out := make([]LiuNianFuyinFanyinItemView, 0, len(v))
	for _, item := range v {
		out = append(out, fuYinFanYinItemView(item))
	}
	return &out
}

func zhuInteractionView(v zhuInteraction) ZhuInteractionView {
	return ZhuInteractionView{
		ZhuLabel: v.ZhuLabel,
		GanRels:  ganRelationViews(v.GanRels),
		ZhiRels:  zhiRelationViews(v.ZhiRels),
	}
}

func ganRelationView(v GanRelation) SeriesGanRelationItemView {
	ganA := v.GanA.String()
	return SeriesGanRelationItemView{
		GanA:     &ganA,
		GanB:     ganPtr(v.GanB),
		Relation: &v.Relation,
		Kind:     stringPtr(string(v.Kind)),
	}
}

func zhiRelationView(v ZhiRelation) SeriesZhiRelationItemView {
	zhiA := v.ZhiA.String()
	kind := string(v.Kind)
	return SeriesZhiRelationItemView{
		Explanation: &v.Detail,
		Kind:        &kind,
		ZhiA:        &zhiA,
		ZhiB:        zhiPtr(v.ZhiB),
	}
}

func ganRelationViews(v []GanRelation) []SeriesGanRelationItemView {
	if v == nil {
		return nil
	}
	out := make([]SeriesGanRelationItemView, 0, len(v))
	for _, item := range v {
		ganA := item.GanA.String()
		out = append(out, SeriesGanRelationItemView{
			GanA:     &ganA,
			GanB:     ganPtr(item.GanB),
			Relation: &item.Relation,
			Kind:     stringPtr(string(item.Kind)),
		})
	}
	return out
}

func zhiRelationViews(v []ZhiRelation) []SeriesZhiRelationItemView {
	if v == nil {
		return nil
	}
	out := make([]SeriesZhiRelationItemView, 0, len(v))
	for _, item := range v {
		zhiA := item.ZhiA.String()
		kind := string(item.Kind)
		out = append(out, SeriesZhiRelationItemView{
			Explanation: &item.Detail,
			Kind:        &kind,
			ZhiA:        &zhiA,
			ZhiB:        zhiPtr(item.ZhiB),
		})
	}
	return out
}

func shenshaItemView(v ShenShaProjection) SeriesShenshaItemView {
	var description *string
	if v.Description != "" {
		description = &v.Description
	}
	return SeriesShenshaItemView{
		Name:        LiuNianShenShaName(v.Name),
		Category:    string(v.Category),
		Description: description,
		RuleID:      v.RuleID,
		Basis:       v.Basis,
	}
}

func fuYinFanYinItemView(v FuYinFanYin) LiuNianFuyinFanyinItemView {
	return LiuNianFuyinFanyinItemView{
		NatalIndex:  &v.NatalIndex,
		Kind:        &v.Kind,
		Explanation: &v.Detail,
	}
}

func nianJieView(v LiuNianJie) *LiuNianResolvedView {
	return &LiuNianResolvedView{
		LiuNianStandardTime: v.StandardTime,
		LiuNianStartDate:    v.StartDate,
		LichunYear:          v.LichunYear,
		LichunStart:         v.LichunStart,
		LichunEnd:           v.LichunEnd,
		BoundaryDay:         v.BoundaryDay,
	}
}

func yueJieView(v LiuYueJieQi) *LiuYueJieQiView {
	return &LiuYueJieQiView{
		LiuYueStandardTime: v.StandardTime,
		LiuYueStartDate:    v.StartDate,
		JieqiStart:         v.JieqiStart,
		JieqiEnd:           v.JieqiEnd,
		BoundaryDay:        v.BoundaryDay,
	}
}

func riJieView(v LiuRiJie) *LiuRiJieView {
	return &LiuRiJieView{
		LiuRiStandardTime: v.StandardTime,
		LiuRiStandardDate: v.StandardDate,
	}
}

func shiChenView(v LiuShiChen) *LiuShiChenView {
	shichen := encodeZhi(v.Shichen)
	return &LiuShiChenView{
		LiuShiStandardTime: v.StandardTime,
		LiuShiStandardDate: v.StandardDate,
		Shichen:            shichen,
	}
}

func zuoYongView(sheng, ke int) RiZhuZuoYongView {
	return RiZhuZuoYongView{Sheng: sheng, Ke: ke}
}

// View aggregates 流年 by命理子域.
func (v LiuNian) View() LiuNianOutputView {
	return LiuNianOutputView{
		LiuQi:        liuQiView(v.NianGan, v.NianZhi, v.NianGanWuxing, v.LiuNianNaYin, encodeShiShenName(v.ShiShen)),
		RiZhuZuoYong: zuoYongView(v.ShengRi, v.KeRi),
		ShenSha:      shenShaView(v.ShenSha),
		FuYinFanYin:  fuYinFanYinView(v.FuYinFanYin),
		GuanXi:       FlowGuanXiView{MingJuGuanXi: zhiInteractions(v.NatalInteractions), DaYunGuanXi: zhiInteractions(v.DaYunInteractions)},
		GongLi:       GongLiView{Year: v.Year},
		JieXian:      JieXianView{NianJie: nianJieView(v.NianJie)},
	}
}

// View aggregates 流月 by命理子域.
func (v LiuYue) View() LiuYueOutputView {
	var ganRels *[]SeriesGanRelationItemView
	if v.GanRels != nil {
		out := make([]SeriesGanRelationItemView, 0, len(v.GanRels))
		for _, item := range v.GanRels {
			out = append(out, ganRelationView(item))
		}
		ganRels = &out
	}
	var zhiRels *[]SeriesZhiRelationItemView
	if v.ZhiRels != nil {
		out := make([]SeriesZhiRelationItemView, 0, len(v.ZhiRels))
		for _, item := range v.ZhiRels {
			out = append(out, zhiRelationView(item))
		}
		zhiRels = &out
	}
	return LiuYueOutputView{
		LiuQi:        liuQiView(v.YueGan, v.YueZhi, v.YueGanWuxing, ganzhi.NayinLabel(v.YueGan, v.YueZhi), encodeShiShenName(v.ShiShen)),
		RiZhuZuoYong: zuoYongView(v.ShengRi, v.KeRi),
		ShenSha:      shenShaView(v.ShenSha),
		GuanXi: FlowGuanXiView{
			MingJuGuanXi:  natalGuanXi(ganRels, zhiRels),
			DaYunGuanXi:   oneZhiInteraction(v.DaYunInteraction),
			LiuNianGuanXi: oneZhiInteraction(v.LiuNianInteraction),
		},
		GongLi:  GongLiView{Year: v.Year, Month: v.Month},
		JieXian: JieXianView{JieQi: yueJieView(v.JieQi)},
	}
}

// View aggregates 流日 by命理子域.
func (v LiuRi) View() LiuRiOutputView {
	var ganRels *[]SeriesGanRelationItemView
	if v.GanRels != nil {
		out := make([]SeriesGanRelationItemView, 0, len(v.GanRels))
		for _, item := range v.GanRels {
			out = append(out, ganRelationView(item))
		}
		ganRels = &out
	}
	var zhiRels *[]SeriesZhiRelationItemView
	if v.ZhiRels != nil {
		out := make([]SeriesZhiRelationItemView, 0, len(v.ZhiRels))
		for _, item := range v.ZhiRels {
			out = append(out, zhiRelationView(item))
		}
		zhiRels = &out
	}
	return LiuRiOutputView{
		LiuQi:        liuQiView(v.RiGan, v.RiZhi, ganzhi.DecodeWuxing(ganzhi.GanWuxing(v.RiGan)), v.DayNaYin, encodeShiShenName(v.ShiShen)),
		RiZhuZuoYong: zuoYongView(v.ShengRi, v.KeRi),
		ShenSha:      shenShaView(v.ShenSha),
		GuanXi: FlowGuanXiView{
			MingJuGuanXi:  natalGuanXi(ganRels, zhiRels),
			DaYunGuanXi:   oneZhiInteraction(v.DaYunInteraction),
			LiuNianGuanXi: oneZhiInteraction(v.LiuNianInteraction),
		},
		GongLi:  GongLiView{Date: v.Date},
		JieXian: JieXianView{RiJie: riJieView(v.RiJie)},
	}
}

// View aggregates 流时 by命理子域.
func (v LiuShi) View() LiuShiOutputView {
	var ganRels *[]SeriesGanRelationItemView
	if v.GanRels != nil {
		out := make([]SeriesGanRelationItemView, 0, len(v.GanRels))
		for _, item := range v.GanRels {
			out = append(out, ganRelationView(item))
		}
		ganRels = &out
	}
	var zhiRels *[]SeriesZhiRelationItemView
	if v.ZhiRels != nil {
		out := make([]SeriesZhiRelationItemView, 0, len(v.ZhiRels))
		for _, item := range v.ZhiRels {
			out = append(out, zhiRelationView(item))
		}
		zhiRels = &out
	}
	return LiuShiOutputView{
		LiuQi:        liuQiView(v.ShiGan, v.ShiZhi, ganzhi.DecodeWuxing(ganzhi.GanWuxing(v.ShiGan)), ganzhi.NayinLabel(v.ShiGan, v.ShiZhi), encodeShiShenName(v.ShiShen)),
		RiZhuZuoYong: zuoYongView(v.ShengRi, v.KeRi),
		GuanXi: FlowGuanXiView{
			MingJuGuanXi:  natalGuanXi(ganRels, zhiRels),
			DaYunGuanXi:   oneZhiInteraction(v.DaYunInteraction),
			LiuNianGuanXi: oneZhiInteraction(v.LiuNianInteraction),
			LiuRiGuanXi:   oneZhiInteraction(v.LiuRiInteraction),
		},
		GongLi:  GongLiView{HourRange: v.Time},
		JieXian: JieXianView{ShiChen: shiChenView(v.ShiChen)},
	}
}

// View projects the XiaoYunSet onto its domain output view.
func (v XiaoYunSet) View() XiaoYunItemView {
	view := XiaoYunItemView{
		LiuPai: displayFromBazi(xiaoYunLiuPaiDisplay, v.Method), QiFa: v.Basis,
		Zhus: make([]XiaoYunItemZhusItemView, 0, len(v.Zhus)),
	}
	for _, zhu := range v.Zhus {
		shiShen := encodeShiShenName(zhu.ShiShen)
		view.Zhus = append(view.Zhus, XiaoYunItemZhusItemView{
			Age: zhu.Age, Gan: zhu.Gan, Zhi: zhu.Zhi, Name: zhu.Name,
			ShiShen: &shiShen,
		})
	}
	return view
}
