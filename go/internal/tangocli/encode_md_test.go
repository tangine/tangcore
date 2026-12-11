//ff:func feature=cli type=command control=sequence
//ff:what encodeMD — write an EN .md into dir and encode it to the .geul next to it, failing the test on error
package tangocli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// encodeMD writes src as <dir>/<name>.md, encodes it with the real EN codec
// (registerCodecs) to <dir>/<name>.geul and returns that .geul path.
func encodeMD(t *testing.T, dir, name, src string) string {
	t.Helper()
	registerCodecs()
	p := filepath.Join(dir, name+".md")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runEncode(NewEncodeCmd(), []string{p}); err != nil {
		t.Fatalf("encode %s: %v", p, err)
	}
	return strings.TrimSuffix(p, ".md") + ".geul"
}
