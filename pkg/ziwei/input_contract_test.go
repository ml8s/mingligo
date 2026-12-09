package ziwei

import (
	"errors"
	"testing"
	"time"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

func validFlowContextForContract(t *testing.T) FlowContext {
	t.Helper()
	standard := time.Date(1990, 5, 20, 11, 49, 0, 0, time.FixedZone("CST", 8*3600))
	chart, err := ComputeChart(standard, 116.4, ganzhi.Male)
	if err != nil {
		t.Fatal(err)
	}
	return chart.FlowContext()
}

func TestZiweiCoreRejectsInvalidInput(t *testing.T) {
	ctx := validFlowContextForContract(t)
	core := ctx.Core
	core.Gender = ""
	if err := core.Validate(); !errors.Is(err, ErrInvalidCore) {
		t.Fatalf("err=%v, want ErrInvalidCore", err)
	}
}

func TestZiweiFlowContextRejectsInvalidInput(t *testing.T) {
	ctx := validFlowContextForContract(t)
	ctx.BirthLunarMonth = 0
	if err := ctx.Validate(); !errors.Is(err, ErrInvalidFlowContext) {
		t.Fatalf("err=%v, want ErrInvalidFlowContext", err)
	}
}

func TestComputeBondRejectsInvalidSideFacts(t *testing.T) {
	standard := time.Date(1990, 5, 20, 11, 49, 0, 0, time.FixedZone("CST", 8*3600))
	chart, err := ComputeChart(standard, 116.4, ganzhi.Male)
	if err != nil {
		t.Fatal(err)
	}
	valid := chart.BondSideFacts()
	invalid := valid
	invalid.NianGan = 0
	if _, err := ComputeBond(invalid, valid); !errors.Is(err, ErrInvalidBondSideFacts) {
		t.Fatalf("a-side err=%v, want ErrInvalidBondSideFacts", err)
	}
	if _, err := ComputeBond(valid, invalid); !errors.Is(err, ErrInvalidBondSideFacts) {
		t.Fatalf("b-side err=%v, want ErrInvalidBondSideFacts", err)
	}
}
