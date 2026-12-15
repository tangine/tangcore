//ff:func feature=check type=util control=sequence
//ff:what RenderDocument — recover authored bytes or render a selected target locale
package check

import (
	"fmt"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func RenderDocument(ctx toulmin.Context, b toulmin.Backing) error {
	registerCodecs()
	d, err := toulmin.Arg[*doc.Doc](ctx, b, "document")
	if err != nil {
		return err
	}
	locale, err := toulmin.OptArg[string](ctx, b, "locale")
	if err != nil {
		return err
	}
	if locale == "" {
		return b.Set(ctx, "text", doc.RenderVerbatim(d))
	}
	codec, ok := doc.LookupCodec(locale)
	if !ok {
		return fmt.Errorf("no codec registered for locale %q", locale)
	}
	text, err := doc.Render(d, codec)
	if err != nil {
		return err
	}
	return b.Set(ctx, "text", text)
}
