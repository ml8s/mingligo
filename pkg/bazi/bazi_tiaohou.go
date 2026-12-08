package bazi

import (
	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// TiaoHou is the internal 穷通宝鉴 climate-adjustment result.
type TiaoHou struct {
	Season             string
	PrimaryWuxing      string
	SecondaryWuxing    string
	SecondaryCondition string
	Evidence           TiaoHouEvidence
}

// tiaohouKey is the internal compound key for the lookup table.

type tiaohouKey struct {
	gan int
	zhi int
}

// computeTiaoHou returns the TiaoHou (调候) yongshen analysis for a natal
// chart. The table is keyed by day-master and month-zhi; the availability
// projection is computed against all four palaces.
func computeTiaoHou(bz ganzhi.Bazi, monthSegment YueLingSegment, relations []NatalRelationFact) TiaoHouResult {
	riYuan, yueZhi := bz.Ri.Gan, bz.Yue.Zhi
	th, _ := queryTiaoHou(riYuan, yueZhi)
	entry, hasEntry := lookupTiaohou[tiaohouKey{int(riYuan), int(yueZhi)}]
	conditionMatches, conditionRules := matchTiaohouConditions(
		bz, monthSegment, relations, tiaohouKey{int(riYuan), int(yueZhi)},
	)
	if !hasEntry {
		return TiaoHouResult{
			Season:     th.Season,
			ModelID:    "qiongtong_primary_secondary_table",
			Primary:    TiaoHouAvailability{Occurrences: []StemOccurrence{}, GuanXiLinks: []RelationLink{}},
			Conditions: []TiaoHouConditionMatch{},
		}
	}
	primary, secondary, evidence := entry.primary, entry.secondary, entry.evidence
	secondaryCondition := th.SecondaryCondition
	selectedConditionID := ""
	if len(conditionRules) > 0 {
		selected := conditionRules[0]
		primary, secondary = selected.primary, selected.secondary
		secondaryCondition = selected.secondaryCondition
		evidence = selected.evidence
		selectedConditionID = selected.id
	}
	return TiaoHouResult{
		PrimaryWuxing:       ganzhi.DecodeWuxing(ganzhi.GanWuxing(primary)),
		SecondaryWuxing:     tiaoHouSecondaryWuxing(secondary),
		Season:              th.Season,
		ModelID:             "qiongtong_primary_secondary_table",
		Primary:             buildTiaoHouAvailability(bz, primary, "primary", relations),
		Secondary:           tiaoHouSecondary(bz, secondary, relations),
		SecondaryCondition:  secondaryCondition,
		Evidence:            evidence,
		Conditions:          conditionMatches,
		SelectedConditionID: selectedConditionID,
	}
}

func tiaoHouSecondaryWuxing(secondary ganzhi.Gan) string {
	if secondary == 0 {
		return NoSecondaryWuxing
	}
	return ganzhi.DecodeWuxing(ganzhi.GanWuxing(secondary))
}

func tiaoHouSecondary(bz ganzhi.Bazi, secondary ganzhi.Gan, relations []NatalRelationFact) *TiaoHouAvailability {
	if secondary == 0 {
		return nil
	}
	availability := buildTiaoHouAvailability(bz, secondary, "secondary", relations)
	return &availability
}

// queryTiaoHou returns the 穷通宝鉴 climate-adjustment result for a given
// day-master and month-zhi. Returns (TiaoHou, true) on match, or
// (zero, false) if no entry exists.

func queryTiaoHou(riYuan ganzhi.Gan, yueZhi ganzhi.Zhi) (TiaoHou, bool) {
	e, ok := lookupTiaohou[tiaohouKey{int(riYuan), int(yueZhi)}]
	if !ok {
		return TiaoHou{}, false
	}

	primaryElem := ganzhi.GanWuxing(e.primary)
	var secondaryElem ganzhi.Wuxing
	if e.secondary != 0 {
		secondaryElem = ganzhi.GanWuxing(e.secondary)
	}

	season := ganzhi.ZhiSeasonLabel(yueZhi)

	if e.secondary != 0 {
		secondaryWuxing := ganzhi.DecodeWuxing(secondaryElem)
		return TiaoHou{
			Season:             season,
			PrimaryWuxing:      ganzhi.DecodeWuxing(primaryElem),
			SecondaryWuxing:    secondaryWuxing,
			SecondaryCondition: e.secondaryCondition,
			Evidence:           e.evidence,
		}, true
	}
	return TiaoHou{
		Season:             season,
		PrimaryWuxing:      ganzhi.DecodeWuxing(primaryElem),
		SecondaryWuxing:    NoSecondaryWuxing,
		SecondaryCondition: e.secondaryCondition,
		Evidence:           e.evidence,
	}, true
}
