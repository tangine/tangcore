//ff:func feature=check type=util control=sequence
//ff:what GenerateDocument — translate the checked .geul AST into a single Go source file
package check

import (
	"os"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func GenerateDocument(ctx tangine.Context, b tangine.Backing) error {
	path, err := tangine.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	document, err := tangine.Arg[*ast.Document](ctx, b, "document")
	if err != nil {
		return err
	}
	out, err := tangine.OptArg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	return genGeul(os.Stdout, document, path, out)
}
