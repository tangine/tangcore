//ff:func feature=tango type=util control=iteration dimension=2
//ff:what ruleDecl — the rule declaration of a package with a name
package registry

import "github.com/toulminhq/tangocore/go/pkg/ast"

// ruleDecl returns the first rule declaration (tango:Rules) named name among
// the documents of p, in file name order, or nil. Rule names are package
// level (two documents declaring one is TGV-030).
func ruleDecl(p *tangoPackage, name string) *ast.InlineRule {
	for _, d := range p.Docs {
		for i := range d.AST.Rules {
			if d.AST.Rules[i].Name == name {
				return &d.AST.Rules[i]
			}
		}
	}
	return nil
}
