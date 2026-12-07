package ziwei

// This file defines the domain-owned, JSON-roundtrip view types for the
// Ziwei 合盘 (bond) output. Because Bond and its sub-types already carry
// jsonschema tags with readable field names, the View is a structural
// mirror of Bond: a JSON roundtrip maps 1:1.

// BondView is the domain-aggregated output of a Ziwei bond. It mirrors
// Bond's JSON structure so a roundtrip is lossless.
type BondView = Bond

// View produces the wire-ready view from a computed bond.
func (b Bond) View() BondView { return b }
