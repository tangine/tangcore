//ff:func feature=tangdown type=parser control=sequence
//ff:what applyInternalChild — parse one do child of an Internal trigger onto it
package parser

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/ast"
)

// applyInternalChild parses child as a do statement (parseBodyDo — run/check
// and undo are rejected) and appends it to in.Execs.
func applyInternalChild(in *ast.Internal, child item, path string) error {
	exec, err := parseBodyDo(child, fmt.Sprintf("internal line %d", in.Line), path)
	if err != nil {
		return err
	}
	in.Execs = append(in.Execs, exec)
	return nil
}
