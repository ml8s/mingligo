package bazi

import (
	"fmt"
	"sort"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// tiaohouConditionSpec is a machine-checkable override condition. It consumes
// only existing chart facts: complete branch groups, branch-element counts, and
// transparent-stem counts. It never parses prose at runtime.
type tiaohouConditionSpec struct {
	branchGroupElement ganzhi.Wuxing
	absentBranchGroup  ganzhi.Wuxing
	minBranchElement   *tiaohouBranchMinimum
	monthSegment       YueLingSegmentKind
	transparent        tiaohouTransparentSpec
}

// tiaohouBranchMinimum requires the given number of branches of one element.
// It is intentionally distinct from a complete 三合/三会 group.
type tiaohouBranchMinimum struct {
	element ganzhi.Wuxing
	count   int
}

// tiaohouTransparentSpec checks stems visible in the four pillars. The default
// scope is all pillars; non_self excludes the day master, which is required by
// phrases such as 透比劫/干见比肩.
type tiaohouTransparentSpec struct {
	includeSelf bool
	minSame     int
	any         []ganzhi.Gan
	all         []ganzhi.Gan
	none        []ganzhi.Gan
	minimum     []tiaohouTransparentMinimum
}

type tiaohouTransparentMinimum struct {
	gans  []ganzhi.Gan
	count int
}

type tiaohouConditionRule struct {
	id                 string
	priority           int
	condition          tiaohouConditionSpec
	primary            ganzhi.Gan
	secondary          ganzhi.Gan
	secondaryCondition string
	evidence           TiaoHouEvidence
}

// TiaoHouConditionMatch records why a tabulated override fired. It is evidence
// about selection, not a final fortune assertion.
type TiaoHouConditionMatch struct {
	ID                 string          `json:"id"`
	Primary            string          `json:"primary"`
	Secondary          string          `json:"secondary"`
	SecondaryCondition string          `json:"secondary_condition,omitempty"`
	MatchedRelations   []string        `json:"matched_relations"`
	AbsentBranchGroups []string        `json:"absent_branch_groups,omitempty"`
	MatchedBranches    []string        `json:"matched_branches,omitempty"`
	MatchedStems       []string        `json:"matched_stems"`
	MatchedMonth       *YueLingSegment `json:"matched_month_segment,omitempty"`
	Evidence           TiaoHouEvidence `json:"basis"`
}

type rawTiaohouCondition struct {
	ID          string `json:"id"`
	RiYuan      string `json:"ri_yuan"`
	MonthBranch string `json:"month_branch"`
	Priority    int    `json:"priority"`
	Condition   struct {
		BranchGroup struct {
			Element string `json:"element"`
		} `json:"branch_group"`
		BranchGroupAbsent struct {
			Element string `json:"element"`
		} `json:"branch_group_absent"`
		MinBranchElement struct {
			Element string `json:"element"`
			Count   int    `json:"count"`
		} `json:"min_branch_element"`
		TransparentGans struct {
			Scope        string   `json:"scope,omitempty"`
			MinSameCount int      `json:"min_same_count,omitempty"`
			Any          []string `json:"any,omitempty"`
			All          []string `json:"all,omitempty"`
			None         []string `json:"none,omitempty"`
			MinCounts    []struct {
				Gans  []string `json:"gans"`
				Count int      `json:"count"`
			} `json:"min_counts,omitempty"`
		} `json:"transparent_gans"`
		MonthSegment string `json:"month_segment,omitempty"`
	} `json:"condition"`
	Primary            string `json:"primary"`
	Secondary          string `json:"secondary"`
	SecondaryCondition string `json:"secondary_condition,omitempty"`
	TiaoHouEvidence
}

func decodeTiaohouConditionSpec(raw rawTiaohouCondition) (tiaohouConditionSpec, error) {
	var spec tiaohouConditionSpec
	if raw.Condition.BranchGroup.Element != "" {
		element, err := ganzhi.EncodeWuxing(raw.Condition.BranchGroup.Element)
		if err != nil {
			return spec, fmt.Errorf("invalid branch group element %q: %w", raw.Condition.BranchGroup.Element, err)
		}
		spec.branchGroupElement = element
	}
	if raw.Condition.BranchGroupAbsent.Element != "" {
		element, err := ganzhi.EncodeWuxing(raw.Condition.BranchGroupAbsent.Element)
		if err != nil {
			return spec, fmt.Errorf("invalid absent branch group element %q: %w", raw.Condition.BranchGroupAbsent.Element, err)
		}
		spec.absentBranchGroup = element
	}
	if raw.Condition.MinBranchElement.Element != "" {
		element, err := ganzhi.EncodeWuxing(raw.Condition.MinBranchElement.Element)
		if err != nil {
			return spec, fmt.Errorf("invalid minimum branch element %q: %w", raw.Condition.MinBranchElement.Element, err)
		}
		if raw.Condition.MinBranchElement.Count <= 0 {
			return spec, fmt.Errorf("invalid min_branch_element.count %d", raw.Condition.MinBranchElement.Count)
		}
		spec.minBranchElement = &tiaohouBranchMinimum{
			element: element,
			count:   raw.Condition.MinBranchElement.Count,
		}
	}

	switch raw.Condition.TransparentGans.Scope {
	case "", "all":
		spec.transparent.includeSelf = true
	case "non_self":
	default:
		return spec, fmt.Errorf("invalid transparent_gans.scope %q", raw.Condition.TransparentGans.Scope)
	}
	if raw.Condition.TransparentGans.Scope == "non_self" {
		spec.transparent.includeSelf = false
	}
	if raw.Condition.TransparentGans.MinSameCount < 0 {
		return spec, fmt.Errorf("invalid transparent_gans.min_same_count %d", raw.Condition.TransparentGans.MinSameCount)
	}
	spec.transparent.minSame = raw.Condition.TransparentGans.MinSameCount
	if raw.Condition.MonthSegment != "" {
		segment := YueLingSegmentKind(raw.Condition.MonthSegment)
		if segment != YueLingFirstHalf && segment != YueLingSecondHalf {
			return spec, fmt.Errorf("invalid month_segment %q", raw.Condition.MonthSegment)
		}
		spec.monthSegment = segment
	}

	stemGroups := []struct {
		name string
		src  []string
		dst  *[]ganzhi.Gan
	}{
		{"any", raw.Condition.TransparentGans.Any, &spec.transparent.any},
		{"all", raw.Condition.TransparentGans.All, &spec.transparent.all},
		{"none", raw.Condition.TransparentGans.None, &spec.transparent.none},
	}
	for _, group := range stemGroups {
		for _, stemName := range group.src {
			stem, err := ganzhi.EncodeGan(stemName)
			if err != nil {
				return spec, fmt.Errorf("invalid transparent_gans.%s stem %q: %w", group.name, stemName, err)
			}
			*group.dst = append(*group.dst, stem)
		}
	}
	for _, minimum := range raw.Condition.TransparentGans.MinCounts {
		if minimum.Count <= 0 {
			return spec, fmt.Errorf("invalid transparent_gans.min_counts.count %d", minimum.Count)
		}
		item := tiaohouTransparentMinimum{count: minimum.Count}
		for _, stemName := range minimum.Gans {
			stem, err := ganzhi.EncodeGan(stemName)
			if err != nil {
				return spec, fmt.Errorf("invalid transparent_gans.min_counts stem %q: %w", stemName, err)
			}
			item.gans = append(item.gans, stem)
		}
		if len(item.gans) == 0 {
			return spec, fmt.Errorf("transparent_gans.min_counts requires stems")
		}
		spec.transparent.minimum = append(spec.transparent.minimum, item)
	}
	if err := spec.transparent.validate(); err != nil {
		return spec, fmt.Errorf("transparent_gans: %w", err)
	}
	if !spec.hasConstraint() {
		return spec, fmt.Errorf("condition has no machine-checkable constraint")
	}
	return spec, nil
}

func (s tiaohouTransparentSpec) validate() error {
	seen := make(map[ganzhi.Gan]string)
	add := func(kind string, stems []ganzhi.Gan) error {
		for _, stem := range stems {
			if previous := seen[stem]; previous != "" {
				return fmt.Errorf("stem %s appears in both %s and %s", ganzhi.GanName(stem), previous, kind)
			}
			seen[stem] = kind
		}
		return nil
	}
	for _, group := range []struct {
		kind  string
		stems []ganzhi.Gan
	}{
		{"any", s.any}, {"all", s.all}, {"none", s.none},
	} {
		if err := add(group.kind, group.stems); err != nil {
			return err
		}
	}
	for _, minimum := range s.minimum {
		if err := add("min_counts", minimum.gans); err != nil {
			return err
		}
	}
	return nil
}

func (s tiaohouConditionSpec) hasConstraint() bool {
	return s.branchGroupElement != 0 || s.absentBranchGroup != 0 || s.minBranchElement != nil ||
		s.monthSegment != "" || s.transparent.hasConstraint()
}

func (s tiaohouTransparentSpec) hasConstraint() bool {
	return s.minSame > 0 || len(s.any) > 0 || len(s.all) > 0 || len(s.none) > 0 || len(s.minimum) > 0
}

func branchGroupFacts(relations []NatalRelationFact, element ganzhi.Wuxing) []NatalRelationFact {
	matched := make([]NatalRelationFact, 0, 2)
	elementName := ganzhi.DecodeWuxing(element)
	for _, fact := range relations {
		if fact.Kind != relationKindSanHe && fact.Kind != relationKindSanHui {
			continue
		}
		if fact.Wuxing == elementName {
			matched = append(matched, fact)
		}
	}
	return matched
}

func transparentStemCounts(bz ganzhi.Bazi, includeSelf bool) map[ganzhi.Gan]int {
	counts := make(map[ganzhi.Gan]int)
	for index, pillar := range bz.Slice() {
		if pillar.Gan == 0 || (!includeSelf && index == int(zhuRi)) {
			continue
		}
		counts[pillar.Gan]++
	}
	return counts
}

func branchNamesByElement(bz ganzhi.Bazi, element ganzhi.Wuxing) []ganzhi.Zhi {
	var branches []ganzhi.Zhi
	for _, pillar := range bz.Slice() {
		if ganzhi.ZhiWuxing(pillar.Zhi) == element {
			branches = append(branches, pillar.Zhi)
		}
	}
	return branches
}

// matchTiaohouConditions returns every fired rule and its matched evidence.
// Rules are pre-sorted by priority and ID, so the first entry is the selected
// projection.
func matchTiaohouConditions(
	bz ganzhi.Bazi, month YueLingSegment, relations []NatalRelationFact, key tiaohouKey,
) ([]TiaoHouConditionMatch, []tiaohouConditionRule) {
	rules := lookupTiaohouConditions[key]
	if len(rules) == 0 {
		return []TiaoHouConditionMatch{}, nil
	}
	matches := make([]TiaoHouConditionMatch, 0, len(rules))
	matchedRules := make([]tiaohouConditionRule, 0, len(rules))
	for _, rule := range rules {
		condition := rule.condition
		if condition.monthSegment != "" && !month.Valid(bz.Yue.Zhi) {
			continue
		}
		if condition.monthSegment != "" && condition.monthSegment != month.Kind {
			continue
		}
		stems := transparentStemCounts(bz, condition.transparent.includeSelf)
		relationIDs := make([]string, 0)
		if condition.branchGroupElement != 0 {
			facts := branchGroupFacts(relations, condition.branchGroupElement)
			if len(facts) == 0 {
				continue
			}
			for _, fact := range facts {
				relationIDs = append(relationIDs, fact.ID)
			}
		}
		absentBranchGroups := make([]string, 0)
		if condition.absentBranchGroup != 0 {
			if len(branchGroupFacts(relations, condition.absentBranchGroup)) != 0 {
				continue
			}
			absentBranchGroups = append(absentBranchGroups, ganzhi.DecodeWuxing(condition.absentBranchGroup))
		}

		branchNames := make([]string, 0)
		if condition.minBranchElement != nil {
			branches := branchNamesByElement(bz, condition.minBranchElement.element)
			if len(branches) < condition.minBranchElement.count {
				continue
			}
			for _, branch := range branches {
				branchNames = append(branchNames, ganzhi.ZhiName(branch))
			}
		}

		matchedStems := make(map[ganzhi.Gan]bool)
		ok := true
		var matchedMonth *YueLingSegment
		if condition.monthSegment != "" {
			value := month
			matchedMonth = &value
		}
		if condition.transparent.minSame > 0 {
			dayElement := ganzhi.GanWuxing(bz.Ri.Gan)
			sameCount := 0
			for stem, count := range stems {
				if ganzhi.GanWuxing(stem) == dayElement {
					sameCount += count
					matchedStems[stem] = true
				}
			}
			ok = sameCount >= condition.transparent.minSame
		}
		if ok {
			for _, stem := range condition.transparent.all {
				if stems[stem] == 0 {
					ok = false
					break
				}
				matchedStems[stem] = true
			}
		}
		if ok {
			anyMatched := len(condition.transparent.any) == 0
			for _, stem := range condition.transparent.any {
				if stems[stem] > 0 {
					anyMatched = true
					matchedStems[stem] = true
					break
				}
			}
			ok = anyMatched
		}
		if ok {
			for _, stem := range condition.transparent.none {
				if stems[stem] > 0 {
					ok = false
					break
				}
			}
		}
		if ok {
			for _, minimum := range condition.transparent.minimum {
				count := 0
				for _, stem := range minimum.gans {
					count += stems[stem]
				}
				if count < minimum.count {
					ok = false
					break
				}
				for _, stem := range minimum.gans {
					if stems[stem] > 0 {
						matchedStems[stem] = true
					}
				}
			}
		}
		if !ok {
			continue
		}

		stemNames := make([]string, 0, len(matchedStems))
		for stem := range matchedStems {
			stemNames = append(stemNames, ganzhi.GanName(stem))
		}
		sort.Strings(stemNames)
		sort.Strings(branchNames)
		matches = append(matches, TiaoHouConditionMatch{
			ID:                 rule.id,
			Primary:            ganzhi.GanName(rule.primary),
			Secondary:          ganzhi.GanName(rule.secondary),
			SecondaryCondition: rule.secondaryCondition,
			MatchedRelations:   relationIDs,
			AbsentBranchGroups: absentBranchGroups,
			MatchedBranches:    branchNames,
			MatchedStems:       stemNames,
			MatchedMonth:       matchedMonth,
			Evidence:           rule.evidence,
		})
		matchedRules = append(matchedRules, rule)
	}
	if len(matches) == 0 {
		return []TiaoHouConditionMatch{}, nil
	}
	return matches, matchedRules
}
