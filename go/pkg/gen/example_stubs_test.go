//ff:type feature=tangdown type=model
//ff:what exampleStubs — host symbols the generated examples use, per stub import path, with their stub kind
package gen

// exampleModule is the module path of the throwaway build module; stub host
// packages live under exampleModule + "/stubs/<original import path>".
const exampleModule = "tangdownexamples"

// exampleStubs maps a See import path (as the document wrote it, e.g.
// "bank/core") to the host symbols generated code references through it,
// each with the stub kind that decides its signature (see stubKind).
type exampleStubs map[string]map[string]string
