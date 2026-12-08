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
  `liuyao.ErrInvalidCasting`, `qimen.ErrUnknownMethod`.
- `tianwen.CheckLongitude` as the single longitude validation point shared by
  every domain entry that takes a longitude (rejects non-finite values).
- Machine-enforced kernel no-panic rule (`TestFactCoreHasNoPanicCalls`);
  `func init()` is the only sanctioned panic site.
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
