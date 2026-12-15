//ff:func feature=check type=util control=sequence
//ff:what EncodeSurface — encode a text surface and validate its references and tiling
package check

import (
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func EncodeSurface(ctx toulmin.Context, b toulmin.Backing) error {
	registerCodecs()
	path, err := toulmin.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	d, err := encodeWith(path, doc.LookupCodec)
	if err != nil {
		return err
	}
	return b.Set(ctx, "document", d)
}
