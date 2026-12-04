package bazi

import (
	"reflect"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// 生产入口按 chart 消费流年/流月/流日/流时/小运；
// 本测试锁定"offset 序列化不改变结果"的性质。
func TestFlowProjectionsNormalizeOffset(t *testing.T) {
	atZ, err := time.Parse(time.RFC3339Nano, "1990-05-20T04:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	atOffset, err := time.Parse(time.RFC3339Nano, "1990-05-20T12:00:00+08:00")
	if err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}

	chartZ, err := ComputeChart(tianwen.StandardLocalTime(atZ, loc), 116.407526, ganzhi.Male)
	if err != nil {
		t.Fatalf("compute chart: %v", err)
	}
	chartOffset, err := ComputeChart(tianwen.StandardLocalTime(atOffset, loc), 116.407526, ganzhi.Male)
	if err != nil {
		t.Fatalf("compute chart: %v", err)
	}
	if !reflect.DeepEqual(chartZ, chartOffset) {
		t.Fatal("offset serialization changed chart")
	}

	cases := []struct {
		name string
		run  func(chart Chart) any
	}{
		{"liunian", func(c Chart) any {
			liuNianTime1, err := resolveLiuNianTimeForDate(tianwen.NewDate(2026, 6, 15))
			if err != nil {
				t.Fatalf("resolve liunian time 2026: %v", err)
			}
			v, err := computeLiuNianFromTime(c.Core(), liuNianTime1)
			if err != nil {
				t.Fatalf("computeLiuNian 2026: %v", err)
			}
			return v
		}},
		{"liuyue", func(c Chart) any {
			liuYueTime, err := resolveLiuYueTime(tianwen.NewDate(2026, 5, 15).Time(), time.UTC)
			if err != nil {
				t.Fatal(err)
			}
			v, err := computeLiuYueFromTime(c.Core(), liuYueTime)
			if err != nil {
				t.Fatal(err)
			}
			return v
		}},
		{"liuri", func(c Chart) any {
			lt, err := resolveLiuRiTimeForDate(tianwen.NewDate(2026, 5, 20))
			if err != nil {
				t.Fatal(err)
			}
			v, err := computeLiuRi(c.Core().ToBazi(), lt, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			return v
		}},
		{"liushi", func(c Chart) any {
			v := computeLiuShi(c.Core().ToBazi(), resolveTestLiuShi(t, 2026, 5, 20, 12, 30), flowRefs{})
			if err != nil {
				t.Fatal(err)
			}
			return v
		}},
		{"xiaoyun", func(c Chart) any {
			return computeXiaoYun(c.Core().ToBazi(), c.Core().Gender, 3)
		}},
	}
	for _, tc := range cases {
		z, o := tc.run(chartZ), tc.run(chartOffset)
		if !reflect.DeepEqual(z, o) {
			t.Fatalf("offset serialization changed %s", tc.name)
		}
	}
}
