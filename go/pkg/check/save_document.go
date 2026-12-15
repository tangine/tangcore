//ff:func feature=check type=util control=sequence
//ff:what SaveDocument — persist a checked document, defaulting to the source path with a .geul extension
package check

import (
	"github.com/toulminhq/tangocore/go/pkg/tangeul"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
	"path/filepath"
	"strings"
)

func SaveDocument(ctx toulmin.Context, b toulmin.Backing) error {
	d, err := toulmin.Arg[*doc.Doc](ctx, b, "document")
	if err != nil {
		return err
	}
	path, err := toulmin.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	out, err := toulmin.OptArg[string](ctx, b, "out")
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
