//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what parseRulesSection — parse the tangdown:Rules section's inline rules
package parser

import "github.com/tangine/tangcore/go/pkg/ast"

// parseRulesSection parses each "`name` when <condition>" / "`name` uses" rule. Errors are collected per item (each item is
// independent), so one run reports every bad item in line order.
func parseRulesSection(sec section, path string) ([]ast.InlineRule, error) {
	items, err := parseItems(sec.Lines, sec.LineOffset, path)
	errs := appendError(nil, err)
	rules := make([]ast.InlineRule, 0, len(items))
	for _, it := range items {
		r, err := parseInlineRuleItem(it, path)
		err = trailOrMiss(it, err, func(c item) error {
			_, err := parseInlineRuleItem(c, path)
			return err
		}, "uses", "when")
		if err != nil {
			errs = appendError(errs, err)
			continue
		}
		rules = append(rules, r)
	}
	return rules, joinErrors(errs)
}
