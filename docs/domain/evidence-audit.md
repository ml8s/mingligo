# Evidence audit ledger

This ledger separates two audit results:

- **Misused evidence**: a rule claimed a source, source class, or scope that the
  quoted text does not support.
- **Evidence debt**: a deterministic rule has no machine-readable provenance.
  It must remain disclosed as `engine_model` until a checkable passage is found;
  it must not be upgraded to `classic_*` merely because a related idea exists.

## Current contracts

| Domain | Status | Notes |
|---|---|---|
| Bazi core tables | Good | `geju`, 调候, 魁罡/日德/日贵, 自合, 三奇, 小运, and 神煞 have row/table evidence contracts. |
| Bazi strength rules | Evidence debt | `strength_rules`, `ten_god_strength_rules`, `congge_rules`, and `yongji_rules` remain disclosed `engine_model`. |
| Ziwei patterns | Good contract, more debt to audit | Every pattern now carries `classic_core` or disclosed `engine_model`. Only four have verified classical passages; the others need source-by-source review. |
| Ziwei placement tables | Evidence debt | Brightness, 安星, 四化, 大限, and 小限 currently rely on compatibility/prose policy rather than a unified row evidence contract. |
| Qimen patterns | Good | `patterns.json` enforces classic book/chapter or labeled `engine_model`. |
| Qimen other tables | Evidence debt | Apply the same row-level contract beyond the pattern table. |
| Bazhai | Evidence debt | 大游年 patterns, 东四/西四 grouping, and 吉凶 ratings need row provenance or explicit `engine_model`. |
| Xuankong | Evidence debt | Plate tests cite 《沈氏玄空学》, but published 双星加会 meanings embed citations as prose without structured evidence. |
| Liuyao | Evidence debt | 《周易》卦爻辞 has a text table, but timing and derived rules use scope strings without a structured classic contract. |
| Huangli | Mostly good | 建除 separates classic and product projections. The 黄道/黑道 table still needs the same explicit contract. |

## Fixed scope misuses

### 2026-12-09

- Bazi 魁罡 no longer projects onto year, month, or hour pillars. The day-pillar
  hit exposes its 《三命通会》 citation.
- Bazi bond 魁罡/日德/日贵 no longer perform a branch-only cross-chart lookup.
  They now report whether each chart's own day pillar carries the named rule.
- Ziwei `辅弼拱主` now requires 紫微 in the life palace, as required by
  《紫微斗数全书·卷一·定贵局》.
