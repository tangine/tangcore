//ff:func feature=check type=util control=sequence
//ff:what encodeWith — find the locale codec and validate the resulting document before storage
package check

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

func encodeWith(in string, lookup func(string) (doc.Codec, bool)) (*doc.Doc, error) {
	if filepath.Ext(in) != ".md" {
		return nil, fmt.Errorf("encode expects a .md file, got %q", in)
	}
	src, err := os.ReadFile(in)
	if err != nil {
		return nil, err
	}
	locale, err := detectLocaleFile(in, src)
	if err != nil {
		return nil, err
	}
	codec, ok := lookup(locale)
	if !ok {
		return nil, fmt.Errorf("no codec registered for locale %q", locale)
	}
	d, err := codec.Encode(src, in)
	if err != nil {
		return nil, err
	}
	if err := validate.ValidateReferences(d.AST); err != nil {
		return nil, err
	}
	d.Locale = locale
	if err := doc.VerifyTiling(d); err != nil {
		return nil, err
	}
	return d, nil
}
