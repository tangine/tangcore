//ff:func feature=cli type=command control=sequence
//ff:what TestRunEncodeReferences — encode reports every undeclared reference with its .md line before writing any .geul
package tangocli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunEncodeReferences pins B9: references the .geul stream cannot write
// (an undeclared don't node, checking case, and a provides do's package alias)
// are reported by encode all at once, each as "<file>.md:<line>: ...", instead
// of the stream's first-only, location-less error; no .geul is written. Cycles
// (here a checking cycle) stay a check-stage error.
func TestRunEncodeReferences(t *testing.T) {
	registerCodecs()
	dir := t.TempDir()
	p := filepath.Join(dir, "refs.md")
	src := "## tango:Subject\n- this document is `x` of `p`\n\n" +
		"## tango:Cases\n- in case of `c`\n  1. `a` is a general rule\n" +
		"  2. don't `a` when `ghost`\n  3. `b` is a general rule checking `nowhere`\n\n" +
		"## tango:Provides\n- provides `p`\n  1. do `q`.`act` when `c`\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	err := runEncode(NewEncodeCmd(), []string{p})
	want := p + ":7: case \"c\": don't attacker \"ghost\" is not a registered node"
	if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "refs.md:8: ") || !strings.Contains(err.Error(), "refs.md:12: ") {
		t.Fatalf("err = %v, want every reference error with its .md line (e.g. %q)", err, want)
	}
	if _, serr := os.Stat(filepath.Join(dir, "refs.geul")); !os.IsNotExist(serr) {
		t.Fatalf("no .geul may be written: %v", serr)
	}
	cyc := filepath.Join(dir, "cyc.md")
	cycSrc := "## tango:Subject\n- this document is `x` of `p`\n\n## tango:Cases\n" +
		"- in case of `c1`\n  1. `a` is a general rule checking `c2`\n" +
		"- in case of `c2`\n  1. `a` is a general rule checking `c1`\n"
	if err := os.WriteFile(cyc, []byte(cycSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runEncode(NewEncodeCmd(), []string{cyc}); err != nil {
		t.Fatalf("a checking cycle is a check-stage error, encode must pass: %v", err)
	}
}
