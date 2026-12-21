//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what parseDefinitionsSection — parse the tangdown:Definitions section's terms
package parser

import "github.com/tangine/tangcore/go/pkg/ast"

// parseDefinitionsSection parses each constant, string-list, file, or struct term Definition. Errors are collected per item (each item is
// independent), so one run reports every bad item in line order.
func parseDefinitionsSection(sec section, path string) ([]ast.Definition, error) {
	items, err := parseItems(sec.Lines, sec.LineOffset, path)
	errs := appendError(nil, err)
	defs := make([]ast.Definition, 0, len(items))
	for _, it := range items {
		def, err := parseDefinitionItem(it, path)
		err = trailOrMiss(it, err, func(c item) error {
			_, err := parseDefinitionItem(c, path)
			return err
		}, "means", "reads")
		if err != nil {
			errs = appendError(errs, err)
			continue
		}
		defs = append(defs, def)
	}
	return defs, joinErrors(errs)
}
