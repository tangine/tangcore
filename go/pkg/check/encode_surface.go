//ff:func feature=check type=util control=sequence
//ff:what EncodeSurface — encode a text surface and validate its references and tiling
package check

import (
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func EncodeSurface(ctx tangine.Context, b tangine.Backing) error {
	registerCodecs()
	path, err := tangine.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	d, err := encodeWith(path, doc.LookupCodec)
	if err != nil {
		return err
	}
	return b.Set(ctx, "document", d)
}
