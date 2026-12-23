# Evidence audit ledger

This ledger separates two audit results:

- **Misused evidence**: a rule claimed a source, source class, or scope that the
  quoted text does not support.
- **Evidence debt**: a deterministic rule has no machine-readable provenance.
  It must be demoted to a disclosed `product_projection` (or narrowed/removed)
  until a same-scope checkable passage is found; it must not be upgraded to
  `classic_*` merely because a related idea exists.

## Current contracts

The registry in `pkg/evidence/data/authorities.json` is the audit-level owner
map for each fact family. It records the domain, stable fact-family ID, primary
source, status, scope, and notes. It does not add an API field and must remain
aligned with the wire `basis_kind`; domain manifest tests enforce coverage and
`Authority.CheckFact` enforces status plus source coverage.

Every remaining metaphysical rule now has a loader-enforced evidence boundary.
The retired `engine_model` class is no longer part of the contract. Where a
quantitative rule cannot be attributed to a passage, it is explicitly demoted
to `product_projection`; it is not silently upgraded to a classic rule.
Domain-facing names such as Bazi `ClassicEvidence` / `RuleProvenance` and Ziwei
`PatternEvidence` are aliases of `evidence.Evidence`; they may tighten
validation but must not create another wire shape.
Domain loaders store their manifests as an immutable `evidence.Bundle`.
Call-site selection is ordered and fails closed, so a missing or misspelled
fact-family ID cannot silently produce an output without evidence.

| Domain | Status | Notes |
|---|---|---|
| Bazi core tables | Good | `geju`, 调候, 魁罡/日德/日贵, 自合, 三奇, 小运, and 神煞 have row/table evidence contracts. Mixed direct/projection tables are split into `classic_core` and `classic_projection` authority families, and row tests bind every source to those families. |
| Bazi strength rules | Good | 《千里命稿》 supplies the audited 得令/帮扶/得气 and 扶抑 principles; `strength_rules` and `ten_god_strength_rules` are sourced modern projections. Quantitative 从格 thresholds remain a separate `product_projection`. |
| Ziwei patterns | Good | Patterns carry `classic_core` or disclosed `product_projection`; five have direct classical conditions, including 紫府/寅申+Lu and 月朗天门/太阴守亥. |
| Ziwei placement tables | Good | Brightness and natal placement use checked iztro compatibility provenance; 五行局起紫微 is a checked `classic_projection`. |
| Qimen | Good | Patterns retain loader-enforced structured row evidence; method, 定局, 置闰, interactions, palace facts, and the pattern evidence contract are loader-enforced. |
| Bazhai | Good | 命卦, 东四/西四, 大游年, ratings, 门主灶, and annual purple-white facts have structured provenance. |
| Foundation symbols | Good | `ganzhi`, `luoshu`, and `fengshui` foundation manifests bind their primitive tables to authority families. 地支六合 is split into pair, five-element projection, and 午未日/月 contracts; the 卜筮体系 six-break table is not used by Bazi. |
| Fengshui shared board | Good | The direct annual purple-white entry has a disclosed product projection. Twenty-four mountain and purple-white vocabulary/flight facts have their own loader-enforced authority contracts. |
| Xuankong | Good | Plate, four situations, 伏吟/反吟, star combinations, and 收山出煞 have structured provenance. |
| Liuyao | Good | Palace/世应, 纳甲, 生旺墓绝, timing, and 用神 selection use checked 《增删卜易》 passages; casting is an explicit product contract. Ten pattern families have row-level `basis`: 独发/独静 is canonical `classic_core`; the other nine are scoped `classic_projection`. |
| Huangli | Good | 建除, 黄黑道, 彭祖, and 二十八宿配日 use verified 《钦定协纪辨方书》 citations. 喜神/财神/福神方位 are split into separate disclosed product contracts because extant almanac traditions disagree. |

## Subject relation contract

`evidence.Fact` answers "which rule is this provenance for?" It does not tell a
transport consumer where a chart-level fact belongs in the UI. For aggregate
outputs, use `evidence.SubjectEvidence` with a stable `subject` key from
`pkg/evidence/data/subjects.json`.
The typed `SubjectOutput` constants are the only caller-facing aggregate scopes,
and the API layer publishes each output's subject keys as a closed enum.

Rules:

- A subject key is a stable machine key, never display copy.
- A subject must belong to its declared domain.
- Every subject declares the aggregate outputs that deliberately render it;
  one domain fact is not broadcast to unrelated outputs.
- One evidence fact may support multiple subjects when a product decision
  intentionally renders it in more than one place.
- The shared registry rejects duplicate subjects and aggregate output facts
  without a subject binding for the requested output.
- `SubjectEvidenceFor` performs the reverse check too: every evidence fact
  declared for an output must be produced by that output's provenance.
- Registry JSON is strict: unknown fields, unknown output IDs, duplicate
  subjects, duplicate facts in one binding, and trailing JSON fail at load.
- `SubjectEvidenceFor` rejects an unknown output, duplicate input facts, and
  output facts with no binding.

Current output subjects cover Bazhai, Huangli, Liuyao, Qimen, Xuankong, and
Ziwei aggregate/chart evidence, plus the Fengshui annual-star fact consumed by
Xuankong flow-year output. Conclusion-level `basis` fields do not need this
wrapper.

The shared `pkg/evidence` contract rejects:

- classic evidence without a book, chapter, quote, and verified review;
- external modern/compatibility evidence without source, scope, and verified review;
- retired `engine_model` input rather than an undisclosed fallback;
- product projection outside the disclosed product table.
- product projections that do not use the exact `MingliGo 产品事件简表`
  source or omit their disclosed scope.

## Fixed scope misuses

### 2026-12-09

- Added the shared authority registry and full-domain fact-family coverage:
  八字、紫微、六爻、黄历、奇门、八宅、玄空.
- Converged Liuyao palace/世应, 纳甲, and 生旺墓绝 to checked 《增删卜易》
  passages.
- Split the former aggregate `liuyao.patterns` evidence into ten row-level
  pattern fact families and attach `basis` to every emitted pattern.
- Converged Huangli 二十八宿配日 to 《钦定协纪辨方书》 and split the mixed
  喜神/财神/福神 evidence into one fact family per deity.
- Converged Ziwei 五行局起紫微 to the checked 《紫微斗数全书》 projection and
  removed its unused day-one lookup table.
- Corrected Ziwei `紫微朝垣` to the sourced `紫府朝垣` condition: 紫府守命 at
  寅/申 with active Lu. Also separated 辅弼拱主 from helpers sitting in the life
  palace and recognized its cited flanking case.
- Upgraded Ziwei `月朗天门` to the direct 《紫微斗数全书·定贵局》 condition and
  corrected direct citations to their actual 太微赋, 定贵局, 斗数准绳/看命总法,
  or 诸星同垣 sections.
- Split Bazi 调候 and 神煞 audit families by direct versus projected row status,
  normalized Bazi source titles to exact registry names, and added table-row
  authority binding tests.
- Added foundation authority contracts for `ganzhi`, `luoshu`, and `fengshui`;
  corrected 地支六合午未 from an unsupported 土 projection to the audited
  日/月 designation; moved 天干相冲 into the embedded table; and removed the
  unused 卜筮体系 six-break table from the Bazi relation domain.
- Corrected 人元司令分野 to the 《子平真诠评注·论阴阳生死》十二月令 table.
  The prior registry cited 《三命通会》 while the data followed the 子平 table;
  申月 now preserves the source's composite `戊己土十日` phase instead of an
  unsupported 7/3 split.
- Corrected 地支藏干 evidence scope: the member set now cites 《渊海子平·又地支
  藏遁歌》. The separate main/middle/minor ordering is a disclosed
  《子平真诠评注·论用神变化》 projection rather than claiming that the
  commander-day passage defines hidden-stem hierarchy.
- Resolved the remaining 31 audit debts by source convergence, mixed-fact
  splitting, or explicit product demotion. Quantitative thresholds and
  version-specific almanac tables were not upgraded without a same-scope text.

- Bazi 魁罡 no longer projects onto year, month, or hour pillars. The day-pillar
  hit exposes its 《三命通会》 citation.
- Bazi bond 魁罡/日德/日贵 no longer perform a branch-only cross-chart lookup.
  They now report whether each chart's own day pillar carries the named rule.
- Ziwei `辅弼拱主` now requires 紫微 in the life palace, as required by
  《紫微斗数全书·卷一·定贵局》.
