//ff:func feature=check type=util control=iteration dimension=1
//ff:what WriteTranslation — write a single document to stdout or exclusively create the output files
package check

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func WriteTranslation(ctx toulmin.Context, b toulmin.Backing) error {
	files, err := toulmin.Arg[map[string][]byte](ctx, b, "files")
	if err != nil {
		return err
	}
	out, err := toulmin.OptArg[string](ctx, b, "out")
	if err != nil {
		return err
	}
	if text, single := files[""]; single {
		if out == "" {
			_, err = os.Stdout.Write(text)
			return err
		}
		return writeNewTranslation(out, text)
	}
	if out == "" || len(files) == 0 {
		return fmt.Errorf("missing translation output")
	}
	for name := range files {
		if !filepath.IsLocal(name) {
			return fmt.Errorf("invalid relative path %q", name)
		}
	}
	out = filepath.Clean(out)
	if err = os.MkdirAll(filepath.Dir(out), 0755); err != nil {
		return err
	}
	if err = os.Mkdir(out, 0755); err != nil {
		return err
	}
	for name, text := range files {
		if err = writeNewTranslation(filepath.Join(out, name), text); err != nil {
			return err
		}
	}
	return nil
}
