package qimen

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestComputeChartWithYongShenValidatesInput(t *testing.T) {
	standard := time.Date(1984, 2, 15, 8, 0, 0, 0, time.FixedZone("CST", 8*3600))
	method := Method{Scope: ScopeHour, School: SchoolZhuanPan, Dingju: DingjuChaiBu}
	symbol, err := EncodeYongShen("生门")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ComputeChartWithYongShenAndMethod(
		standard, 116.4, []YongShenSymbol{symbol}, BirthDate{}, method,
	); err != nil {
		t.Fatalf("valid absent birth: %v", err)
	}

	tests := []struct {
		name     string
		symbols  []YongShenSymbol
		birth    BirthDate
		wantText string
	}{
		{name: "empty symbol", symbols: []YongShenSymbol{{}}, wantText: "exactly one"},
		{
			name: "birth without Has",
			birth: BirthDate{
				Time:      standard,
				Precision: BirthDateMoment,
			},
			wantText: "birth date",
		},
		{
			name: "present birth without precision",
			birth: BirthDate{
				Time: standard,
				Has:  true,
			},
			wantText: "birth date",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ComputeChartWithYongShenAndMethod(
				standard, 116.4, tt.symbols, tt.birth, method,
			)
			if !errors.Is(err, ErrInvalidYongShen) {
				t.Fatalf("err=%v, want ErrInvalidYongShen", err)
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantText) {
				t.Fatalf("err=%v, want containing %q", err, tt.wantText)
			}
		})
	}
}
