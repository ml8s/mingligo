# Evidence audit ledger

This ledger separates two audit results:

- **Misused evidence**: a rule claimed a source, source class, or scope that the
  quoted text does not support.
- **Evidence debt**: a deterministic rule has no machine-readable provenance.
  It must remain disclosed as `engine_model` until a checkable passage is found;
  it must not be upgraded to `classic_*` merely because a related idea exists.

## Current contracts

Every remaining metaphysical rule now has a loader-enforced evidence boundary.
Where the exact original passage is not yet audited, the contract is an explicit
`engine_model` disclosure; it is not silently upgraded to a classic rule.

| Domain | Status | Notes |
|---|---|---|
| Bazi core tables | Good | `geju`, 调候, 魁罡/日德/日贵, 自合, 三奇, 小运, and 神煞 have row/table evidence contracts. |
| Bazi strength rules | Good contract, disclosed debt | `strength_rules`, `ten_god_strength_rules`, `congge_rules`, and `yongji_rules` remain disclosed `engine_model`. |
| Ziwei patterns | Good | Every pattern carries `classic_core` or disclosed `engine_model`; four have verified classical passages. |
| Ziwei placement tables | Good | Brightness uses checked iztro compatibility provenance; 安星, 四化, 大限, and 小限 use disclosed `engine_model` where no checked passage is loaded. |
| Qimen | Good | Patterns retain row citations; method, 定局, 置闰, interactions, palace facts, and the pattern evidence contract are loader-enforced. |
| Bazhai | Good | 命卦, 东四/西四, 大游年, ratings, 门主灶, and annual purple-white facts have structured provenance. |
| Xuankong | Good | Plate, four situations, 伏吟/反吟, star combinations, and 收山出煞 have structured provenance. |
| Liuyao | Good | Casting, palace/世应, 纳甲, 《周易》 text, tomb school, timing, patterns, and 用神 selection have structured provenance. |
| Huangli | Good | 建除 and 黄黑道 have verified 《钦定协纪辨方书》 citations; product and remaining calendar tables have explicit provenance. |

The shared `pkg/evidence` contract rejects:

- classic evidence without a book, chapter, quote, and verified review;
- external modern/compatibility evidence without source, scope, and verified review;
- `engine_model` without the `MingliGo engine_model` disclosure prefix;
- product projection outside the disclosed product table.

## Fixed scope misuses

### 2026-12-09

- Bazi 魁罡 no longer projects onto year, month, or hour pillars. The day-pillar
  hit exposes its 《三命通会》 citation.
- Bazi bond 魁罡/日德/日贵 no longer perform a branch-only cross-chart lookup.
  They now report whether each chart's own day pillar carries the named rule.
- Ziwei `辅弼拱主` now requires 紫微 in the life palace, as required by
  《紫微斗数全书·卷一·定贵局》.
