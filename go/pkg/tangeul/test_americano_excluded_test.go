//ff:func feature=tangdown type=util control=sequence
//ff:what TestAmericanoExcluded — pin the reason americano has no step-1 golden (provides do statements)
package tangeul

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/parser"
)

// TestAmericanoExcluded pins the documented step-1 exclusion: americano.md does
// its work in provides do statements (one of them on the alias `log`, which has
// no matching `see`), and the stream Writer has no TOULMIN slot for a provides do
// statement, so its Save fails. americano therefore has no golden and stays out
// of the parity set. The failure is the stream Writer's, not the tiling's:
// assembleAmericanoDoc lays a valid, fully tiled Doc, and Save fails only when it
// reaches the endpoint's first do statement.
func TestAmericanoExcluded(t *testing.T) {
	a, err := parser.Parse(filepath.Join("..", "parser", "testdata", "americano.md"))
	if err != nil {
		t.Fatalf("parse americano: %v", err)
	}
	d := assembleAmericanoDoc(a)
	err = Save(d, filepath.Join(t.TempDir(), "americano.geul"))
	if err == nil {
		t.Fatal("americano Save unexpectedly succeeded; the provides-do exclusion no longer holds")
	}
	if !strings.Contains(err.Error(), `provides "make coffee": a do statement cannot be encoded`) {
		t.Fatalf("americano Save failed for an unexpected reason: %v", err)
	}
}
