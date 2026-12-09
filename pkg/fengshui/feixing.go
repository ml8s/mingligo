package fengshui

import "github.com/ml8s/mingligo/pkg/ganzhi"

// FlyingStar holds a single purple-white flying star (紫白飞星).
type FlyingStar struct {
	Number  int           `json:"number"`
	Color   string        `json:"color"`
	Name    string        `json:"name"`
	Element ganzhi.Wuxing `json:"wuxing"`
}

// StarByNumber returns the flying star for a given number (1-9).
func StarByNumber(n int) FlyingStar {
	if err := Load(); err != nil {
		return FlyingStar{}
	}
	if n >= 1 && n <= 9 {
		return starTable[n]
	}
	return FlyingStar{}
}

// FlyingOrder returns a copy of the standard luoshu flying order so callers
// cannot mutate the domain's shared flight table.
func FlyingOrder() [8]int {
	if err := Load(); err != nil {
		return [8]int{}
	}
	return luoshuFlyOrder
}
