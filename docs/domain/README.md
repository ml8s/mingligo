# Domain packages

MingliGo is a general-purpose calculation layer for Chinese metaphysics. Each
`pkg/*` package computes structured, reproducible chart, calendar, board, and
layout data from explicit inputs and rules. The packages do not provide
life advice, product UX, transport, or persistence.

## Layered model

```text
Foundations
  tianwen, ganzhi, tables, luoshu, city
        ↓
Chart and cycle domains
  bazi, ziwei
        ↓
Divination and calendar domains
  liuyao, qimen, huangli
        ↓
Feng-shui domains
  bazhai, xuankong, fengshui
```

Foundations are the only shared language for time and stems/branches. Chart
domains may consume foundations, but they never depend on transport or product
code.

## Package contract summary

| Package | Primary entry | Result model |
|---|---|---|
| `tianwen` | `ComputeBazi`, `ApparentSolarFromStandard`, `ShichenFromStandard`, `ResolveStandard` | Pillars, LAST, lunar dates, boundary candidates |
| `ganzhi` | Typed enums, parsers, relation tables | Gan/Zhi/Wuxing, hidden stems, Nayin, relations |
| `tables` | `Load` | Explicit startup barrier for embedded tables |
| `luoshu` | Shared palace table and loaders | 洛书九宫 / 后天八卦 facts |
| `city` | `ResolveCandidates` | Embedded place candidates with longitude/timezone |
| `bazi` | `ComputeChart`, `ComputeCore`, cycle APIs | Complete 八字 chart and flow projections |
| `ziwei` | `ComputeChart`, `ComputeChartWithBasis`, flow APIs | Complete 紫微 chart and flow layers |
| `liuyao` | `NewCoinsCasting`, `NewValuesCasting`, `ComputeChart` | Auditable casting and 六爻 board |
| `qimen` | `ResolveMethod`, `ComputeChartWithMethod` | Typed 奇门 method and board |
| `huangli` | `QueryDate` | One-day 黄历 facts and event assessment |
| `bazhai` | `ComputeChart`, `ComputeLayout` | 命卦, 大游年, 门主灶 |
| `xuankong` | `ComputeChart`, `ComputeSanYuanYun` | 玄空飞星 board |
| `fengshui` | `ComputeAnnualFlyingStars`, mountain/star tables | 24 mountains and annual stars |

## Shared invariants

### Explicit time

Domains that depend on birth or event time use the common time model in
[`../TIME_MODEL.md`](../TIME_MODEL.md). They do not invent their own DST or
true-solar-time rules. Direct `Compute*` APIs expect a standard-time
`time.Time`; use `tianwen.ResolveStandard` when DST, ambiguous wall-clock input,
时辰-only input, or longitude ranges require boundary resolution.

### Embedded data, fail-closed loading

Domain packages embed their tables and load them lazily. `tables.Load` is an
optional aggregate startup barrier. Loaders validate the embedded JSON/YAML
shapes and fail closed; they do not fall back to partial tables.

### Policy is public

Where schools differ, the package exposes the chosen rule:

- Bazi exposes 晚子时 and dual-reference 神煞 policy.
- Ziwei exposes lunar projection basis.
- Qimen exposes scope, school, and 定局 method.
- Liuyao casting exposes coin convention and moving lines.
- Feng-shui boards expose period, boundary, and plate policy.

### Facts versus interpretation

Some packages emit evidence such as 扶抑 candidates, 调候 candidates, 格局
structure, 用神 candidates, patterns, or timing candidates. These are domain
facts and auditable intermediate layers. They are not guarantees, counsel, or a
final reading.

Provenance follows the evidence classes described in
[`evidence-audit.md`](evidence-audit.md). A rule may claim a classic source only
when the implementation condition is supported by the cited passage; otherwise
it stays an explicit `product_projection`.
The shared loader rejects malformed evidence, duplicate evidence IDs, and
missing domain-required IDs. Chart/layout/day outputs expose the applicable
facts under `evidence`.
The authority registry additionally binds every manifest fact to its registered
domain, audit status, and covered source.

### Domain output: aggregated facts, not a display model

A domain result is the complete, readable set of 命理 facts for one calculation. The domain owns the *shape* of those facts because grouping is itself domain knowledge: one 六爻 line is a single fact with its 干支, 六亲, 旺衰, and flags together, not three parallel arrays that a consumer must zip by index. Likewise a 命理域 (e.g. 用神/格局/应期) is one grouped layer of facts, not loose top-level fields; generic containers such as `analysis`/`facts` are intentionally absent.

The domain does **not** decide how results are displayed. Presentation concerns — generated IDs, display labels, enum dropdowns, and rendering — belong to the adapter (MCP) or the frontend. A protocol layer should transmit the domain's aggregated result unchanged and declare a schema for it; it should not rebuild the domain's data.

This is why MCP handlers transmit the domain View unchanged; only small transport DTOs for sequence/oneOf wrapping exist, and they add no 命理 facts. Field naming follows the domain vocabulary (pinyin terms such as `gong`, `ri_chen_yue_jian.ri_chen.gan`, `yao_wei`); renaming to a protocol's English vocabulary is a separate, explicitly-reviewed migration.

### Determinism

Domain entry points do not call the network and do not use random behavior.
Randomness belongs to the caller, except for explicitly named secure casting
helpers. A fixed input and fixed rule set produce the same result.

## Compatibility and scope

- Primary tested calendar range is 1900–2100.
- Longitude is east-positive and must be in `[-180, 180]`.
- Longitude `0` is a valid Greenwich value.
- Timezone names are IANA names.
- Public JSON field names are compatibility surfaces.
- Reference fixtures prove agreement at a recorded source version, not universal
  correctness across all schools.

See [`../VALIDATION.md`](../VALIDATION.md) for exact sources and limits.

## Domain index

| Document | Package scope |
|---|---|
| [`foundations.md`](foundations.md) | `tianwen`, `ganzhi`, `tables`, `luoshu`, `city` |
| [`bazi.md`](bazi.md) | 八字 and time cycles |
| [`ziwei.md`](ziwei.md) | 紫微斗数 |
| [`liuyao.md`](liuyao.md) | 六爻 |
| [`qimen.md`](qimen.md) | 奇门遁甲 |
| [`huangli.md`](huangli.md) | 黄历 |
| [`fengshui.md`](fengshui.md) | 八宅, 玄空, 24 mountains, annual stars |
