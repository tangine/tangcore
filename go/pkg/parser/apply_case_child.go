//ff:func feature=tango type=parser control=sequence
//ff:what applyCaseChild — dispatch and append one case-body statement
package parser

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// applyCaseChild tries each case-body statement form in turn (required
// field, node registration, don't attack edge, supersede edge) and appends the
// match onto c. A case only judges: a do/undo/run statement is still parsed (so
// its own syntax errors surface) but is then rejected — do statements belong
// in a provides body.
func applyCaseChild(c *ast.Case, child item, path string) error {
	if child.Text == "Cycles are allowed." {
		if c.AllowCycles != nil {
			return errAt(path, child.Line, diag.CodeSyntax, "duplicate Cycles are allowed.")
		}
		c.AllowCycles = &ast.Span{Line: child.Line, Col: child.Col, EndLine: child.Line, EndCol: child.Col + len(child.Text)}
		return nil
	}
	if req, ok, err := parseRequireItem(child, path); err != nil {
		return err
	} else if ok {
		c.Requires = append(c.Requires, req)
		return nil
	}
	if node, ok, err := parseNodeItem(child, path); err != nil {
		return err
	} else if ok {
		c.Nodes = append(c.Nodes, node)
		return nil
	}
	if atk, ok, err := parseAttackItem(child, path); err != nil {
		return err
	} else if ok {
		c.Attacks = append(c.Attacks, atk)
		return nil
	}
	if edges, ok, err := parseSupersedeChainItem(child, path); err != nil {
		return err
	} else if ok {
		c.Supersedes = append(c.Supersedes, edges...)
		return nil
	}
	if sup, ok, err := parseSupersedeItem(child, path); err != nil {
		return err
	} else if ok {
		c.Supersedes = append(c.Supersedes, sup)
		return nil
	}
	if _, ok, err := parseExecItem(child, path); err != nil {
		return err
	} else if ok {
		return errAt(path, child.Line, diag.CodeRemovedForm, "case %q: a case only judges; do/run/undo statements are not allowed in a case (write do in a provides body)", c.Name)
	}
	return errAt(path, child.Line, diag.CodeUnknownStatement, "unrecognized case statement: %q", child.Text)
}
