package bazi

import (
	"testing"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// 《三车一览·卷五·论天厨禄贵》原文按食神禄位逐干给出十干表，
// 其中明言“丙人以戊为食神，戊禄在巳，所以丙人见巳”。
// 此测试锁住数据表，防止丙位再漂移为申或其他支。
func TestTianChuMatchesClassicFoodGodLuRule(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("load bazi data: %v", err)
	}
	want := map[ganzhi.Gan]ganzhi.Zhi{
		ganzhi.GanJia:  ganzhi.ZhiSi,
		ganzhi.GanYi:   ganzhi.ZhiWu,
		ganzhi.GanBing: ganzhi.ZhiSi,
		ganzhi.GanDing: ganzhi.ZhiWu,
		ganzhi.GanWu:   ganzhi.ZhiShen,
		ganzhi.GanJi:   ganzhi.ZhiYou,
		ganzhi.GanGeng: ganzhi.ZhiHai,
		ganzhi.GanXin:  ganzhi.ZhiZi,
		ganzhi.GanRen:  ganzhi.ZhiYin,
		ganzhi.GanGui:  ganzhi.ZhiMao,
	}
	for gan, wantZhi := range want {
		got := tianChuLookup[gan]
		if len(got) != 1 || got[0] != wantZhi {
			t.Fatalf("%s 天厨 = %v, want [%s]", ganzhi.GanName(gan), got, ganzhi.ZhiName(wantZhi))
		}
	}
}

func TestTianChuRequiresFoodGodAndLuBranch(t *testing.T) {
	if err := Load(); err != nil {
		t.Fatalf("load bazi data: %v", err)
	}
	tests := []struct {
		name        string
		dayGan      ganzhi.Gan
		monthGan    ganzhi.Gan
		dayZhi      ganzhi.Zhi
		wantTianChu bool
	}{
		{name: "甲见丙巳全", dayGan: ganzhi.GanJia, monthGan: ganzhi.GanBing, dayZhi: ganzhi.ZhiSi, wantTianChu: true},
		{name: "甲见巳无丙非天厨", dayGan: ganzhi.GanJia, monthGan: ganzhi.GanWu, dayZhi: ganzhi.ZhiSi, wantTianChu: false},
		{name: "丙见戊巳全", dayGan: ganzhi.GanBing, monthGan: ganzhi.GanWu, dayZhi: ganzhi.ZhiSi, wantTianChu: true},
		{name: "丙见巳无戊非天厨", dayGan: ganzhi.GanBing, monthGan: ganzhi.GanJia, dayZhi: ganzhi.ZhiSi, wantTianChu: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bz := ganzhi.Bazi{
				Nian: ganzhi.Zhu{Gan: ganzhi.GanGui, Zhi: ganzhi.ZhiChou},
				Yue:  ganzhi.Zhu{Gan: tt.monthGan, Zhi: ganzhi.ZhiYin},
				Ri:   ganzhi.Zhu{Gan: tt.dayGan, Zhi: tt.dayZhi},
				Shi:  ganzhi.Zhu{Gan: ganzhi.GanGeng, Zhi: ganzhi.ZhiWu},
			}
			ss := shenShaProjections(bz, ganzhi.Male)
			// 月支寅不是天厨位；若同时检查日支，可精确锁定禄位支上的落宫。
			got := hasShenShaName(ss, "天厨贵人")
			if tt.wantTianChu != got {
				t.Fatalf("天厨贵人 = %v, want %v", got, tt.wantTianChu)
			}
		})
	}
}
