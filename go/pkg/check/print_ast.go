//ff:func feature=check type=util control=sequence
//ff:what PrintAst — emit the document AST as indented JSON
package check

import (
	"encoding/json"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"os"
)

func PrintAst(ctx toulmin.Context, b toulmin.Backing) error {
	d, err := toulmin.Arg[*doc.Doc](ctx, b, "document")
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(d.AST)
}
