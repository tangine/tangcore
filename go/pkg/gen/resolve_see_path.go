//ff:func feature=tango type=codegen control=sequence
//ff:what resolveSeePath — maps a tango:See package path to its Go import path
package gen

import "strings"

// resolveSeePath maps a tango:See package path to its Go import path: a
// "tango/..." path resolves under this module's pkg/ directory ("tango/log" becomes
// "github.com/toulminhq/tango/go/pkg/log"); any other path is
// used verbatim as an external import path.
func resolveSeePath(pkgPath string) string {
	const prefix = "tango/"
	if strings.HasPrefix(pkgPath, prefix) {
		return "github.com/toulminhq/tango/go/pkg/" + strings.TrimPrefix(pkgPath, prefix)
	}
	return pkgPath
}
