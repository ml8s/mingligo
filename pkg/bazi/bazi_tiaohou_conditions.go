package bazi

import (
	"fmt"
	"sort"

	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// tiaohouConditionSpec is a machine-checkable override condition. It consumes
// only existing chart facts: branch groups, branch elements, and transparent
// stems.
type tiaohouConditionSpec struct {
	branchGroupElement ganzhi.Wuxing
	minBranchElement   *tiaohouBranchMinimum
	transparentAny     []ganzhi.Gan
	transparentAll     []ganzhi.Gan
	transparentExclude []ganzhi.Gan
	transparentMinimum []tiaohouTransparentMinimum
}

type tiaohouTransparentMinimum struct {
	gans  []ganzhi.Gan
	count int
}

type tiaohouBranchMinimum struct {
	element ganzhi.Wuxing
	count   int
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
	MatchedBranches    []string        `json:"matched_branches,omitempty"`
	MatchedStems       []string        `json:"matched_stems"`
	Evidence           TiaoHouEvidence `json:"basis"`
}

func decodeTiaohouConditionSpec(raw struct {
	BranchGroup struct {
		Element string `json:"element"`
	} `json:"branch_group"`
	MinBranchElement struct {
		Element string `json:"element"`
		Count   int    `json:"count"`
	} `json:"min_branch_element"`
	TransparentGans struct {
		Any       []string `json:"any,omitempty"`
		All       []string `json:"all,omitempty"`
		Exclude   []string `json:"exclude,omitempty"`
		MinCounts []struct {
			Gans  []string `json:"gans"`
			Count int      `json:"count"`
		} `json:"min_counts,omitempty"`
	} `json:"transparent_gans"`
}) (tiaohouConditionSpec, error) {
	var spec tiaohouConditionSpec
	if raw.BranchGroup.Element != "" {
		element, err := ganzhi.EncodeWuxing(raw.BranchGroup.Element)
		if err != nil {
			return spec, fmt.Errorf("invalid branch group element %q: %w", raw.BranchGroup.Element, err)
		}
		spec.branchGroupElement = element
	}
	if raw.MinBranchElement.Element != "" {
		element, err := ganzhi.EncodeWuxing(raw.MinBranchElement.Element)
		if err != nil {
			return spec, fmt.Errorf("invalid minimum branch element %q: %w", raw.MinBranchElement.Element, err)
		}
		if raw.MinBranchElement.Count <= 0 {
			return spec, fmt.Errorf("invalid min_branch_element.count %d", raw.MinBranchElement.Count)
		}
		spec.minBranchElement = &tiaohouBranchMinimum{element: element, count: raw.MinBranchElement.Count}
	}
	for _, label := range []struct {
		name string
		src  []string
		dst  *[]ganzhi.Gan
	}{
		{"any", raw.TransparentGans.Any, &spec.transparentAny},
		{"all", raw.TransparentGans.All, &spec.transparentAll},
		{"exclude", raw.TransparentGans.Exclude, &spec.transparentExclude},
	} {
		for _, stemName := range label.src {
			stem, err := ganzhi.EncodeGan(stemName)
			if err != nil {
				return spec, fmt.Errorf("invalid transparent_gans.%s stem %q: %w", label.name, stemName, err)
			}
			*label.dst = append(*label.dst, stem)
		}
	}
	for _, minimum := range raw.TransparentGans.MinCounts {
		if minimum.Count <= 0 {
			return spec, fmt.Errorf("invalid transparent_gans.min_counts.count %d", minimum.Count)
		}
		item := tiaohouTransparentMinimum{count: minimum.Count}
		for _, stemName := range minimum.Gans {
			stem, err := ganzhi.EncodeGan(stemName)
			if err != nil {
				return spec, fmt.Errorf("invalid minimum stem %q: %w", stemName, err)
			}
			item.gans = append(item.gans, stem)
		}
		if len(item.gans) == 0 {
			return spec, fmt.Errorf("transparent_gans.min_counts requires stems")
		}
		spec.transparentMinimum = append(spec.transparentMinimum, item)
	}
	return spec, nil
}

func (s tiaohouConditionSpec) hasConstraint() bool {
	return s.branchGroupElement != 0 || s.minBranchElement != nil || len(s.transparentAny) > 0 || len(s.transparentAll) > 0 ||
		len(s.transparentExclude) > 0 || len(s.transparentMinimum) > 0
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

func transparentStems(bz ganzhi.Bazi) map[ganzhi.Gan]int {
	counts := make(map[ganzhi.Gan]int)
	for _, pillar := range bz.Slice() {
		if pillar.Gan != 0 {
			counts[pillar.Gan]++
		}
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

func matchTiaohouConditions(
	bz ganzhi.Bazi, relations []NatalRelationFact, key tiaohouKey,
) ([]TiaoHouConditionMatch, []tiaohouConditionRule) {
	rules := lookupTiaohouConditions[key]
	if len(rules) == 0 {
		return []TiaoHouConditionMatch{}, nil
	}
	stems := transparentStems(bz)
	matches := make([]TiaoHouConditionMatch, 0, len(rules))
	matchedRules := make([]tiaohouConditionRule, 0, len(rules))
	for _, rule := range rules {
		condition := rule.condition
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
		stemNames := make([]string, 0)
		branchNames := make([]string, 0)
		ok := true
		if condition.minBranchElement != nil {
			branches := branchNamesByElement(bz, condition.minBranchElement.element)
			if len(branches) < condition.minBranchElement.count {
				ok = false
			}
			for _, branch := range branches {
				branchNames = append(branchNames, ganzhi.ZhiName(branch))
			}
		}
		for _, stem := range condition.transparentAll {
			if stems[stem] == 0 {
				ok = false
				break
			}
		}
		if ok {
			anyMatched := len(condition.transparentAny) == 0
			for _, stem := range condition.transparentAny {
				if stems[stem] > 0 {
					anyMatched = true
					break
				}
			}
			ok = anyMatched
		}
		if ok {
			for _, stem := range condition.transparentExclude {
				if stems[stem] > 0 {
					ok = false
					break
				}
			}
		}
		if ok {
			for _, minimum := range condition.transparentMinimum {
				count := 0
				for _, pillar := range bz.Slice() {
					for _, stem := range minimum.gans {
						if pillar.Gan == stem {
							count++
						}
					}
				}
				if count < minimum.count {
					ok = false
					break
				}
			}
		}
		if !ok {
			continue
		}
		stemSet := make(map[ganzhi.Gan]bool)
		for _, stem := range condition.transparentAll {
			if stems[stem] > 0 {
				stemSet[stem] = true
			}
		}
		for _, stem := range condition.transparentAny {
			if stems[stem] > 0 {
				stemSet[stem] = true
			}
		}
		for stem := range stemSet {
			stemNames = append(stemNames, ganzhi.GanName(stem))
		}
		sort.Strings(stemNames)
		matches = append(matches, TiaoHouConditionMatch{
			ID:                 rule.id,
			Primary:            ganzhi.GanName(rule.primary),
			Secondary:          ganzhi.GanName(rule.secondary),
			SecondaryCondition: rule.secondaryCondition,
			MatchedRelations:   relationIDs,
			MatchedBranches:    branchNames,
			MatchedStems:       stemNames,
			Evidence:           rule.evidence,
		})
		matchedRules = append(matchedRules, rule)
	}
	if len(matches) == 0 {
		return []TiaoHouConditionMatch{}, nil
	}
	return matches, matchedRules
}
