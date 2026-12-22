package xuankong

import (
	"fmt"
	"time"

	"github.com/ml8s/mingligo/pkg/evidence"
	"github.com/ml8s/mingligo/pkg/fengshui"
	"github.com/ml8s/mingligo/pkg/tianwen"
)

// computeLiuNian computes the flow-year flying stars directly from a standard
// time. It resolves the 立春 boundary internally and fills the NianJie facts.

// ComputeLiuNianSeries is the domain-owned liu-nian sequence operator. Each
// item is selected by the same 立春 boundary rule as computeLiuNian; the
// next selector is the end instant of the current 立春 year.
func ComputeLiuNianSeries(standard time.Time, loc *time.Location, chart *Chart, count int) ([]LiuNianOutputView, error) {
	if count < 1 || count > maxLiuNianCount {
		return nil, fmt.Errorf("count must be within [1,%d], got %d", maxLiuNianCount, count)
	}
	items := make([]LiuNianOutputView, 0, count)
	current := standard
	for range count {
		result, next, err := liuNianAt(current, loc, chart)
		if err != nil {
			return nil, err
		}
		itemView, err := result.View()
		if err != nil {
			return nil, err
		}
		items = append(items, itemView)
		current = next
	}
	return items, nil
}

const maxLiuNianCount = 50

func liuNianAt(standard time.Time, loc *time.Location, chart *Chart) (LiuNianResult, time.Time, error) {
	ly, err := tianwen.LichunYearFromInstant(standard)
	if err != nil {
		return LiuNianResult{}, time.Time{}, fmt.Errorf("computeLiuNian: lichun: %w", err)
	}
	result, err := computeLiuNianForYear(ly.Year, chart)
	if err != nil {
		return LiuNianResult{}, time.Time{}, fmt.Errorf("computeLiuNian: annual: %w", err)
	}
	if chart == nil {
		return result, time.Time{}, nil
	}
	if loc == nil {
		loc = time.UTC
	}
	startDate := tianwen.StandardDate(ly.Start, loc)
	result.NianJie = LiuNianJie{
		StandardTime: standard.In(loc).Format(time.RFC3339Nano),
		LichunYear:   ly.Year,
		LichunStart:  startDate.String(),
		LichunEnd:    tianwen.StandardDate(ly.End, loc).String(),
		BoundaryDay:  tianwen.StandardDate(standard, loc) == startDate,
	}
	return result, ly.End.In(loc), nil
}

// LiuNianJie locates the flow year: the observer's standard clock and the
// 立春 year boundary. Values are human-readable.
type LiuNianJie struct {
	StandardTime string `json:"standard_time"`
	LichunYear   int    `json:"lichun_year"`
	LichunStart  string `json:"lichun_start"`
	LichunEnd    string `json:"lichun_end"`
	BoundaryDay  bool   `json:"boundary_day"`
}

// LiuNianResult is the 流年飞星 result for a year, optionally overlaid on a
// 宅盘 (chart). 全部为确定性计算：流年飞星盘来自共享 fengshui 实现，
// house_overlay 把每个流年星落宫对照宅盘该宫三星；不预设星曜固有吉凶。
type LiuNianResult struct {
	Year         int                         `json:"year"`
	RuZhong      string                      `json:"ru_zhong"`
	GongWei      []fengshui.AnnualFlyingStar `json:"gong_wei"`
	HouseOverlay []HouseOverlay              `json:"liu_nian_xing_lin_gong,omitempty"`
	NianJie      LiuNianJie                  `json:"nian_jie"`
	Provenance   []evidence.Fact             `json:"evidence"`
}

// HouseOverlay highlights a 流年凶星落宫 and the 宅盘 stars in that palace.
type HouseOverlay struct {
	GongNum     int    `json:"gong_num"`
	Star        string `json:"xing"`       // 流年星名（如 五黄廉贞）
	PalaceStars string `json:"gong_stars"` // 宅盘该宫 运星/山星/向星
}

// computeLiuNian computes the annual flying-star board for a year.
// chart 可选：nil 时只返回流年飞星盘；非 nil 时叠加宅盘全量流年星落宫对照。

// computeLiuNianForYear computes the annual flying-star board for a year.
// The public boundary is ComputeLiuNianSeries; single-year access remains
// internal to avoid a second exported stream entry.
func computeLiuNianForYear(year int, chart *Chart) (LiuNianResult, error) {
	board, err := fengshui.ComputeAnnualFlyingStars(year)
	if err != nil {
		return LiuNianResult{}, err
	}
	res := LiuNianResult{
		Year:       board.Year,
		RuZhong:    board.RuZhong,
		GongWei:    board.GongWei,
		Provenance: board.Provenance,
	}

	if chart == nil {
		return res, nil
	}
	if err := chart.Validate(); err != nil {
		return LiuNianResult{}, err
	}
	for _, s := range board.GongWei {
		if s.GongNum < 1 || s.GongNum > 9 {
			continue
		}
		pal := chart.Palaces[s.GongNum-1]
		res.HouseOverlay = append(res.HouseOverlay, HouseOverlay{
			GongNum:     s.GongNum,
			Star:        s.XingName,
			PalaceStars: fmt.Sprintf("%s/%s/%s", pal.PeriodStar.Name, pal.MountainStar.Name, pal.FacingStar.Name),
		})
	}
	return res, nil
}
