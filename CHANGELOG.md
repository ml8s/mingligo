# Changelog

All notable changes to MingliGo are documented in this file. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Versioning follows
[Semantic Versioning](https://semver.org/) with the explicit v0 policy defined
in [`docs/COMPATIBILITY.md`](docs/COMPATIBILITY.md).

## [Unreleased]

The first tagged release (`v0.1.0`) will be cut from this state once the
standardization passes complete.

### Added

- Kernel error contract: every `pkg/*` public compute entry point returns
  `(T, error)`; failure is always a function of the input, never a panic.
- Error sentinels, `errors.Is`-classifiable across domain boundaries:
  `tianwen.ErrUnsupportedTime`, `tianwen.ErrInvalidLongitude`,
  `tianwen.ErrInvalidDate`, `ganzhi.ErrUnknownSymbol`,
  `liuyao.ErrInvalidCasting`, `liuyao.ErrInvalidChart`,
  `qimen.ErrUnknownMethod`, `qimen.ErrInvalidYongShen`,
  `huangli.ErrInvalidQuery`, `bazi.ErrInvalidCore`,
  `ziwei.ErrInvalidCore`, `ziwei.ErrInvalidFlowContext`, and
  `ziwei.ErrInvalidBondSideFacts`.
- `tianwen.CheckLongitude` as the single longitude validation point shared by
  every domain entry that takes a longitude (rejects non-finite values).
- Machine-enforced kernel no-panic rule (`TestFactCoreHasNoPanicCalls`);
  `func init()` is the only sanctioned panic site.
- Shared immutable evidence `Bundle`: domain loaders index a validated
  manifest once, and provenance selection fails closed on unknown IDs instead
  of silently omitting evidence.
- Reference HTTP adapter classifies client sentinels as HTTP 422 and reports
  unclassified errors fail-closed as HTTP 500 Problem Details.
- Release workflow (`release.yml`): a `vX.Y.Z` tag reruns the full source gate
  on the tag before publishing the GitHub release.
- Image SBOM (SPDX JSON) generated and published as a workflow artifact next
  to the approved artifact manifest.
- `make race`, `make cover`, and `make bench` standard targets.
- CI: dedicated race-detector job and per-package coverage reporting on every
  pull request; nightly workflow fuzzes the closed-symbol decode paths and
  captures benchmarks as artifacts for regression comparison.
- bazi benchmarks restored as first-class tests (chart assembly, bonds,
  flow-year series, 小运 series); stale `.bak` files removed. The 五虎遁 /
  五鼠遁 anchors from the removed file are already covered by
  `bazi_correctness_test.go`.

### Changed

- **Breaking (v0 policy):** generated OpenAPI now explicitly uses JSON Schema
  2020-12, `standard_time` publishes a known-fixed-offset RFC3339 pattern that
  rejects `-00:00`, and the `city_info`, `subject_candidates`, and
  `huangli_days` primary arrays publish their non-empty runtime invariant with
  `minItems: 1`.
- **Breaking (v0 policy):** Bazi flow-core fields now stay in the symbol
  space. 流年/流月/流日/流时 十神, 大运 十神 and 五行, 小运 十神, and 流时时辰 use
  `ganzhi.ShiShen`, `ganzhi.Wuxing`, and `ganzhi.Zhi`. The boundary no longer
  decodes these values to text and re-encodes them for the View.
- **Breaking (v0 policy):** mutable public foundation arrays were removed.
  `ganzhi.HourRanges` is replaced by `HourRange(zhi)`, and
  `tianwen.JieQiLongitudes` / `JieQiNames` are replaced by copy-returning
  functions. Shared loader state can no longer be mutated by callers.
- **Breaking (v0 policy):** Bazi 格局 output now uses the domain-named
  `ge_ju.sheng_ke` contract with `ge_ju_shen`, `ke_shen`, and `sheng_shen`.
  The generic `structure`, `controller`, and `generator` keys were removed.
- **Breaking (v0 policy):** Qimen's official View uses `luo_gong`,
  `nian_gan_luo_gong`, and `zhuan_zhan` (`shi_wu`, `liu_zei`, `tian_wang`).
  The generic `facts`, `nian_gan_gong_facts`, and `special_facts` keys were
  removed.
- **Breaking (v0 policy):** Liuyao conflict evidence uses the domain key
  `guan_xi` instead of the generic `facts`.
- Subtraction cleanup removed unused API-contract type aliases, dead flow View
  types, the unused `tianwen.AllBoundaryKinds` convenience slice, and the
  unused `ErrCivilTimeGap` sentinel.
- **Breaking (v0 policy):** removed `liu_po` from Bazi relation detection,
  canonical relation output, flow interactions, full snapshots, and the API
  relation enum. The six-break list comes from the 卜筮 system (《卜筮正宗》),
  not a Bazi-specific classical relation enumeration; retaining it would mix
  domains. The unused `ganzhi` six-break table was also removed.
- **Breaking (v0 policy):** `luoshu.TrigramNumber` now returns `(int, error)`,
  loads its table fail-closed, and rejects non-trigram input (including the
  center palace) instead of silently returning palace zero.
- **Breaking (v0 policy):** the 地支六合 loader no longer projects 午未 to 土.
  The five explicit five-element transformations remain sourced projections,
  while 午未 preserves the authoritative 日/月 designation. Relation details now
  render `午未合（日/月）` and its relation element is empty.
- Foundation tables in `ganzhi`, `luoshu`, and `fengshui` now load immutable
  evidence bundles bound to authority registry families. Loader startup fails
  closed if a manifest fact is missing or not covered by its authority.
- Corrected 人元司令分野 to the audited 《子平真诠评注·论阴阳生死》 table.
  The 申月 source phase `戊己土十日` is now represented as one composite phase;
  the previous arbitrary 己7/戊3 split is removed. The loader requires all 12
  months and exactly 30 source-table days per month.
- Corrected 地支藏干 evidence scope. The member set cites 《渊海子平·又地支藏遁歌》;
  the separate main/middle/minor order is an explicit 《子平真诠评注》 projection
  based on 本主/当旺 before 长生/得气.
- Bazi relation explanations no longer state that a mere 天干五合 or 地支六合 has
  completed transformation. They now display `合（化气倾向…）`; actual transformation
  still requires the domain's conditional judgment rather than pair presence.
- Full 三合/三会 and complete 刑组 facts now retain every pillar occurrence of a
  repeated branch instead of collapsing to the first pillar. Relation-link IDs use
  the canonical table group so repeated occurrences still point to the matching
  `guan_xi` fact.
- Bazi shensha descriptions now stay at the fact/interpretation boundary: they
  disclose the structural hit and explicitly mark traditional 取象 as not a
  completed judgment. Unqualified “主……” conclusions moved out of the core chart
  contract so counsel cannot mistake them for engine-endorsed outcomes.
- Xuankong's incomplete 收山/出煞 result no longer emits “宜择时改向”; it now
  reports the理气 fact and retains the mandatory actual-砂水 qualification.
- Fengshui's purple-white star vocabulary and Luoshu flight order moved from
  hardcoded Go arrays into `data/purple_white.json`. The loader now validates
  all nine star rows, unique star numbers, non-empty names/colors, valid
  elements, and an eight-palace flight order excluding the center.
- **Breaking (v0 policy):** removed the modern “地支暗合” (`an_he`) relation from
  Bazi relations, canonical `guan_xi`, flow interaction output, and the API
  relation-kind contract. It was a modern hidden-stem heuristic without a
  direct classical enumeration; MingliGo now keeps only evidence-backed
  relation families in the official domain.
- **Breaking (v0 policy):** reduced pillar 自合 (`self_he`) to the six groups
  explicitly listed by 《三命通会·卷二·论十干化气》: 甲午、丁亥、戊子、辛巳、
  壬午、癸巳. Six modern hidden-stem extrapolations were removed from the
  official output to avoid presenting a modern school convention as a classical
  rule.
- **Breaking (v0 policy):** `bazi.ComputeChart`, `bazi.ComputeCore`, and
  `bazi.ComputeChartFromCore` now return errors instead of panicking and
  validate supported time range and longitude like every other domain entry.
- **Breaking (v0 policy):** Bazi and Ziwei `ComputeBond` now return
  `(Bond, error)`; they validate both natal inputs and load their rule tables.
- **Breaking (v0 policy):** Bazi `Core`, Ziwei `Core`, Ziwei
  `FlowContext`, and Ziwei `BondSideFacts` now carry closed-domain validation.
  Empty pillars/palaces, mismatched projections, invalid enum values, and
  incomplete flow anchors fail instead of producing misleading results.
- **Breaking (v0 policy):** direct flow/bond entries now load their domain
  tables (`bazi` series and bond, `ziwei` series/xiaoxian and bond,
  `qimen.ComputeJinhanChart`), so library callers do not depend on the HTTP
  aggregate startup barrier.
- **Breaking (v0 policy):** `fengshui.ComputeAnnualFlyingStars` returns
  `(AnnualBoard, error)` and attaches its disclosed evidence contract.
- **Breaking (v0 policy):** direct Liuyao chart input now rejects invalid
  yao values and YongShen symbols instead of returning an empty board or
  indexing a symbol table. Huangli rejects more than one event selector.
- **Breaking (v0 policy):** Liuyao tomb-school wire value changed from
  `engine_default_chen` to `zengshanbuyi_chen` so the stable value reflects
  the audited 《增删卜易》 source rather than an engine fallback.
- Added `ziwei.ComputeChartWithBasis` as the documented explicit lunar-basis
  entry and validated `ganzhi.Gender` in Bazi, Ziwei, and Bazhai public
  entries instead of falling into an implicit male/female branch.
- **Breaking (v0 policy):** Fengshui's mutable `Mountains24Table`,
  `StarTable`, and `LuoshuFlyOrder` globals are no longer exported. Callers
  use `Mountains24`, `MountainByIndex`/`MountainAt`, `StarByNumber`, and
  `FlyingOrder`; domain loader state cannot be mutated by callers.
- Fengshui's 24-mountain loader now rejects duplicate indices/names, angles
  that disagree with the 15-degree grid, and invalid yin-yang/trigram/三元龙
  values before installing loader state.
- **Breaking (v0 policy):** Luoshu's mutable `PalaceTable` and `ByNumber` are
  replaced by validated immutable accessors (`Palaces`,
  `PalaceByNumber`, `PalaceAt`). Its loader now rejects duplicate names or
  directions, invalid palace trigrams, invalid yin/yang, and malformed center
  facts before installing state.
- **Breaking (v0 policy):** Ganzhi's mutable relation/cycle table globals are
  no longer exported. Callers use immutable accessors such as
  `GanHeTable`, `ZhiHeTable`, `TripleHeTable`, `TripleHuiTable`,
  `ChongTable`, `XingTable`, `HaiTable`, `GanChongTable`,
  `ChangShengStages`, `LifeStageName`, `LifeStageNames`, and `NayinRows`.
  Hidden-stem and 人元司令分野 projections now return deep copies. The loader
  validates complete table dimensions before installing state.
- Bazi `Chart.Core()` and `Core.Clone()` now deep-copy `DaYun`, eliminating
  shared-pointer mutation between charts and derived methods.
- **Breaking (v0 policy):** Ziwei `FlowContext.SiHuaPalaces` is now a value
  slice of `SiHuaPalaceLink` rather than a mutable map.
- Reference HTTP adapter contract tests run at handler level and no longer
  require a listening socket.
- 童子煞 output text now identifies the rule as a folk shensha projection and
  keeps the conclusion as a candidate, instead of using the ambiguous phrase
  “传统取象”.
- Docker builds default to upstream proxies/mirrors; regional acceleration
  stays opt-in via `GOPROXY` / `APK_MIRROR` build args.
- golangci-lint now also runs `revive` (with an explicit rule enumeration) and
  `gocritic`, including the `exported` and `package-comments` rules: every
  exported symbol now carries a contract doc comment, machine-enforced by the
  gate alongside the no-panic rule.

### Fixed

- bazi chart/core assembly silently produced empty 神煞 / 纳音 tables when
  callers used `ComputeCore` or `ComputeChartFromCore` without prior table
  loading; the entries now load embedded tables fail-closed.
- NaN longitudes passed ziwei/qimen/liuyao validation unchanged and produced
  garbage projections; they are now rejected.
- Embedded-table load failures crashed via `panic` in ganzhi, bazi, and city
  loaders; they now return errors.
