//ff:func feature=tangdown type=util control=sequence
//ff:what TestParse_Escape — \# and \! escapes, trailing spaces, CRLF, blank-only lines
package tgignore

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParse_Escape(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".tgignore")
	content := "# comment\r\n\\#hash.go\r\n\\!bang.go\n!keep.go\n   \nend\\ \ntrail   \n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Parse(path)
	want := []string{`\#hash.go`, `\!bang.go`, "!keep.go", `end\ `, "trail"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Parse = %q, want %q", got, want)
	}
	expectIgnored(t, []ignoreCase{
		{got, "#hash.go", false, true},
		{got, "!bang.go", false, true},
		{got, "bang.go", false, false},
		{got, "end ", false, true},
		{got, "end", false, false},
		{got, "trail", false, true},
	})
}
