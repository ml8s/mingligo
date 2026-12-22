package bazhai

import (
	"fmt"

	"github.com/ml8s/mingligo/pkg/evidence"
)

// This file defines the domain-owned, domain-aggregated output views of the
// Bazhai tools. The views mirror the domain fields into output contracts with
// jsonschema tags; tags are inert metadata read only when a consumer reflects
// the type for its schema.

// GuaXiangView is a bagua trigram.
type GuaXiangView struct {
	Index   int    `json:"gong_shu" jsonschema:"洛书宫数。"`
	Name    string `json:"gua_ming" jsonschema:"卦名。"`
	Wuxing  string `json:"wuxing" jsonschema:"卦五行。"`
	YinYang string `json:"yin_yang" jsonschema:"卦阴阳。"`
}

// MingGuaXiangView is the命卦 result.
type MingGuaXiangView struct {
	Gua          GuaXiangView `json:"gua" jsonschema:"命卦。"`
	Group        LifeGroup    `json:"dong_xi_si_ming" jsonschema:"东四命或西四命。"`
	YearBoundary string       `json:"nian_jie" jsonschema:"年界：立春。"`
}

// SiJiSiXiongFangView groups四吉四凶方向.
type SiJiSiXiongFangView struct {
	ShengQi []string `json:"sheng_qi" jsonschema:"生气方。"`
	TianYi  []string `json:"tian_yi" jsonschema:"天医方。"`
	YanNian []string `json:"yan_nian" jsonschema:"延年方。"`
	FuWei   []string `json:"fu_wei" jsonschema:"伏位方。"`
	HuoHai  []string `json:"huo_hai" jsonschema:"祸害方。"`
	WuGui   []string `json:"wu_gui" jsonschema:"五鬼方。"`
	LiuSha  []string `json:"liu_sha" jsonschema:"六煞方。"`
	JueMing []string `json:"jue_ming" jsonschema:"绝命方。"`
}

// NianXingView is one palace's purple-white flying star.
type NianXingView struct {
	GongNum  int    `json:"gong_shu" jsonschema:"洛书宫数。"`
	Xing     int    `json:"xing" jsonschema:"紫白星数。"`
	XingName string `json:"xing_ming" jsonschema:"紫白星名。"`
	Wuxing   string `json:"wuxing" jsonschema:"星五行。"`
	RuZhong  bool   `json:"ru_zhong" jsonschema:"是否入中。"`
}

// ChuShengNianBaiXingView groups出生年紫白飞星.
type ChuShengNianBaiXingView struct {
	Year    int            `json:"nian" jsonschema:"立春年份。"`
	RuZhong string         `json:"ru_zhong" jsonschema:"入中紫白星。"`
	Palaces []NianXingView `json:"gong_wei" jsonschema:"九宫紫白星。"`
}

// MingGuaPanView is the domain-aggregated output of a Bazhai chart.
type MingGuaPanView struct {
	MingGua         MingGuaXiangView           `json:"ming_gua" jsonschema:"命卦。"`
	SiJiSiXiongFang SiJiSiXiongFangView        `json:"si_ji_si_xiong_fang" jsonschema:"四吉四凶方向。"`
	YearStars       ChuShengNianBaiXingView    `json:"chu_sheng_nian_xing" jsonschema:"出生年紫白飞星。"`
	Evidence        []evidence.SubjectEvidence `json:"evidence" jsonschema:"命卦、方向分组与年度飞星的主体化依据。"`
}

// MenZhuZaoView groups the门主灶 assessment (bazhai_layout tool output).
type MenZhuZaoView struct {
	DongXiSiMing LifeGroup                  `json:"dong_xi_si_ming" jsonschema:"东四命或西四命。"`
	MingGua      string                     `json:"ming_gua" jsonschema:"命卦。"`
	Door         DoorStoveInfo              `json:"men" jsonschema:"门位判断。"`
	Master       DoorStoveInfo              `json:"zhu" jsonschema:"主卧判断。"`
	Stove        DoorStoveInfo              `json:"zao" jsonschema:"灶位判断。"`
	Evidence     []evidence.SubjectEvidence `json:"evidence" jsonschema:"东西四命、方向分组与门主灶的主体化依据。"`
}

// View produces the domain-aggregated output from the computed chart.
func (c Chart) View() (MingGuaPanView, error) {
	stars := ChuShengNianBaiXingView{
		Year: c.YearStars.Year, RuZhong: c.YearStars.RuZhong,
	}
	stars.Palaces = make([]NianXingView, 0, len(c.YearStars.Palaces))
	for _, p := range c.YearStars.Palaces {
		stars.Palaces = append(stars.Palaces, NianXingView{
			GongNum: p.GongNum, Xing: p.Xing, XingName: p.XingName,
			Wuxing: p.Wuxing, RuZhong: p.RuZhong,
		})
	}
	evidence, err := subjectEvidence(c.Provenance, map[string][]string{
		"bazhai.ming_gua_formula":    {"bazhai.ming_gua"},
		"bazhai.east_west_groups":    {"bazhai.ming_gua"},
		"bazhai.you_xing_patterns":   {"bazhai.direction_groups"},
		"bazhai.you_xing_ratings":    {"bazhai.direction_groups"},
		"bazhai.annual_purple_white": {"bazhai.year_stars"},
	})
	if err != nil {
		return MingGuaPanView{}, err
	}
	return MingGuaPanView{
		MingGua: MingGuaXiangView{
			Gua: GuaXiangView{
				Index: c.MingGua.Gua.Index, Name: c.MingGua.Gua.Name,
				Wuxing: c.MingGua.Gua.Wuxing, YinYang: c.MingGua.Gua.YinYang,
			},
			Group: c.MingGua.Group, YearBoundary: c.MingGua.YearBoundary,
		},
		SiJiSiXiongFang: SiJiSiXiongFangView{
			ShengQi: c.BaZhaiDirs.ShengQi, TianYi: c.BaZhaiDirs.TianYi,
			YanNian: c.BaZhaiDirs.YanNian, FuWei: c.BaZhaiDirs.FuWei,
			HuoHai: c.BaZhaiDirs.HuoHai, WuGui: c.BaZhaiDirs.WuGui,
			LiuSha: c.BaZhaiDirs.LiuSha, JueMing: c.BaZhaiDirs.JueMing,
		},
		YearStars: stars,
		Evidence:  evidence,
	}, nil
}

// subjectEvidence converts selected provenance facts into explicit output
// subjects. A fact may support more than one conclusion.
func subjectEvidence(facts []evidence.Fact, subjectsByFact map[string][]string) ([]evidence.SubjectEvidence, error) {
	output := make([]evidence.SubjectEvidence, 0, len(facts))
	for _, fact := range facts {
		subjects := subjectsByFact[fact.ID]
		if len(subjects) == 0 {
			return nil, fmt.Errorf("provenance fact %q has no output subject", fact.ID)
		}
		for _, subject := range subjects {
			item, err := evidence.NewSubjectEvidence(subject, fact)
			if err != nil {
				return nil, err
			}
			output = append(output, item)
		}
	}
	return output, nil
}

// View produces the domain-aggregated layout assessment output.
func (r LayoutResult) View() (MenZhuZaoView, error) {
	evidence, err := subjectEvidence(r.Provenance, map[string][]string{
		"bazhai.east_west_groups":  {"bazhai.layout.dong_xi_si_ming"},
		"bazhai.you_xing_patterns": {"bazhai.layout.direction_groups"},
		"bazhai.you_xing_ratings":  {"bazhai.layout.direction_groups"},
		"bazhai.door_master_stove": {
			"bazhai.layout.door",
			"bazhai.layout.master",
			"bazhai.layout.stove",
		},
	})
	if err != nil {
		return MenZhuZaoView{}, err
	}
	return MenZhuZaoView{
		Evidence:     evidence,
		DongXiSiMing: r.Group,
		MingGua:      r.MingGua,
		Door:         r.Door,
		Master:       r.Master,
		Stove:        r.Stove,
	}, nil
}
