//ff:func feature=tangdown type=validator control=iteration dimension=2
//ff:what checkCaseBindings — guard direct generators that bypass package diagnostics
package gen

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func checkCaseBindings(docs []*ast.Document) error {
	counts := map[string]int{}
	var names []string
	for _, d := range docs {
		for _, c := range d.AbstractCases {
			if _, ok := counts[c.Name]; ok {
				return fmt.Errorf("gen: duplicate abstract case %q", c.Name)
			}
			counts[c.Name] = 0
			names = append(names, c.Name)
		}
	}
	if len(names) == 0 {
		return nil
	}
	for _, d := range docs {
		for _, c := range d.Cases {
			counts[c.Name]++
		}
	}
	for _, name := range names {
		if counts[name] != 1 {
			return fmt.Errorf("gen: abstract case %q needs one implementation, found %d", name, counts[name])
		}
	}
	return nil
}
