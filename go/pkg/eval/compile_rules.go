//ff:func feature=tango type=engine control=iteration dimension=1
//ff:what compileRules — compiles rules in document order into the compiled map
package eval

import "github.com/toulminhq/tangocore/go/pkg/ast"

// compileRules compiles each rule in document order with the document
// resolver, writing the resulting closure into compiled. A sibling rule named
// as another rule's bare function is looked up in compiled when it runs.
func compileRules(rules []ast.InlineRule, dr docResolver, compiled map[string]evalFunc) error {
	for _, rule := range rules {
		ef, err := compileRule(rule, dr)
		if err != nil {
			return err
		}
		compiled[rule.Name] = ef
	}
	return nil
}
