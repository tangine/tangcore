//ff:func feature=cli type=command control=sequence
//ff:what TestGenReadsJSONList — `tango gen` materializes a `reads `JSON list` from` definition via the CLI's built-in loader
package tangocli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenReadsJSONList encodes a document whose Definitions read a JSON
// string-list file and runs `tango gen` on it: the CLI's default loader
// registry must resolve `JSON list` (relative to the document) and embed the
// file's values, where gen used to fail with "loader registry is required".
func TestGenReadsJSONList(t *testing.T) {
	dir := t.TempDir()
	src := "## tango:Subject\n- this document is `reads` of `p`\n\n" +
		"## tango:Definitions\n- `blacklist domains` reads `JSON list` from \"./blacklist.json\"\n\n" +
		"## tango:Rules\n- `black` uses `isBlack` with `blacklist domains`\n\n" +
		"## tango:Cases\n- in case of `screen`\n  1. `black` is a general rule\n"
	md := filepath.Join(dir, "reads.md")
	if err := os.WriteFile(md, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "blacklist.json"), []byte(`["spam.example", "junk.example"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	geul := filepath.Join(dir, "reads.geul")
	var out, errOut bytes.Buffer
	if code := Execute([]string{"encode", md, "-o", geul}, &out, &errOut); code != 0 {
		t.Fatalf("encode exit %d: %s", code, errOut.String())
	}
	out.Reset()
	if code := Execute([]string{"gen", geul, "--target", "go"}, &out, &errOut); code != 0 {
		t.Fatalf("gen exit %d: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `"spam.example", "junk.example"`) {
		t.Errorf("generated source does not embed the loaded list:\n%s", out.String())
	}
}
