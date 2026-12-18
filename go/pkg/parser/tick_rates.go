//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseTickRates reads absolute limits and per-tick rates on one edge.
package parser

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"regexp"
	"strconv"
)

var tickRatePattern = regexp.MustCompile(`^(Strengthen by|Weaken by|Recover by) ([0-9]+)% per tick\.$|^(Maximum|Minimum) ([0-9]+)%\.$`)

func parseTickRates(a *ast.Attack, it item, path string) error {
	fields := map[string]**float64{"Strengthen by": &a.Growth, "Weaken by": &a.Decay, "Recover by": &a.Recovery, "Maximum": &a.Ceiling, "Minimum": &a.Floor}
	for _, x := range it.Children {
		if x.Struck {
			continue
		}
		m := tickRatePattern.FindStringSubmatch(x.Text)
		if x.Ordered || len(x.Children) > 0 || m == nil {
			return errAt(path, x.Line, diag.CodeSyntax, "invalid tick setting")
		}
		key := m[1] + m[3]
		n, err := strconv.Atoi(m[2] + m[4])
		if err != nil || n > 200 || n > 100 && key != "Maximum" {
			return errAt(path, x.Line, diag.CodeNumber, "tick percentage out of range")
		}
		if *fields[key] != nil {
			return errAt(path, x.Line, diag.CodeSyntax, "duplicate tick setting")
		}
		v := float64(n) / 100
		*fields[key] = &v
	}
	base := 1.
	if a.Force != nil {
		base = *a.Force
	}
	if a.Growth != nil && a.Decay != nil || a.Ceiling != nil && (a.Growth == nil || *a.Ceiling < base) || a.Floor != nil && (a.Decay == nil || *a.Floor > base) {
		return errAt(path, it.Line, diag.CodeSyntax, "inconsistent tick rates or limits")
	}
	return nil
}
