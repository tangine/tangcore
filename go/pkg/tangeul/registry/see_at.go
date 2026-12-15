//ff:func feature=tango type=util control=sequence
//ff:what seeAt — the span of a See statement
package registry

import "github.com/toulminhq/tangocore/go/pkg/ast"

// seeAt returns the span of See statement s.
func seeAt(s ast.See) ast.Span {
	return ast.Span{Line: s.Line, Col: s.Col, EndLine: s.EndLine, EndCol: s.EndCol}
}
