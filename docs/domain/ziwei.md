# `pkg/ziwei`

`ziwei` computes 紫微斗数 chart facts and flow projections from a standard
birth instant, longitude, gender, and an explicit lunar calendar basis.

## Time contract

The default entry is:

```go
chart, err := ziwei.ComputeChart(standardTime, longitude, gender)
```

It uses the `local_astronomical` lunar basis and derives:

- the lunar date from the standard local date;
- the 时辰 from local apparent solar time.

To select a school-compatible calendar basis explicitly, use:

```go
chart, err := ziwei.ComputeChartWithBasis(
    standardTime,
    longitude,
    gender,
    tianwen.LunarBasisOfficial,
)
```

Available bases are documented in
[`TIME_MODEL.md`](../TIME_MODEL.md#lunar-projection-bases):

- `official`: Beijing civil date and UTC+8 calendar;
- `local_label`: local date label with the UTC+8 calendar table;
- `local_astronomical`: local standard date and locally assigned lunations.

This choice is not cosmetic: midnight, overseas longitudes, and calendar-boundary
cases can change the lunar date used to place the chart.

## Core chart

`ziwei.ComputeChart` returns a complete typed chart. The model is intended for
application and interpretation layers, not for string scraping. It includes the
palace arrangement, star placements, brightness, four transformations, and
related chart facts defined by the implementation.

## Pattern provenance

Every matched `ge_ju` carries structured evidence:

- `classic_core` requires a verified book, chapter, and quoted text.
- `classic_projection` projects a verified passage into a deterministic
  condition and discloses that projection.
- `product_projection` explicitly discloses a compatibility or modern judgment
  and must begin with `MingliGo 产品事件简表`; it is never presented as a
  classical rule.

The initial audit found that `辅弼拱主` was firing from 左辅/右弼 in the life
triad even when 紫微 was not in the life palace. 《紫微斗数全书·卷一·定贵局》
defines the pattern as “紫微守命，二星来拱是也，夹之亦然.” The condition now
requires 紫微 in the life palace and the cited flanking case is recognized.
The former `紫微朝垣` was corrected to `紫府朝垣`: 《紫微斗数全书》 ties the
formation to 紫府守命 at 寅/申 and an active Lu in the command triad; ordinary
auspicious stars only enhance it and are not treated as the formation condition.
`月朗天门` likewise follows the direct 定贵局 condition that 太阴守亥命.
Patterns whose current condition is a modern or iztro-compatible projection
remain `product_projection` until each rule can be audited against a checkable
passage.

## Cycle APIs

Beyond the natal chart, the package exposes explicit cycle layers:

| Cycle | API family |
|---|---|
| 大限 | `ComputeDaXian` |
| 流年 | `ComputeLiuNianSeries` |
| 流月 | `ComputeLiuYueSeries` |
| 流日 | `ComputeLiuRiSeries` |
| 流时 | `ComputeLiuShiSeries` |

Flow series take the natal `FlowContext` (same lunar basis as the chart), a
standard-time selector, and a `count`; each item carries its own boundary
facts rather than silently rounding a date; the flow-month/flow-day/flow-hour
resolvers that locate those boundaries are internal to the package.

## Compatibility

`ComputeBond` compares two subjects' chart facts and returns a typed compatibility
result. Callers should pass consistently prepared chart facts; mixing one chart
computed with `official` lunar basis and another with `local_astronomical` is a
domain-policy mismatch, not a numeric bug.

## Validation

Ziwei fixtures include 100 flow-board golden cases and minor-star brightness
tables cross-checked against `iztro` 2.5.8/2.6.1. See
[`../VALIDATION.md`](../VALIDATION.md#ziwei) for details.
