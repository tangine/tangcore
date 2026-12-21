//ff:type feature=tangdown type=model
//ff:what goIdentMirrorNote — why validate mirrors gen's naming functions instead of importing gen
package validate

// goIdentMirrorNote documents the mirrored naming functions (goIdent,
// goIdentExported, sanitizeWord, romanizeRune, romanizeHangul, packageName,
// normalizeInterval, internalFuncName, helperNames): validate must predict
// gen's Go identifiers exactly, but it cannot import gen because gen's own
// tests import validate (an import cycle in test). The copies are pinned to
// gen's exported wrappers (gen.GoIdent, gen.PackageName, ...) by
// TestGenNamingMirror, so any drift fails the validate tests. normalizeInterval
// is left out of that test: gen's copy is changing to return an error (and to
// reject non-positive intervals, which intervalProblem already does), so it
// is kept equal to gen's parsing rule by hand.
type goIdentMirrorNote struct{}
