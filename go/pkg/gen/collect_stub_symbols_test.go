//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what collectStubSymbols — record each alias.Symbol use in generated source with its stub kind
package gen

import (
	"regexp"
	"strings"
)

// collectStubSymbols scans src line by line for alias.Symbol references and
// records each symbol under stubs[path] with the stub kind its use implies
// (recordLineStubSymbols).
func collectStubSymbols(src, alias, path string, stubs exampleStubs) {
	ref := regexp.MustCompile(`\b` + regexp.QuoteMeta(alias) + `\.(\w+)(\([^)]*\))?`)
	if stubs[path] == nil {
		stubs[path] = map[string]string{}
	}
	for _, line := range strings.Split(src, "\n") {
		recordLineStubSymbols(ref, line, stubs[path])
	}
}
