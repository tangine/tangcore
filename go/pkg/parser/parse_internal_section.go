//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what parseInternalSection — parse the tangdown:Internal section's triggers
package parser

import "github.com/tangine/tangcore/go/pkg/ast"

// parseInternalSection parses each `on <event>` / `every <interval>` trigger. Errors are collected per item (each item is
// independent), so one run reports every bad item in line order.
func parseInternalSection(sec section, path string) ([]ast.Internal, error) {
	items, err := parseItems(sec.Lines, sec.LineOffset, path)
	errs := appendError(nil, err)
	ins := make([]ast.Internal, 0, len(items))
	for _, it := range items {
		in, err := parseInternalItem(it, path)
		if err != nil {
			errs = appendError(errs, err)
			continue
		}
		ins = append(ins, in)
	}
	return ins, joinErrors(errs)
}
