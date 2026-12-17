//ff:func feature=tango type=parser control=sequence
//ff:what applyCaseChildKo — dispatch one case-body item, append it, and report its slot kind
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// applyCaseChildKo tries each case-body statement form in turn — required field
// (필수다), node registration (규칙이다), don't attack edge (무효다), supersede edge
// (배제한다) — appends the match onto c, and returns the StmtRef slot kind (0 Require
// · 1 Node · 2 Attack · 4 Supersede) so the encoder can assign the body coordinate.
// A case only judges: a do/run/undo statement (한다·쓴다/진행한다/되돌린다) is still
// parsed so its own syntax errors surface, then rejected. It mirrors
// parser.applyCaseChild.
func applyCaseChildKo(c *ast.Case, it scan.Item, path string) (int, error) {
	if it.Text == "순환 가능하다." {
		if c.AllowCycles != nil {
			return 0, errAtKo(path, it.No, diag.CodeSyntax, "순환 가능하다. 중복 선언")
		}
		c.AllowCycles = &ast.Span{Line: it.No, Col: it.Col, EndLine: it.No, EndCol: it.Col + len(it.Text)}
		return 5, nil
	}
	if req, ok, err := parseRequireKo(it, path); err != nil {
		return 0, err
	} else if ok {
		c.Requires = append(c.Requires, req)
		return 0, nil
	}
	if node, ok, err := parseNodeKo(it, path); err != nil {
		return 0, err
	} else if ok {
		c.Nodes = append(c.Nodes, node)
		return 1, nil
	}
	if atk, ok, err := parseAttackKo(it, path); err != nil {
		return 0, err
	} else if ok {
		c.Attacks = append(c.Attacks, atk)
		return 2, nil
	}
	if edges, ok, err := parseSupersedeChainKo(it, path); err != nil {
		return 0, err
	} else if ok {
		c.Supersedes = append(c.Supersedes, edges...)
		return 4, nil
	}
	if sup, ok, err := parseSupersedeKo(it, path); err != nil {
		return 0, err
	} else if ok {
		c.Supersedes = append(c.Supersedes, sup)
		return 4, nil
	}
	if _, ok, err := parseExecKo(it, path); err != nil {
		return 0, err
	} else if ok {
		return 0, errAtKo(path, it.No, diag.CodeRemovedForm, "사안 %q: 사안은 판정만 한다 — do·진행한다·되돌린다 문장은 사안에 쓸 수 없다(do 문장은 업무 본문에 쓴다)", c.Name)
	}
	return 0, errAtKo(path, it.No, diag.CodeUnknownStatement, "unrecognized case statement: %q", it.Text)
}
