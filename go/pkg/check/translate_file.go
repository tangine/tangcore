//ff:func feature=check type=util control=sequence
//ff:what TranslateFile — read and translate one Markdown file
package check

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func TranslateFile(ctx toulmin.Context, b toulmin.Backing) error {
	path, err := toulmin.Arg[string](ctx, b, "path")
	if err != nil {
		return err
	}
	to, err := toulmin.Arg[string](ctx, b, "to")
	if err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Ext(path), ".md") {
		return fmt.Errorf("translate expects Markdown, got %q", path)
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s: expected a regular file", path)
	}
	source, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	text, err := translateMarkdown(path, source, to)
	if err != nil {
		return err
	}
	return b.Set(ctx, "files", map[string][]byte{"": text})
}
