//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what ruleDecl — the rule declaration of a package with a name
package registry

import "github.com/tangine/tangcore/go/pkg/ast"

// ruleDecl returns the first rule declaration (tangdown:Rules) named name among
// the documents of p, in file name order, or nil. Rule names are package
// level (two documents declaring one is TGV-030).
func ruleDecl(p *tangdownPackage, name string) *ast.InlineRule {
	for _, d := range p.Docs {
		for i := range d.AST.Rules {
			if d.AST.Rules[i].Name == name {
				return &d.AST.Rules[i]
			}
		}
	}
	return nil
}
