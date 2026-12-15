//ff:func feature=cli type=command control=sequence
//ff:what TestRunEncodeWith — every runEncodeWith branch in the default build via an injected codec lookup
package tangocli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/toulminhq/tangocore/go/pkg/tangeul"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// TestRunEncodeWith drives each runEncodeWith branch: bad extension, read
// error, undetectable locale, no codec for the locale, Encode error, dangling
// references (reported with .md lines, no .geul written), broken tiling, the
// missing out flag, and success with the default and an explicit -o path.
func TestRunEncodeWith(t *testing.T) {
	registerCodecs()
	en, _ := doc.LookupCodec("en")
	stub := &stubEncodeCodec{inner: en}
	lookup := func(string) (doc.Codec, bool) { return stub, true }
	none := func(string) (doc.Codec, bool) { return nil, false }
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	valid := write("ok.md", "## tango:Subject\n- this document is `x` of `p`\n\n## tango:Cases\n- in case of `c`\n  1. `a` is a general rule\n")
	dangling := write("refs.md", "## tango:Subject\n- this document is `x` of `p`\n\n## tango:Cases\n- in case of `c`\n  1. `a` is a general rule\n  2. don't `a` when `ghost`\n  3. `b` is a general rule checking `nope`\n")
	check := func(name string, err error, want string) {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", name, err, want)
		}
	}
	check("ext", runEncodeWith(NewEncodeCmd(), []string{"x.geul"}, lookup), "expects a .md file")
	check("read", runEncodeWith(NewEncodeCmd(), []string{filepath.Join(dir, "missing.md")}, lookup), "missing.md")
	check("locale", runEncodeWith(NewEncodeCmd(), []string{write("plain.md", "no header\n")}, lookup), "cannot determine locale")
	check("no codec", runEncodeWith(NewEncodeCmd(), []string{valid}, none), "no codec registered for locale \"en\"")
	stub.err = errors.New("forced encode failure")
	check("encode", runEncodeWith(NewEncodeCmd(), []string{valid}, lookup), "forced encode failure")
	stub.err = nil
	err := runEncodeWith(NewEncodeCmd(), []string{dangling}, lookup)
	check("references", err, dangling+":7: case \"c\": don't attacker \"ghost\" is not a registered node\n"+dangling+":8: case \"c\": node \"b\" checking target case \"nope\" does not exist")
	if _, serr := os.Stat(filepath.Join(dir, "refs.geul")); !os.IsNotExist(serr) {
		t.Errorf("references: a .geul was written: %v", serr)
	}
	stub.badTiling = true
	check("tiling", runEncodeWith(NewEncodeCmd(), []string{valid}, lookup), "tiling")
	stub.badTiling = false
	check("out flag", runEncodeWith(&cobra.Command{}, []string{valid}, lookup), "out")
	if err := runEncodeWith(NewEncodeCmd(), []string{valid}, lookup); err != nil {
		t.Fatalf("default path: %v", err)
	}
	if _, err := tangeul.Load(filepath.Join(dir, "ok.geul")); err != nil {
		t.Fatalf("default path load: %v", err)
	}
	cmd := NewEncodeCmd()
	explicit := filepath.Join(dir, "sub.geul")
	if err := cmd.Flags().Set("out", explicit); err != nil {
		t.Fatal(err)
	}
	if err := runEncodeWith(cmd, []string{valid}, lookup); err != nil {
		t.Fatalf("explicit path: %v", err)
	}
	if _, err := os.Stat(explicit); err != nil {
		t.Fatalf("explicit path: %v", err)
	}
}
