//ff:func feature=check type=util control=sequence
//ff:what ScanDocument — check one document and retain its AST for .geul generation
package check

import (
	"github.com/tangine/tangine/go/pkg/tangine"
)

func ScanDocument(ctx tangine.Context, b tangine.Backing) error {
	path, err := tangine.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}

	registerCodecs()
	doc, diags, err := checkDocument(path)
	if err != nil {
		return err
	}
	if err = b.Set(ctx, "document", doc); err != nil {
		return err
	}
	return b.Set(ctx, "diagnostics", diags)
}
