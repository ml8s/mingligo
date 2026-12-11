# Compatibility policy

This document states what callers may rely on across versions. It is the
companion to [`CHANGELOG.md`](../CHANGELOG.md); every breaking change is
recorded there before it ships.

## Versioning

MingliGo follows [Semantic Versioning](https://semver.org/) with an explicit
v0 policy:

- **v0.x.y** — the exported surface may still evolve. Breaking changes bump
  the minor version; fixes and additive changes bump the patch version.
- **v1.0.0 and later** — breaking changes require a new major version.

Every release is tagged `vX.Y.Z` on GitHub. Releases are cut by the
`release.yml` workflow, which reruns the full source gate on the tag before
publishing.

## Covered by compatibility promises

- The exported Go API of `pkg/*`: exported types, functions, methods, and
  constants. Adding fields to result structs and adding new symbols to closed
  symbol sets is additive (patch/minor); removing or renaming them, changing
  function signatures, or changing computed facts is breaking.
- Closed symbol sets: the text encodings of 干支 / 五行 / 门派 / 星曜 / 六亲
  symbols and their JSON marshaling are stable once released.
- Domain `View` JSON: field names and value encodings are stable within a
  minor version; new fields may appear (additive).
- The reference HTTP adapter's generated `openapi.json`: the generated
  contract is authoritative and is never handwritten. It is OpenAPI 3.1 with
  JSON Schema 2020-12 as its dialect.
- The kernel error contract: public entry points never panic; failure modes
  are the sentinel errors documented in
  [`ARCHITECTURE.md`](ARCHITECTURE.md) §6.

## Not covered

- Unexported identifiers, unexported types, and any `internal/` or
  `examples/` Go package used outside the reference adapter.
- Test fixtures and external-oracle test data; they are reproducibility
  evidence, not API.
- Docker image tags and manifests; consume images by digest.

## Supported calendar range

The guaranteed calendar range is **1900–2100** (see
[`VALIDATION.md`](VALIDATION.md)). Outside that range, entries reject with
`tianwen.ErrUnsupportedTime` instead of extrapolating.

## HTTP adapter error mapping

The reference adapter maps kernel sentinel errors to HTTP 422 (client input)
and reports any unclassified error as HTTP 500 Problem Details
(`application/problem+json`, RFC 9457) without leaking internals. This
mapping is part of the adapter's contract.

## Deprecation policy

- **v0**: no deprecation window; breaking changes are announced by the
  `CHANGELOG.md` entry of the minor release that carries them.
- **v1 and later**: a deprecated exported API is kept for at least two minor
  releases and emits a compile-visible `// Deprecated:` doc comment before
  removal.
