//ff:func feature=tangdown type=util control=sequence
//ff:what TestSaveDuplicateRef — a Doc with two statements for one AST element is refused, no file written
package tangeul

import (
	"os"
	"path/filepath"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestSaveDuplicateRef: two Subject statement blocks (as a repeated Subject
// line produced) used to write a .geul whose Edge Id repeats and cannot load;
// Save must refuse instead and leave no file.
func TestSaveDuplicateRef(t *testing.T) {
	src := []byte("- a\n- b\n")
	subj := doc.StmtRef{Sec: tangine.SectionSubject}
	d := &doc.Doc{
		AST:    &ast.Document{Package: "p", Subject: "x"},
		Source: src,
		Blocks: []doc.Block{{Kind: doc.StmtBlock, Span: doc.Span{Off: 0, Len: 4}, Ref: subj}, {Kind: doc.StmtBlock, Span: doc.Span{Off: 4, Len: 4}, Ref: subj}},
	}
	out := filepath.Join(t.TempDir(), "dup.geul")
	if err := Save(d, out); err == nil {
		t.Fatal("Save accepted two statements for one AST element")
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("a file was written: %v", err)
	}
}
