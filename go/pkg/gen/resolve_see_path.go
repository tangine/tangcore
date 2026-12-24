//ff:func feature=tangdown type=codegen control=selection
//ff:what resolveSeePath — maps a tangdown:See logical path to its Go import path (tangdown/, tangstd/, else under the module)
package gen

import "strings"

// resolveSeePath maps a tangdown:See logical path (language-neutral, "/"-separated;
// TANGEUL §References) to its Go import path. The built-in prefixes map to
// their modules: "tangdown/<pkg>" becomes "github.com/tangine/tangcore/go/pkg/<pkg>"
// and "tangstd/<pkg>" becomes "github.com/tangine/<standard-module>/go/pkg/<pkg>". Any
// other path is relative to the project root and goes under module, the
// module path of the document's nearest go.mod ("internal/pay" becomes
// "<module>/internal/pay"). With no module known (module == "": a document
// without a path or without an enclosing go.mod) the path is used as written.
func resolveSeePath(pkgPath, module string) string {
	const tangdownPrefix, stdPrefix = "tangdown/", "tangstd/"
	switch {
	case strings.HasPrefix(pkgPath, tangdownPrefix):
		return "github.com/tangine/tangcore/go/pkg/" + strings.TrimPrefix(pkgPath, tangdownPrefix)
	case strings.HasPrefix(pkgPath, stdPrefix):
		pkg := strings.TrimPrefix(pkgPath, stdPrefix)
		name, _, _ := strings.Cut(pkg, "/")
		return "github.com/tangine/" + standardModule(name) + "go/pkg/" + pkg
	case externalModule(pkgPath), module == "":
		return pkgPath
	}
	return module + "/" + pkgPath
}
