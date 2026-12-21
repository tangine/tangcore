//ff:func feature=check type=util control=iteration dimension=1
//ff:what TranslateTree — validate the whole input before writing anything
package check

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TranslateTree(ctx toulmin.Context, b toulmin.Backing) error {
	path, err := toulmin.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	to, err := toulmin.Arg[string](ctx, b, "to")
	if err != nil {
		return err
	}
	out, err := toulmin.OptArg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	if err = translationDestination(path, out); err != nil {
		return err
	}
	files := make(map[string][]byte)
	err = filepath.WalkDir(path, func(file string, ent os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ent.IsDir() || !strings.EqualFold(filepath.Ext(file), ".md") {
			return nil
		}
		if !ent.Type().IsRegular() {
			return fmt.Errorf("%s: expected a regular file", file)
		}
		name, err := filepath.Rel(path, file)
		if err != nil {
			return err
		}
		src, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		text, err := translateMarkdown(file, src, to)
		if err != nil {
			return err
		}
		files[name] = text
		return nil
	})
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("%s: no Markdown files", path)
	}
	return b.Set(ctx, "files", files)
}
