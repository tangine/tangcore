//ff:func feature=tango type=parser control=selection
//ff:what caseItemKo — match one 사안 body item against its form's pattern, append it, and report its slot kind
package ko

import (
	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/scan"
	"github.com/toulminhq/tangocore/go/pkg/diag"
)

// caseItemKo parses one 사안 body item: the form selected by caseFormKo is
// matched against its pattern and the result appended onto c. It returns the
// slot kind (0 require, 1 node, 2 attack, 4 supersede, 5 cycle permission). An execution
// statement is a removed form in a case; an item of no form is unknown.
func caseItemKo(c *ast.Case, it scan.Item, path string) (int, error) {
	if it.Text == "순환 가능하다." {
		return applyCaseChildKo(c, it, path)
	}
	toks, err := blockToksKo(it, path)
	if err != nil {
		return 0, err
	}
	switch caseFormKo(toks) {
	case "require":
		r, err := matchRequireKo(toks, it, path)
		c.Requires = append(c.Requires, r)
		return 0, err
	case "node":
		n, err := matchNodeKo(toks, it, path)
		c.Nodes = append(c.Nodes, n)
		return 1, err
	case "attack", "force":
		a, err := matchAttackKo(toks, it, path)
		c.Attacks = append(c.Attacks, a)
		return 2, err
	case "chain":
		edges, err := matchChainKo(toks, it, path)
		c.Supersedes = append(c.Supersedes, edges...)
		return 4, err
	case "supersede":
		s, err := matchSupersedeKo(toks, it, path)
		c.Supersedes = append(c.Supersedes, s)
		return 4, err
	case "exec":
		return 0, errAtKo(path, it.No, diag.CodeRemovedForm, "사안 %q: 사안은 판정만 한다 — do·진행한다·되돌린다 문장은 사안에 쓸 수 없다(do 문장은 업무 본문에 쓴다)", c.Name)
	default:
		return 0, errAtKo(path, it.No, diag.CodeUnknownStatement, "unrecognized case statement: %q", it.Text)
	}
}
