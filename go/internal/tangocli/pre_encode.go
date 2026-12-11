//ff:func feature=cli type=command control=sequence
//ff:what preEncode — encode pre-checks: locate locale-detection errors in the input file and reject a directory output path
package tangocli

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// preEncode runs before runEncode. For a .md input it reads the file and runs
// locale detection with the real file name, so a missing/malformed/unknown
// `## tango:` header is reported as `file.md:N: …`; it then resolves the output
// path (-o/--out, or the input with a .geul extension) and rejects one that is
// an existing directory with a clear message — the store would otherwise fail
// with an opaque temp-file rename error. A non-.md input is left to runEncode,
// which owns that diagnostic.
func preEncode(cmd *cobra.Command, args []string) error {
	in := args[0]
	if filepath.Ext(in) != ".md" {
		return nil
	}
	src, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	if _, err := detectLocaleFile(in, src); err != nil {
		return err
	}
	out, err := cmd.Flags().GetString("out")
	if err != nil {
		return err
	}
	if out == "" {
		out = strings.TrimSuffix(in, filepath.Ext(in)) + ".geul"
	}
	return checkOutputNotDir(out)
}
