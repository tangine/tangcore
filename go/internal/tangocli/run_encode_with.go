//ff:func feature=cli type=command control=sequence
//ff:what runEncodeWith — runEncode with an injectable codec lookup: detect locale, encode, check references, verify tiling, save
package tangocli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/toulminhq/tangocore/go/pkg/tangeul"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

// runEncodeWith reads the .md surface at args[0], detects its authoring locale from
// the first section header, looks up that locale's codec through lookup, and encodes the source
// into a Doc. Every dangling reference (undeclared node, case or alias) is then
// reported at once with its .md line (validate.ValidateReferences) — the .geul
// stream cannot hold one and has no lines to report it with. The result's tiling
// is verified (the encoder-output gate, README §4)
// and the authoring locale is stamped on the Doc before it is saved as .geul.
// With no codec registered for the detected locale (EN/KO land in tango-en /
// tango-ko) it fails with "no codec registered for locale". The output path is
// args[0] with a .geul extension unless -o/--out overrides it.
func runEncodeWith(cmd *cobra.Command, args []string, lookup func(string) (doc.Codec, bool)) error {
	in := args[0]
	if filepath.Ext(in) != ".md" {
		return fmt.Errorf("encode expects a .md file, got %q", in)
	}
	src, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	locale, err := detectLocaleFile(in, src)
	if err != nil {
		return err
	}
	codec, ok := lookup(locale)
	if !ok {
		return fmt.Errorf("no codec registered for locale %q", locale)
	}
	d, err := codec.Encode(src, in)
	if err != nil {
		return err
	}
	if err := validate.ValidateReferences(d.AST); err != nil {
		return err
	}
	d.Locale = locale
	if err := doc.VerifyTiling(d); err != nil {
		return err
	}
	out, err := cmd.Flags().GetString("out")
	if err != nil {
		return err
	}
	if out == "" {
		out = strings.TrimSuffix(in, filepath.Ext(in)) + ".geul"
	}
	return tangeul.Save(d, out)
}
