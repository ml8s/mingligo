# Evidence audit ledger

This ledger separates two audit results:

- **Misused evidence**: a rule claimed a source, source class, or scope that the
  quoted text does not support.
- **Evidence debt**: a deterministic rule has no machine-readable provenance.
  It must remain disclosed as `engine_model` until a checkable passage is found;
  it must not be upgraded to `classic_*` merely because a related idea exists.

## Current contracts

The registry in `pkg/evidence/data/authorities.json` is the audit-level owner
map for each fact family. It records the domain, stable fact-family ID, primary
source, status, scope, and disclosed debt. It does not add an API field and must
remain aligned with the wire `basis_kind`; domain manifest tests enforce both
coverage and this mapping.

Every remaining metaphysical rule now has a loader-enforced evidence boundary.
Where the exact original passage is not yet audited, the contract is an explicit
`engine_model` disclosure; it is not silently upgraded to a classic rule.

| Domain | Status | Notes |
|---|---|---|
| Bazi core tables | Good | `geju`, 调候, 魁罡/日德/日贵, 自合, 三奇, 小运, and 神煞 have row/table evidence contracts. |
| Bazi strength rules | Good contract, disclosed debt | `strength_rules`, `ten_god_strength_rules`, `congge_rules`, and `yongji_rules` remain disclosed `engine_model`. |
| Ziwei patterns | Good | Every pattern carries `classic_core` or disclosed `engine_model`; four have verified classical passages. |
| Ziwei placement tables | Good | Brightness uses checked iztro compatibility provenance; 五行局起紫微 is a checked `classic_projection`; remaining placement debt stays explicit. |
| Qimen | Good | Patterns retain row citations; method, 定局, 置闰, interactions, palace facts, and the pattern evidence contract are loader-enforced. |
| Bazhai | Good | 命卦, 东四/西四, 大游年, ratings, 门主灶, and annual purple-white facts have structured provenance. |
| Xuankong | Good | Plate, four situations, 伏吟/反吟, star combinations, and 收山出煞 have structured provenance. |
| Liuyao | Good | Palace/世应, 纳甲, and 生旺墓绝 use verified 《增删卜易》 passages; casting, timing, patterns, and 用神 selection keep explicit non-classic boundaries. |
| Huangli | Good | 建除, 黄黑道, 彭祖, and 二十八宿配日 use verified 《钦定协纪辨方书》 citations. 喜神/财神/福神方位 are split into separate fact families; all three remain disclosed until their same-source tables are checked. |

The shared `pkg/evidence` contract rejects:

- classic evidence without a book, chapter, quote, and verified review;
- external modern/compatibility evidence without source, scope, and verified review;
- `engine_model` without the `MingliGo engine_model` disclosure prefix;
- product projection outside the disclosed product table.

## Fixed scope misuses

### 2026-12-09

- Added the shared authority registry and full-domain fact-family coverage:
  八字、紫微、六爻、黄历、奇门、八宅、玄空.
- Converged Liuyao palace/世应, 纳甲, and 生旺墓绝 to checked 《增删卜易》
  passages.
- Converged Huangli 二十八宿配日 to 《钦定协纪辨方书》 and split the mixed
  喜神/财神/福神 evidence into one fact family per deity.
- Converged Ziwei 五行局起紫微 to the checked 《紫微斗数全书》 projection and
  removed its unused day-one lookup table.
- Kept 旺衰、从格、扶抑、空宫借星、八宅、玄空、奇门排盘 and other
  threshold/combination rules as disclosed `engine_model`; none were upgraded
  without checkable original text.

- Bazi 魁罡 no longer projects onto year, month, or hour pillars. The day-pillar
  hit exposes its 《三命通会》 citation.
- Bazi bond 魁罡/日德/日贵 no longer perform a branch-only cross-chart lookup.
  They now report whether each chart's own day pillar carries the named rule.
- Ziwei `辅弼拱主` now requires 紫微 in the life palace, as required by
  《紫微斗数全书·卷一·定贵局》.
