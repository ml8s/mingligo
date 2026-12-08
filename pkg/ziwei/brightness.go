package ziwei

// Branch anchors used by textual pattern boundaries.
const (
	zhiZi   Zhi = 1
	zhiChen Zhi = 5
	zhiWu   Zhi = 7
	zhiXu   Zhi = 11
)

var miaoWangTable [14][12]Brightness

func brightnessFrom(s string) Brightness {
	for i, name := range brightnessNames {
		if name == s {
			return Brightness(i)
		}
	}
	return Ping
}

var minorBrightnessTable [2][12]Brightness // 由 data loader 从 miao_wang.json minor_wang 填充（行序文昌/文曲，列序子丑…亥）

func miaoWang(star StarIndex, zhi Zhi) Brightness {
	if star < 0 || int(star) >= 14 {
		// 文昌/文曲有亮度表（iztro minor_star_brightness）——其余辅星无表返回平
		if star == WenChang || star == WenQu {
			idx := 0
			if star == WenQu {
				idx = 1
			}
			return minorBrightnessTable[idx][zhi-1]
		}
		return Ping
	}
	// Convert Mingli Zhi (子=1) to iztro 安星索引 (寅=0 安星序)
	anXingIdx := (zhi + 9) % 12
	if int(anXingIdx) < 0 || int(anXingIdx) >= 12 {
		return Ping
	}
	return miaoWangTable[star][anXingIdx]
}
