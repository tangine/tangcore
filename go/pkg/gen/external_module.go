//ff:func feature=tangdown type=codegen control=sequence
//ff:what external_module — external Tangdown package resolution
package gen

import "strings"

func externalModule(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return strings.Contains(first, ".") && !strings.HasPrefix(first, ".")
}
