# `pkg/bazi`

`bazi` computes the structured, reproducible values needed by a 八字 chart and its time
cycles. It is the largest chart domain and the reference implementation of
MingliGo's standard-time API style.

## Time contract

The preferred entry point is:

```go
chart := bazi.ComputeChart(standardTime, longitude, gender)
```

Internally:

- year and month pillars use the civil/standard instant and solar-term bounds;
- true solar time is derived from longitude and equation of time;
- day and hour pillars use true solar time;
- gender affects 大运 direction and gender-dependent 神煞 projections, not the
  four pillars.

The lower-level API is:

```go
chart := bazi.ComputeChart(civilTime, trueSolarTime, gender)
```

It is useful when a caller has already produced LAST or must replay an explicit
historical conversion.

## Chart model

A `bazi.Chart` contains typed pillar values. Each pillar carries:

- the stem/branch pair;
- day-master trend;
- 旬 and 旬空;
- 纳音;
- 藏干 projection;
- ten-god projections for transparent and hidden stems;
- self-sitting and 十二长生 trend;
- 神煞 projections;
- void and special-pillar flags.

The chart also contains:

- 大运 direction, start distance, and steps;
- 胎元, 命宫, 身宫;
- 宫甲;
- 纳音 relations;
- 十二长生 positions;
- zodiac;
- relations such as 合, 会, 冲, 刑, 害, and stem combinations. A pair's
  five-element mapping is displayed as a `化气倾向`, not as an unconditional
  completed transformation;
- ten-god states, element states, and Lu roots;
- 官杀 and 财库 conclusions;
- 扶抑, 调候, and 格局 evidence.

## Time-cycle APIs

After computing a natal core, MingliGo can derive:

| Cycle | API |
|---|---|
| 大运 | Included in `Chart` |
| 流年 | `ComputeLiuNianSeries` |
| 流月 | `ComputeLiuYueSeries` |
| 流日 | `ComputeLiuRiSeries` |
| 流时 | `ComputeLiuShiSeries` |
| 小运 | `ComputeXiaoYunSeries` |
| 合盘 | `ComputeBond` |

Flow series take the natal `Core`, a standard-time selector, and a `count`;
each item carries its own boundary facts (`jie_xian.nian_jie` /
`jie_qi` / `ri_jie` / `shi_chen`), so callers never need to resolve
boundaries themselves.

## Evidence, not final judgment

八字 schools disagree about 用神 and weight. MingliGo therefore separates:

1. **扶抑 candidates** — strength evidence and favorable/unfavorable element
   candidates;
2. **调候 candidates** — climate-adjustment evidence;
3. **格局 evidence** — month-order 生克, transparency, rooting, and pattern
   evidence.

The core does not pretend that these always agree. A judgment product can consume
the evidence and choose its school.

### Strength provenance

The current day-master strength, ten-god strength, 扶抑喜忌 summary, and 从格
tables follow audited provenance. Day-master strength, ten-god strength, and
扶抑喜忌 cite the checked principles in 《千里命稿》 and are marked
`modern_projection` because MingliGo adds the concrete root classes and support
thresholds. 从格 keeps those numeric choices separate as `product_projection`;
the loader rejects rows without that contract. The chart exposes the selected
rule in `fu_yi.rule_basis` and each ten-god state in `rule_basis`, so consumers
can distinguish a sourced projection from a product model.

### 调候 provenance

Every `tiaohou.json` row carries row-level provenance. `classic_core` means the
primary/secondary order is directly stated by the cited 《穷通宝鉴》 passage;
`classic_projection` means the passage is classic evidence, but the two-slot
primary/secondary projection involves a disclosed simplification or branch
selection. A row is admitted only with the book, chapter, quoted text, and
`review_status=verified`; `pending_evidence` is rejected by the loader. This
evidence is exposed in the chart contract as `tiao_hou.basis`, while final
life judgments remain outside the core.

`tiaohou_conditions.json` is a separate machine rule table. It never parses
prose and never changes the 120-row provenance table. A rule matches only
existing chart facts—complete three-harmony/three-meeting groups, branch-element
counts, and transparent-stem counts—and emits the matched facts with its own
classic quote. Consumers receive these matches in `tiao_hou.conditions`; the
primary/secondary projection reflects the highest-priority matched rule, while
the base row remains the stable canonical fallback.

The condition grammar distinguishes all-pillar transparency from non-self
transparency. Phrases such as 透比劫 and 干见比肩 therefore require
`transparent_gans.scope=non_self` and never fire merely because the day master
is visible. The implementation ledger and deferred solar-term conditions are
tracked in `docs/domain/bazi-tiaohou-conditions.md`.

### 格局 and 小运 provenance

`geju_rules.json` no longer accepts a prose-only top-level note. The loader
requires a verified `classic_projection` citation from 《子平真诠·论用神》 for
the eight ordinary month-command patterns and exposes the selected citation as
`ge_ju.basis`. 建禄/月刃 uses the same citation while remaining a separate
month-lu/month-blade structure. The wire field is `ge_ju.sheng_ke`; its
children are `ge_ju_shen`, `ke_shen`, and `sheng_shen`, not a generic
`structure`/`controller`/`generator` container.

`xiaoyun_rules.json` is split by school rather than mixing two methods in one
start field. 《三命通会·论小运》 and 《星平会海·时起小运》 each carry their own
verified book, chapter, and quote; each series item exposes that citation in
`qi_fa`.

### Classical day-pillar provenance

日德, 日贵, 魁罡, and 座下自化 are no longer hard-coded boolean lists. Their
pair tables are embedded data with `classic_core` citations from 《三命通会》.
Loaders check the source, chapter, quoted text, exact pair count, validity,
uniqueness, and (for 日德/日贵) non-overlap. Bond views attach citations to
日德/日贵/魁罡; pillar views attach a citation when 座下自化 fires.
The quoted 魁罡/日德/日贵 texts name day pillars (`四日`, `五日`, `四日`);
therefore pillar projections are day-pillar only, and 魁罡 exposes its citation
on the day pillar. They are never generalized to year/month/hour pillars.
In bond output, `a`/`b` report whether each chart's own day pillar carries the
rule. These three facts do not use the other 神煞 `a_to_b`/`b_to_a` branch-lookup
contract because dropping the day stem would turn a named day-pillar rule into
an unsupported branch coincidence.

三奇 is likewise data-driven from 《渊海子平·论三奇贵人》. The three stem
sequences are cited, the matched output carries that citation, and only the
canonical forward order matches; reverse or scattered gatherings are not
invented as another 三奇 school.

## Policies

### Year, month, day, and hour boundaries

- Year boundary: exact 立春.
- Month boundary: exact 节.
- Day boundary: true solar day.
- Late 子时: current output declares its policy explicitly. Do not infer a new
  convention from a rendered string.

### 神煞 references

The chart records a dual-reference 神煞 school policy. Selected 神煞 may consider
both year and day references, and the output includes the policy instead of
hiding it.

### 神煞 provenance

`shensha_provenance.json` is the audited citation table for evidence-backed
神煞 rules. The first six audited batches cover 桃花, 驿马, 华盖, 将星, 劫煞,
亡神, 灾煞, 学堂, 天厨, 红鸾, 天喜, 十恶大败, 阳干飞刃, 天乙, 太极, 德秀,
金舆, 羊刃, 天德, 天德合, 月德, 月德合, 禄神, 阴干飞刃, 文昌, 国印, 福星贵人, 阴差阳错, 血刃, 天赦, 四废, 词馆, 孤辰, 寡宿, 勾神, 绞神, 元辰, and 童子煞. Each row uses a stable `rule_id`, a verified classic, disclosed product projection, or verified modern citation,
and the same strict contract as other classical tables: no `pending_evidence`,
no orphan rule IDs, no duplicate keys, and no missing source, chapter, or quote.
Matching natal and flow projections expose `rule_id` and `basis`.

`classic_projection` is used where the book supplies the underlying rule but
MingliGo makes a disclosed reference-stem or existence-only projection. For
example, 德秀 carries the original “无破冲克压” qualification even though the
engine currently emits the presence fact and does not evaluate the qualifying
clash/compression state as a completed judgment.

No legacy 神煞 omit `rule_id` and `basis`; compatibility-only folk tables are
explicitly classified as `product_projection` and are not presented as classical
or modern literature-backed facts.

## Validation

Major validation layers include:

- `lunar-typescript` (6tail) authoritative golden cases for pillars, 大运, and
  三元;
- 192 three-oracle solar-term boundary cases from `lunar-python`, `sxtwl`, and
  `bazi-calculator`;
- an external true-solar 八字 oracle fixture;
- independent table and boundary tests for hidden stems, Nayin, ten gods,
  神煞, provenance-gated 神煞, and 时辰;
- regional boundary tests for longitude, midnight crossing, DST-free standard
  time, and historical offsets.

See [`../VALIDATION.md`](../VALIDATION.md) for exact fixture paths and limits.
