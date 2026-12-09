# Foundations

The foundation packages define the shared language used by every chart and
board: time, astronomy, stems/branches, palace tables, and places.

## `tianwen` — astronomy and calendar time

### Responsibilities

- Convert civil/standard time to local apparent solar time (LAST).
- Derive 时辰 and the solar-day boundary.
- Compute stems/branches for year, month, day, and hour.
- Compute 节气 instants and 建月.
- Project civil and lunar dates with explicit lunar bases.
- Resolve ambiguous date/时辰/longitude-range inputs into candidates.

### Core API

| Function | Purpose |
|---|---|
| `ApparentSolarFromStandard(t, longitude)` | Convert standard time to LAST using the timestamp's standard offset |
| `ShichenFromStandard(t, longitude)` | Derive the 时辰 branch from LAST |
| `ComputeBazi(civilTime, solarTime)` | Compute year/month pillars from civil time and day/hour pillars from LAST |
| `SolarTermTime(year, targetLongitude)` | Compute a solar-term instant |
| `JianYue(t)` | Compute the solar-term month branch |
| `NewLunarProjector(basis, location)` | Build a lunar projection under an explicit basis |
| `ResolveStandard(input)` | Normalize an ambiguous birth-time input into candidates |
| `JieQiLongitudes()` | Return a copy of the 24 solar-term longitudes |
| `JieQiNames()` | Return a copy of the 24 solar-term names |

### Important distinctions

- Direct compute entry points expect standard time; `ResolveStandard` is the
  front door for DST, vague time, ranges, and boundary ambiguity.
- Year and month pillars use civil/standard instants and solar-term boundaries.
- Day and hour pillars use LAST.
- Lunar calendar projection uses a separately selected basis.
- Solar-term arrays are returned as copies; callers cannot mutate shared
  loader state.
- LAST wall values are minute-precision in the current public conversion; see
  [`../TIME_MODEL.md`](../TIME_MODEL.md#precision-and-current-limits).

## `ganzhi` — stems, branches, and shared relations

### Responsibilities

`ganzhi` owns the primitive domain vocabulary and shared relational tables:

- 天干 and 地支 typed enums;
- 五行, yin/yang, and zodiac mappings;
- 60 甲子;
- 天干五合, 地支六合, 三合, 三会;
- 六冲, 相刑, 六害, and stem clashes;
- 藏干;
- 纳音;
- 十二长生;
- 人元司令分野.

### Design

These tables are loaded from embedded JSON and validated before use. Other
domains import `ganzhi` instead of redefining the same terms. This prevents
divergent hidden-stem tables, Nayin tables, or relation definitions. Callers
read copied relation rows through immutable accessors and typed lookup
functions; the loader validates complete table dimensions before installing
state.
Hour ranges are exposed through `HourRange(zhi)`, not a mutable public array.

### Evidence boundaries

`pkg/ganzhi/data/evidence.json` binds every relation and primitive table to a
registered authority. 地支六合 is deliberately split into three families:

- `ganzhi.branch_he_pairs` is the classical pair list.
- `ganzhi.branch_he_wuxing_projection` covers only the five pairs with an
  explicit five-element transformation source.
- `ganzhi.branch_he_sun_moon` preserves the 《钦定协纪辨方书》午/日、未/月
  rule; the pair is not silently projected to 土.

天干相冲 is a sourced projection with its scope disclosed in the registry. The
卜筮体系 six-break list is not part of the Bazi relation domain and is not kept
as an unused foundation table.

人元司令分野 uses the 《子平真诠评注·论阴阳生死》十二月令 table. The 申月
source phase is the composite `戊己土十日`; MingliGo preserves that label and does
not split it into an unsupported 7/3 projection.

地支藏干 is split into member and order contracts: the member set follows
《渊海子平·又地支藏遁歌》, while the typed main/middle/minor ordering follows the
《子平真诠评注·论用神变化》 hierarchy projection (`本主/当旺` first, then
`长生/得气`).

## `tables` — fail-closed startup barrier

Domain loaders are lazy and idempotent. `tables.Load` provides one explicit
entry point for services that prefer to fail before accepting requests:

```go
if err := tables.Load(); err != nil {
    return fmt.Errorf("initialize mingligo: %w", err)
}
```

It initializes `ganzhi`, `bazi`, `ziwei`, `liuyao`, `qimen`, `huangli`,
`bazhai`, and `xuankong`. It is optional for direct library use.

## `luoshu` — 洛书九宫

`luoshu` is the shared table for:

- palace numbers 1–9;
- palace names and directions;
- trigram names;
- five elements;
- yin/yang.

Divination and feng-shui packages use this table instead of maintaining private
palace arrays.

The table itself is immutable to callers. `PalaceByNumber(n)` classifies an
out-of-range palace with `luoshu.ErrInvalidPalace`; `PalaceAt(n)` is the safe
zero-value projection; `Palaces()` returns a loader-validated copy.

`pkg/luoshu/data/evidence.json` binds the 数阵, palace sequence, yin/yang, and
direction/element projection to their audited sources.

## `city` — embedded places

`city.ResolveCandidates(query)` searches an embedded table without network
access. The generated dataset includes:

- 2,844 China county-level records;
- 337 city records;
- 88 selected world cities.

Each record can contain longitude, latitude, timezone, localized names,
administrative region, aliases, and a bounding box.

The resolver is deliberately conservative:

- exact matches rank first;
- ambiguous names return multiple candidates;
- it never silently chooses one 朝阳区;
- empty results mean the embedded table has no match.

Geographic sources and license notices are documented in
[`pkg/city/ATTRIBUTION.txt`](../../pkg/city/ATTRIBUTION.txt).
