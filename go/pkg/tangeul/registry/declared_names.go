//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what declaredNames — every case, definition, rule and endpoint name a document declares, in document order
package registry

import "github.com/tangine/tangcore/go/pkg/ast"

// declaredNames lists the definition, rule, case and endpoint names d
// declares, in the order of their sections.
func declaredNames(d *ast.Document) []declaredName {
	var out []declaredName
	for _, def := range d.Defs {
		out = append(out, declaredName{Kind: "definition", Name: def.Name, At: nameAt(def.NameSpan, def.Line, def.Col, def.EndLine, def.EndCol)})
	}
	for _, r := range d.Rules {
		out = append(out, declaredName{Kind: "rule", Name: r.Name, At: nameAt(r.NameSpan, r.Line, r.Col, r.EndLine, r.EndCol)})
	}
	for _, c := range d.AbstractCases {
		out = append(out, declaredName{Kind: "abstract case", Name: c.Name, At: caseNameAt(c)})
	}
	for _, c := range d.Cases {
		out = append(out, declaredName{Kind: "case", Name: c.Name, At: caseNameAt(c)})
	}
	for _, ep := range d.Provides {
		out = append(out, declaredName{Kind: "endpoint", Name: ep.Name, At: nameAt(ep.NameSpan, ep.Line, ep.Col, ep.EndLine, ep.EndCol)})
	}
	return out
}
