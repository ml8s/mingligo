package qimen

import (
	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// TianPanSymbol binds a heaven-plate star to the gan carried from its home palace.
type TianPanSymbol struct {
	Gan  ganzhi.Gan `json:"gan"`
	Star StarIndex  `json:"xing"`
}

// PalaceIdentity is a palace's name and optional inner/outer ring index.
type PalaceIdentity struct {
	Name      string `json:"name"`
	Luoshu    int    `json:"luoshu"`
	RingIndex *int   `json:"ring_index,omitempty"`
}

// BranchPalace maps one earthly branch to its palace position.
type BranchPalace struct {
	Branch ganzhi.Zhi `json:"zhi"`
	Gong   GongIndex  `json:"gong"`
}

// Gong holds all layers of information for one 宫。
type Gong struct {
	AnGan        ganzhi.Gan      `json:"an_gan"`
	HiddenPillar string          `json:"an_gan_zhi,omitempty"`
	DiPanGan     ganzhi.Gan      `json:"di_pan_gan"`
	Gong         PalaceIdentity  `json:"gong"`
	Door         DoorIndex       `json:"men,omitempty"`
	DoorSet      bool            `json:"men_present"`
	Shen         string          `json:"shen,omitempty"`
	ShenSymbol   string          `json:"shen_symbol,omitempty"`
	SpiritSet    bool            `json:"shen_present"`
	TianPan      []TianPanSymbol `json:"tian_pan,omitempty"`
	TianPanGan   *ganzhi.Gan     `json:"tian_pan_gan,omitempty"`
	Spirit       SpiritIndex     `json:"-"`
}

// Board is the complete 奇门遁甲排盘 (rotating, flying, or Golden Mirror).
type Board struct {
	GongWei        [9]Gong         `json:"gong_wei"`
	Jushu          int             `json:"jushu"`
	KongWang       [2]BranchPalace `json:"kong_wang"`
	MaXing         BranchPalace    `json:"ma_xing"`
	NianGan        ganzhi.Gan      `json:"nian_gan"`
	NianZhi        ganzhi.Zhi      `json:"nian_zhi"`
	RiGan          ganzhi.Gan      `json:"ri_gan"`
	RiZhi          ganzhi.Zhi      `json:"ri_zhi"`
	HourGan        ganzhi.Gan      `json:"shi_gan"`
	HourZhi        ganzhi.Zhi      `json:"shi_zhi"`
	WuBuYuShi      bool            `json:"wu_bu_yu_shi"`
	YinDun         bool            `json:"yin_dun"`
	YueGan         ganzhi.Gan      `json:"yue_gan"`
	YueZhi         ganzhi.Zhi      `json:"yue_zhi"`
	DutyStar       StarIndex       `json:"zhi_fu_xing"`
	DutyDoor       DoorIndex       `json:"zhi_shi_men"`
	School         School          `json:"-"`
	LeadGan        ganzhi.Gan      `json:"-"`
	LeadZhi        ganzhi.Zhi      `json:"-"`
	DutyStarPalace GongIndex       `json:"-"`
	DutyDoorPalace GongIndex       `json:"-"`
}

// duty holds the value符 star and value使 door.
type duty struct {
	Star   StarIndex
	Door   DoorIndex
	Palace GongIndex
}

// juShu holds the result of dingju determination.
type juShu struct {
	Method      Method
	Number      int
	YinDun      bool
	Yuan        Yuan
	JieQi       tianwen.JieQi
	YongJuJieQi string
	ZhiRunState ZhiRunState
	Quarter     *quarterInfo
}

// TianQinRule is one 天禽星 lodging rule variant.
type TianQinRule struct {
	Star                  string `json:"xing"`
	HomeGong              string `json:"home_gong"`
	LodgingGong           string `json:"lodging_gong"`
	Follows               string `json:"follows"`
	CarriesCenterEarthGan bool   `json:"carries_center_earth_gan"`
	LodgingRule           string `json:"lodging_rule"`
}

// ChartMethod is the resolved method description attached to a chart.
type ChartMethod struct {
	Scope            string        `json:"scope"`
	School           string        `json:"school"`
	DingjuMethod     string        `json:"dingju_method,omitempty"`
	QuarterRule      string        `json:"quarter_rule,omitempty"`
	BaseDingjuMethod string        `json:"base_dingju_method,omitempty"`
	MethodSource     string        `json:"method_source"`
	DayBoundary      string        `json:"day_boundary"`
	SpiritMode       string        `json:"shen_mode"`
	Geometry         string        `json:"geometry"`
	StarMode         string        `json:"xing_mode"`
	DoorMode         string        `json:"men_mode"`
	SpiritFlight     string        `json:"shen_flight"`
	TianQin          *TianQinRule  `json:"tian_qin,omitempty"`
	JieQi            string        `json:"jie_qi"`
	YongJuJieQi      string        `json:"yong_ju_jie_qi"`
	Yuan             string        `json:"yuan"`
	ZhiRunState      string        `json:"zhi_run_state,omitempty"`
	LeadPillar       PillarInfo    `json:"lead_pillar"`
	LeadXunShou      PillarInfo    `json:"lead_xun_shou"`
	LeadXunShouGong  GongIndex     `json:"lead_xun_shou_gong"`
	DayFuTou         PillarInfo    `json:"day_fu_tou"`
	Quarter          *ChartQuarter `json:"quarter,omitempty"`
}

// PillarInfo is one duty-pillar level (年/月/日/时) description.
type PillarInfo struct {
	Name  string `json:"name"`
	Gan   string `json:"gan"`
	Zhi   string `json:"zhi"`
	LiuYi string `json:"liu_yi,omitempty"`
}

// GanInteraction represents a 十干克应 between earth and heaven gan.
type GanInteraction struct {
	Gong       GongIndex  `json:"gong"`
	DiPanGan   ganzhi.Gan `json:"di_pan_gan"`
	TianPanGan ganzhi.Gan `json:"tian_pan_gan"`
	Name       string     `json:"name"`
	Meaning    string     `json:"meaning"`
	Auspicious bool       `json:"auspicious"`
}

// MenInteraction represents an 八门克应 for a door in a specific gong.
type MenInteraction struct {
	Door    DoorIndex `json:"men,omitempty"`
	Gong    GongIndex `json:"gong,omitempty"`
	Name    string    `json:"name"`
	Meaning string    `json:"meaning"`
}

// Pattern represents a detected 格局 in the board.
type Pattern struct {
	Kind        string            `json:"kind,omitempty" jsonschema:"格局类别：liu_yi_ji_xing/san_qi_ru_mu/you_hun_ru_mu 等；general 可省略。"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Basis       evidence.Evidence `json:"basis" jsonschema:"行级命理证据。"`
	Auspicious  bool              `json:"auspicious"`
	GongWei     []GongIndex       `json:"gong_wei,omitempty"`
}

type patternRule struct {
	Kind             string
	Name             string
	Description      string
	Evidence         evidence.Evidence
	Auspicious       bool
	RequiresDutyDoor bool
	DutyStarPosition DutyStarPosition
	Conditions       []patternCondition
}

type patternCondition struct {
	HeavenGan []ganzhi.Gan
	EarthGan  []ganzhi.Gan
	Doors     []DoorIndex
	Spirits   []SpiritIndex
	Palaces   []GongIndex
}
