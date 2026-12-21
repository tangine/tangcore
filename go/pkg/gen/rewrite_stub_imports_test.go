//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what rewriteStubImports — redirect a generated file's host-package imports to stub packages and record their symbols
package gen

import (
	"regexp"
	"strconv"
	"strings"
)

// rewriteStubImports rewrites every aliased import of src other than the
// tangine and tangdown runtime packages — i.e. every See-declared host package —
// to exampleModule + "/stubs/<path>", and records in stubs the symbols src
// references through that alias (collectStubSymbols).
func rewriteStubImports(src string, stubs exampleStubs) string {
	imp := regexp.MustCompile(`(?m)^\t(\w+) "([^"]+)"$`)
	for _, m := range imp.FindAllStringSubmatch(src, -1) {
		alias, path := m[1], m[2]
		if path == "github.com/tangine/tangcore/go/pkg/tangdown" || strings.HasPrefix(path, "github.com/tangine/tangine/go/") {
			continue
		}
		src = strings.Replace(src, m[0], "\t"+alias+" "+strconv.Quote(exampleModule+"/stubs/"+path), 1)
		collectStubSymbols(src, alias, path, stubs)
	}
	return src
}
