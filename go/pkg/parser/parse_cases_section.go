//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what parseCasesSection — parse the tangdown:Cases section's case blocks
package parser

import "github.com/tangine/tangcore/go/pkg/ast"

// parseCasesSection parses each "in case of `name`" block. Errors are collected per item (each item is
// independent), so one run reports every bad item in line order.
func parseCasesSection(sec section, path string) ([]ast.Case, []ast.Case, error) {
	items, err := parseItems(sec.Lines, sec.LineOffset, path)
	errs := appendError(nil, err)
	var cases, abstract []ast.Case
	for _, it := range items {
		c, err := parseCaseItem(it, path)
		if err != nil {
			errs = appendError(errs, err)
			continue
		}
		if _, required := takeKeyword(it.Text, "define the case of"); required {
			abstract = append(abstract, c)
			continue
		}
		cases = append(cases, c)
	}
	return cases, abstract, joinErrors(errs)
}
