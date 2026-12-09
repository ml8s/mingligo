package xuankong

// Flying-star feng shui time system. Pure arithmetic from base year 1864.
// Each 运 (period) lasts 20 years. Three 运 = one 元 (60 years).
// 上元: 一运(1864) → 二运(1884) → 三运(1904)
// 中元: 四运(1924) → 五运(1944) → 六运(1964)
// 下元: 七运(1984) → 八运(2004) → 九运(2024)

const baseYear = 1864 // 上元一运起始年
const periodLength = 20

// SanYuanYun holds the 三元九运 classification for a given year.
type SanYuanYun struct {
	Year         int     `json:"year"`
	Yuan         Yuan    `json:"yuan"`       // 上元/中元/下元
	YunNumber    int     `json:"yun_number"` // 1-9
	YunName      YunName `json:"yun_name"`   // 一运...九运
	StartYear    int     `json:"start_year"` // this period's start year
	EndYear      int     `json:"end_year"`   // this period's end year
	YearBoundary string  `json:"year_boundary"`
	ZhengShen    int     `json:"zheng_shen"` // 当运正神（运级基础量）
	LingShen     int     `json:"ling_shen"`  // 当运零神
}

// computeSanYuanYun determines which 元 and 运 a given year belongs to. It is
// internal; xuankong.ComputeChart exposes the standard-time board entry.

func computeSanYuanYun(year int) SanYuanYun {
	if year < baseYear {
		year = baseYear
	}
	yunIdx := (year - baseYear) / periodLength // 0-8+
	yunNum := (yunIdx % 9) + 1

	yuanIdx := yunIdx / 3
	var yuanName Yuan
	switch yuanIdx % 3 {
	case 0:
		yuanName = YuanShang
	case 1:
		yuanName = YuanZhong
	case 2:
		yuanName = YuanXia
	default: // beyond 180 years, cycle repeats
		yuanName = YuanShang
	}

	startYear := baseYear + yunIdx*periodLength
	endYear := startYear + periodLength - 1

	zheng, ling := SanYuanYun{Year: year, YunNumber: yunNum, StartYear: startYear}.positiveZeroShen()
	return SanYuanYun{
		Year:         year,
		Yuan:         yuanName,
		YunNumber:    yunNum,
		YunName:      yunNames[yunNum],
		StartYear:    startYear,
		EndYear:      endYear,
		YearBoundary: "立春",
		ZhengShen:    zheng,
		LingShen:     ling,
	}
}

// positiveZeroShen 返回本运（正神, 零神）。
// 权威（《沈氏玄空学》三元九运正零神）：正神=当令旺星、零神=合十失运星；
// 中元五运五黄无卦，前十年寄坤（二为正神、八为零神）、后十年寄艮（八为正神、二为零神）。

func (y SanYuanYun) positiveZeroShen() (int, int) {
	if y.YunNumber == 5 {
		if y.Year-y.StartYear < 10 {
			return 2, 8 // 五运前十年寄坤
		}
		return 8, 2 // 五运后十年寄艮
	}
	return y.YunNumber, 10 - y.YunNumber
}
