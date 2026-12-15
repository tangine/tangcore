//ff:func feature=check type=util control=sequence
//ff:what GenerateDocument — translate the checked .geul AST into a single Go source file
package check

import (
	"os"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func GenerateDocument(ctx toulmin.Context, b toulmin.Backing) error {
	path, err := toulmin.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	document, err := toulmin.Arg[*ast.Document](ctx, b, "document")
	if err != nil {
		return err
	}
	out, err := toulmin.OptArg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	return genGeul(os.Stdout, document, path, out)
}
