//ff:func feature=tango type=parser control=sequence
//ff:what TestEncodeRulesKo — a 규칙 doc (host declarations with 기준·근거 clauses) tiles and matches its EN counterpart's AST
package ko

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/parser"
	"github.com/toulminhq/tangocore/go/pkg/tangeul"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// TestEncodeRulesKo exercises the tango:규칙 section (absent from the three example
// fixtures): host rule declarations with a 기준 clause and a 근거 clause. It checks
// byte-faithful tiling and that the KO-encoded AST matches the EN counterpart's
// parse (Line ignored, Path aligned).
func TestEncodeRulesKo(t *testing.T) {
	koPath := filepath.Join("testdata", "rules-ko.md")
	src, err := os.ReadFile(koPath)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	d, err := KoCodec{}.Encode(src, koPath)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if err := doc.VerifyTiling(d); err != nil {
		t.Fatalf("VerifyTiling: %v", err)
	}
	if !bytes.Equal(doc.RenderVerbatim(d), src) {
		t.Error("RenderVerbatim is not byte-identical to source")
	}
	if len(d.AST.Rules) != 2 {
		t.Fatalf("Rules = %d, want 2", len(d.AST.Rules))
	}
	enSrc, err := os.ReadFile(filepath.Join("testdata", "rules-en.md"))
	if err != nil {
		t.Fatalf("read EN: %v", err)
	}
	enAST, err := parser.ParseSource(string(enSrc), koPath)
	if err != nil {
		t.Fatalf("parse EN counterpart: %v", err)
	}
	if !tangeul.EqualIgnoringLine(d.AST, enAST) {
		t.Error("KO-encoded AST differs from EN parse")
	}
}
