//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what applyEach — retain the enclosing loop path on every ordered endpoint action
package parser

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
	"regexp"
)

var eachEN = regexp.MustCompile("^for each `([^`]+)` in ctx\\[\"([^\"\\\\]+)\"\\]$")

func applyEach(ep *ast.Endpoint, head item, path string, m []string) error {
	if len(head.Children) == 0 {
		return errAt(path, head.Line, diag.CodeNestedItemsNeeded, "each requires a numbered do body")
	}
	if m[1] == "judgments" {
		return errAt(path, head.Line, diag.CodeArgBlock, "judgments is read-only")
	}
	loop := ast.Iteration{Mode: "each", Item: m[1], List: m[2], Line: head.Line}
	start := len(ep.Execs)
	for _, child := range head.Children {
		if err := requireOrderedBody(child, "each", path); err != nil {
			return err
		}
		var err error
		if sub := eachEN.FindStringSubmatch(child.Text); sub != nil {
			err = applyEach(ep, child, path, sub)
		} else if err = rejectChildren(child, path); err == nil {
			err = applyEndpointExec(ep, child, path)
		}
		if err != nil {
			return err
		}
	}
	for i := start; i < len(ep.Execs); i++ {
		ep.Execs[i].Each = append([]ast.Iteration{loop}, ep.Execs[i].Each...)
	}
	return nil
}
