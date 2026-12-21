//ff:func feature=check type=util control=sequence
//ff:what PrintAst — emit the document AST as indented JSON
package check

import (
	"encoding/json"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
	"github.com/tangine/tangine/go/pkg/tangine"
	"os"
)

func PrintAst(ctx tangine.Context, b tangine.Backing) error {
	d, err := tangine.Arg[*doc.Doc](ctx, b, "document")
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(d.AST)
}
