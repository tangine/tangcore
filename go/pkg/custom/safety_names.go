package custom

// zeroLiterals are the literal texts stubBody takes for a zero value
// (TSV-014): the zero integer and float, and the empty interpreted and
// raw strings. nil and false are identifiers (zeroExpr).
var zeroLiterals = map[string]bool{
	"0": true, "0.0": true, `""`: true, "``": true,
}

// unmarshalPkgs are the package names whose Unmarshal returns a decoding
// error that must not be dropped (TSV-017). The name is the one the file
// calls, so a package imported under one of these names is caught too.
var unmarshalPkgs = map[string]bool{
	"json": true, "yaml": true, "toml": true, "xml": true,
}

// safetyFix is the way out the runtime-safety messages (TSV-015 to
// TSV-020) end with: a custom function that meets a value it cannot use
// returns an error, which TANGDOWN reports, rather than stopping the process.
const safetyFix = "a custom function returns an error for a value it cannot use instead of panicking"
