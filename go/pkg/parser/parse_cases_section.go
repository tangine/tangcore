//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what parseCasesSection — parse the tango:Cases section's case blocks
package parser

import "github.com/toulminhq/tangocore/go/pkg/ast"

// parseCasesSection parses each "in case of `name`" block. Errors are collected per item (each item is
// independent), so one run reports every bad item in line order.
func parseCasesSection(sec section, path string) ([]ast.Case, error) {
	items, err := parseItems(sec.Lines, sec.LineOffset, path)
	errs := appendError(nil, err)
	cases := make([]ast.Case, 0, len(items))
	for _, it := range items {
		c, err := parseCaseItem(it, path)
		if err != nil {
			errs = appendError(errs, err)
			continue
		}
		cases = append(cases, c)
	}
	return cases, joinErrors(errs)
}
