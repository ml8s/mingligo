package luoshu

import (
	"strings"
	"testing"
)

func TestParseLuoshu_RejectsIncompleteContracts(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "duplicate number",
			raw: `[
				{"number":1,"name":"坎","direction":"北","wuxing":"水","yin_yang":"阳"},
				{"number":1,"name":"坤","direction":"西南","wuxing":"土","yin_yang":"阴"}
			]`,
			want: "duplicate palace number 1",
		},
		{
			name: "duplicate name",
			raw: `[
				{"number":1,"name":"坎","direction":"北","wuxing":"水","yin_yang":"阳"},
				{"number":2,"name":"坎","direction":"西南","wuxing":"土","yin_yang":"阴"}
			]`,
			want: `name "坎" is empty or duplicate`,
		},
		{
			name: "duplicate direction",
			raw: `[
				{"number":1,"name":"坎","direction":"北","wuxing":"水","yin_yang":"阳"},
				{"number":2,"name":"坤","direction":"北","wuxing":"土","yin_yang":"阴"}
			]`,
			want: `direction "北" is empty or duplicate`,
		},
		{
			name: "malformed center",
			raw: `[
				{"number":5,"name":"中","direction":"中","wuxing":"土","yin_yang":"阳"}
			]`,
			want: "palace 5 must be the empty center",
		},
		{
			name: "invalid trigram",
			raw: `[
				{"number":1,"name":"门","direction":"北","wuxing":"水","yin_yang":"阳"}
			]`,
			want: `invalid trigram "门"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseLuoshu([]byte(tt.raw))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err=%v, want containing %q", err, tt.want)
			}
		})
	}
}
