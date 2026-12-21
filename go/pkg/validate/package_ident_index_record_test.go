//ff:func feature=tangdown type=validator control=sequence
//ff:what TestPackageIdentIndexRecord — declarations not reserved and imports are recorded, the first holder of an identifier kept
package validate

import "testing"

func TestPackageIdentIndexRecord(t *testing.T) {
	x := newPackageIdentIndex()
	x.record("a.md", map[string]bool{"nil": true},
		[]goIdentEntry{{Ident: "Pay", Owner: `endpoint "pay"`}, {Ident: "nil", Owner: `rule "nil"`}},
		[]goIdentEntry{{Ident: "fmt", Owner: `import "fmt"`}})
	x.record("b.md", nil,
		[]goIdentEntry{{Ident: "Pay", Owner: `endpoint "Pay"`}},
		[]goIdentEntry{{Ident: "fmt", Owner: `import "fmt"`}})
	if got := x.decls["Pay"]; got.Path != "a.md" || got.Entry.Owner != `endpoint "pay"` {
		t.Errorf("Pay = %+v, want a.md's", got)
	}
	if _, held := x.decls["nil"]; held {
		t.Error("a declaration reserved in its own document must not be recorded")
	}
	if got := x.imports["fmt"]; got.Path != "a.md" {
		t.Errorf("fmt = %+v, want a.md's", got)
	}
}
