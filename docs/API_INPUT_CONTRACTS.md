# API input contracts

MingliGo HTTP API exposes atomic domain capabilities. Each operation owns an
explicit input struct; shared semantic facts stay canonical and are composed,
not copied into adapter-specific bags.

## Canonical vocabulary

| Field | Canonical type | Meaning | Constraint |
| --- | --- | --- | --- |
| `subject` | `contract.NatalSubject` | Calibrated natal subject | Required by natal operations |
| `standard_time` | `contract.StandardTime` | Local standard time, no DST | RFC3339 with a known fixed offset; `-00:00` is rejected |
| `longitude` | `contract.Longitude` | Decimal longitude for true solar time | `-180..180` |
| `count` | `contract.SeriesCount` | Number of consecutive items | Optional; default `1`; domain maximum applies |
| `timezone` | string | IANA timezone for current time | `time_now` only |
| `record_timezone` | string | IANA timezone for a recorded civil fact | `subject_candidates` only |

`scope` is not a MingliGo HTTP API input. Counsel owns `scope` on its MCP
aggregate tools and maps it to the corresponding atomic MingliGo operation.

## Natal series matrix

| Operation | `subject` | `standard_time` | `longitude` | `count` |
| --- | ---: | ---: | ---: | ---: |
| `bazi_liunian` | required | required | forbidden | optional |
| `bazi_liuyue` | required | required | forbidden | optional |
| `bazi_liuri` | required | required | required | optional |
| `bazi_liushi` | required | required | required | optional |
| `bazi_xiaoyun` | required | forbidden | forbidden | optional (max virtual age/pillar count per school) |
| `ziwei_liunian` | required | required | forbidden | optional |
| `ziwei_liuyue` | required | required | forbidden | optional |
| `ziwei_liuri` | required | required | forbidden | optional |
| `ziwei_liushi` | required | required | required | optional |
| `xuankong_liunian` | forbidden | required | forbidden | optional |

Xuankong also requires `zuo_shan` and `xiang_shan`. Huangli uses its own
`huangli.Count` upper bound (30) and requires `event`.

`bazi_xiaoyun.count` is not an output-array length: the response always contains
both schools, and `count` bounds the virtual-age/pillar sequence within each
school.

## Contract rules

- The generated document is OpenAPI 3.1 and declares JSON Schema 2020-12 as
  its dialect.
- Objects are closed: `additionalProperties` is false.
- Closed top-level `oneOf` input unions have no root properties. Each branch
  owns its own closed property set; a root-level `additionalProperties: false`
  would incorrectly reject every documented branch field.
- Required fields are exact per operation; adapters do not widen them.
- The same semantic field has the same name, type, unit, format, and default.
- Defaults are explicit in schema. `count` defaults to `1`; facts never default.
- Counsel MCP aggregates may add `scope`, but shared field semantics must match
  the atomic MingliGo operation being called.
- Input schema and runtime validation are both authoritative: schema rejects
  invalid shapes early, and domain capability validation protects direct use.
- Runtime invariants are published, not inferred. Successful `city_info`,
  `subject_candidates`, and `huangli_days` responses have at least one item in
  their primary array.

## Ownership

- `examples/mingligo-api/internal/apicontract` owns all atomic operation input/output schemas.
- Shared natal-subject input groups live in the same API contract layer.
- API handlers call atomic domain capabilities and pass domain Views through directly.
- Counsel owns MCP tool contracts and aggregate schemas.
