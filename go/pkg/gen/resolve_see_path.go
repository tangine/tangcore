//ff:func feature=tango type=codegen control=selection
//ff:what resolveSeePath — maps a tango:See logical path to its Go import path (tango/, tangostd/, else under the module)
package gen

import "strings"

// resolveSeePath maps a tango:See logical path (language-neutral, "/"-separated;
// TANGEUL §References) to its Go import path. The built-in prefixes map to
// their modules: "tango/<pkg>" becomes "github.com/toulminhq/tangocore/go/pkg/<pkg>"
// and "tangostd/<pkg>" becomes "github.com/toulminhq/<standard-module>/go/<pkg>". Any
// other path is relative to the project root and goes under module, the
// module path of the document's nearest go.mod ("internal/pay" becomes
// "<module>/internal/pay"). With no module known (module == "": a document
// without a path or without an enclosing go.mod) the path is used as written.
func resolveSeePath(pkgPath, module string) string {
	const tangoPrefix, stdPrefix = "tango/", "tangostd/"
	switch {
	case strings.HasPrefix(pkgPath, tangoPrefix):
		return "github.com/toulminhq/tangocore/go/pkg/" + strings.TrimPrefix(pkgPath, tangoPrefix)
	case strings.HasPrefix(pkgPath, stdPrefix):
		pkg := strings.TrimPrefix(pkgPath, stdPrefix)
		name, _, _ := strings.Cut(pkg, "/")
		return "github.com/toulminhq/" + standardModule(name) + "go/" + pkg
	case module == "":
		return pkgPath
	}
	return module + "/" + pkgPath
}
