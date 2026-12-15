//ff:func feature=tango type=util control=selection
//ff:what roundTripCodec — encode src with the en/ko codec, Save→Load, and return both ASTs
package tangeul

import (
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/codec/en"
	"github.com/toulminhq/tangocore/go/pkg/codec/ko"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// roundTripCodec encodes src with the codec for locale ("en" or "ko"), saves the
// Doc as .geul, loads it back and returns the encoder's AST (the parser AST)
// and the loaded AST with Path aligned, so the caller compares them with
// EqualIgnoringLine. Any encode, save or load failure fails the test.
func roundTripCodec(t *testing.T, locale, src string) (want, got *ast.Document) {
	t.Helper()
	var d *doc.Doc
	var err error
	switch locale {
	case "ko":
		d, err = ko.KoCodec{}.Encode([]byte(src), "x.md")
	default:
		d, err = en.ENCodec{}.Encode([]byte(src), "x.md")
	}
	if err != nil {
		t.Fatalf("encode(%s): %v", locale, err)
	}
	out := filepath.Join(t.TempDir(), "x.geul")
	if err := Save(d, out); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := Load(out)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	loaded.AST.Path = d.AST.Path
	return d.AST, loaded.AST
}
