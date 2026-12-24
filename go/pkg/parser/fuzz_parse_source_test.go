//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what FuzzParseSource — the EN parser never panics; it returns a Document or a located, coded diag.List
package parser

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// FuzzParseSource feeds arbitrary text to ParseSource, seeded with every
// testdata/*.md document. It must not panic, and an error must be a non-empty
// diag.List whose diagnostics are check-level TGP codes at a non-negative
// line. `go test` runs the seeds; `go test -fuzz FuzzParseSource` explores.
func FuzzParseSource(f *testing.F) {
	seeds, _ := filepath.Glob("testdata/*.md")
	for _, p := range seeds {
		b, err := os.ReadFile(p)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(b))
	}
	f.Fuzz(func(t *testing.T, src string) {
		doc, err := ParseSource(src, "f.md")
		if err == nil {
			if doc == nil {
				t.Fatal("nil document without an error")
			}
			return
		}
		var l diag.List
		if !errors.As(err, &l) || len(l) == 0 {
			t.Fatalf("error is not a non-empty diag.List: %T %v", err, err)
		}
		for _, d := range l {
			if d.Level != diagnostic.LevelCheck || len(d.Code) != 7 || d.Code[:3] != "TGP" || d.Pos.Line < 0 {
				t.Fatalf("bad diagnostic %#v", d)
			}
		}
	})
}
