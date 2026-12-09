package bazi

import (
	"errors"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

func validCoreForContract(t *testing.T) Core {
	t.Helper()
	core, err := ComputeCore(time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600)), 116.4, ganzhi.Male)
	if err != nil {
		t.Fatal(err)
	}
	return core
}

func TestCoreRejectsInvalidDirectInput(t *testing.T) {
	core := validCoreForContract(t)
	tests := []struct {
		name     string
		mutation func(Core) Core
	}{
		{
			name: "empty pillar",
			mutation: func(core Core) Core {
				core.Pillars[2] = ganzhi.Zhu{}
				return core
			},
		},
		{
			name: "nayin mismatch",
			mutation: func(core Core) Core {
				core.NaYin[2] = "wrong"
				return core
			},
		},
		{
			name: "missing yue-ling",
			mutation: func(core Core) Core {
				core.YueLingSegment = YueLingSegment{}
				return core
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			invalid := tt.mutation(core)
			if _, err := ComputeChartFromCore(invalid); !errors.Is(err, ErrInvalidCore) {
				t.Fatalf("err=%v, want ErrInvalidCore", err)
			}
		})
	}
}

func TestFlowCoreRequiresDaYun(t *testing.T) {
	core := validCoreForContract(t)
	core.DaYun = nil
	standard := time.Date(2026, 6, 15, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))
	if _, err := ComputeLiuNianSeries(core, standard, time.UTC, 1); !errors.Is(err, ErrInvalidCore) {
		t.Fatalf("err=%v, want ErrInvalidCore", err)
	}
}

func TestComputeBondRejectsInvalidCore(t *testing.T) {
	valid := validCoreForContract(t)
	invalid := valid
	invalid.NaYin[2] = "wrong"
	if _, err := ComputeBond(invalid, valid); !errors.Is(err, ErrInvalidCore) {
		t.Fatalf("a-side err=%v, want ErrInvalidCore", err)
	}
	if _, err := ComputeBond(valid, invalid); !errors.Is(err, ErrInvalidCore) {
		t.Fatalf("b-side err=%v, want ErrInvalidCore", err)
	}
}
