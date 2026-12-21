//ff:func feature=check type=util control=sequence
//ff:what SaveDocument — persist a checked document, defaulting to the source path with a .geul extension
package check

import (
	"github.com/tangine/tangcore/go/pkg/tangeul"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
	"github.com/tangine/tangine/go/pkg/tangine"
	"path/filepath"
	"strings"
)

func SaveDocument(ctx tangine.Context, b tangine.Backing) error {
	d, err := tangine.Arg[*doc.Doc](ctx, b, "document")
	if err != nil {
		return err
	}
	path, err := tangine.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	out, err := tangine.OptArg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	if out == "" {
		out = strings.TrimSuffix(path, filepath.Ext(path)) + ".geul"
	}
	if err := checkOutputNotDir(out); err != nil {
		return err
	}
	return tangeul.Save(d, out)
}
