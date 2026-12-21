//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what parseSeeSection — parse the tangdown:See section's package references
package parser

import "github.com/tangine/tangcore/go/pkg/ast"

// parseSeeSection parses each "see `alias` from `package`" entry. Errors are collected per item (each item is
// independent), so one run reports every bad item in line order.
func parseSeeSection(sec section, path string) ([]ast.See, error) {
	items, err := parseItems(sec.Lines, sec.LineOffset, path)
	errs := appendError(nil, err)
	sees := make([]ast.See, 0, len(items))
	for _, it := range items {
		see, err := parseSeeItem(it, path)
		err = trailOrMiss(it, err, func(c item) error {
			_, err := parseSeeItem(c, path)
			return err
		}, "see")
		if err != nil {
			errs = appendError(errs, err)
			continue
		}
		sees = append(sees, see)
	}
	return sees, joinErrors(errs)
}
