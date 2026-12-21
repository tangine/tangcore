//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what recordLineStubSymbols — record the alias.Symbol uses on one generated line with their stub kinds
package gen

import "regexp"

// recordLineStubSymbols records every ref match on line into syms with its
// stubKind. A bare rule reference never overrides a kind already derived from
// a call (a rule ref and a holds call share one signature anyway).
func recordLineStubSymbols(ref *regexp.Regexp, line string, syms map[string]string) {
	for _, m := range ref.FindAllStringSubmatch(line, -1) {
		kind := stubKind(line, m[2])
		if _, ok := syms[m[1]]; ok && kind == "rule" {
			continue
		}
		syms[m[1]] = kind
	}
}
