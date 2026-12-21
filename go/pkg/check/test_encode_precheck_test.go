//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestEncodePrecheck — encode reports a directory -o and header/locale problems with clear, file-located messages
package check

import (
	"os"
	"path/filepath"
	"testing"
)

// TestEncodePrecheck drives `tangdown encode` through Execute: an -o (or default
// output) path that is a directory fails with a "is a directory" message instead
// of the store's opaque rename error, and a locale-detection failure is located
// with the real input file name and line.
func TestEncodePrecheck(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "doc.md")
	src, err := os.ReadFile(filepath.Join("..", "..", "pkg", "parser", "testdata", "transfer.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(md, src, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "doc.geul"), 0o755); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(dir, "bad.md")
	if err := os.WriteFile(bad, []byte("intro\n\n### tangdown:Subject\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []string
		msg  string
	}{
		{"-o is a directory", []string{"encode", md, "-o", dir}, "output path " + dir + " is a directory"},
		{"default output is a directory", []string{"encode", md}, "is a directory"},
		{"malformed header located", []string{"encode", bad, "-o", filepath.Join(dir, "x.geul")}, bad + ":3: malformed tangdown section header"},
		{"missing input", []string{"encode", filepath.Join(dir, "none.md")}, "no such file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assertExecute(t, tt.args, 1, tt.msg, false) })
	}
}
