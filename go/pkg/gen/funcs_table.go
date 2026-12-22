//ff:type feature=tangdown type=model
//ff:what funcsTable — a resolved package's Funcs registry as read from its Go source
package gen

// funcsTable is the Funcs registry of the package one See alias resolves to.
// Declared is false when the package has no top-level Funcs variable, so
// nothing in it is callable from TANGDOWN; Entries is keyed by Go function name.
// Problem, when not empty, is why the registry could not be read (the
// package cannot be located or parsed, or Funcs is not a readable literal):
// the alias's call sites are then not checked, and the problem itself is the
// diagnostic (TGV-040).
type funcsTable struct {
	Exports    map[string]string
	ImportPath string
	Declared   bool
	Entries    map[string]funcsEntry
	Problem    string
}
