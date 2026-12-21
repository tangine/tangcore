// Package custom checks Go host functions against the function contract
// of TANGDOWN: the rule and do functions TANGDOWN calls, registered in each
// package's var Funcs = tangine.Registry{...}, and their helpers. It is
// the SSOT TS (codes TSP/TSV in codes.yaml), the one SSOT written as Go
// code rather than declarations. tangdown check custom runs it; yongol imports it
// for the user's own functions under specs/internal.
//
// Two targets share the contract rules (placement, Go syntax, the Funcs
// registry and Usage): standard modules use the SQL model boundary
// (TSV-012, TSV-013), and custom
// functions (everything else, yongol specs/internal among them) may not
// do I/O (TSV-011). The parsed packages are the model yongol's cross
// checks use (TANGDOWN references, Usage names, binding fields, imports).
// It uses the standard go/parser, go/ast and go/token only: no go/types,
// no packages loading, no build.
package custom

// Names the parser knows.
const (
	internalDir    = "internal"       // folder of the user code under the specs root
	manifestFile   = "manifest.yaml"  // the one reserved name: a folder holding it is the specs root
	testdataDir    = "testdata"       // folder the go tool ignores (fixtures of _test.go files)
	interfaceFile  = "interface.yaml" // tangstd package contract file, read for TSV-013
	tangstdModule = "github.com/tangine/tangstd/go"
	tanginePath    = "github.com/tangine/tangine/go/pkg/tangine"
)
