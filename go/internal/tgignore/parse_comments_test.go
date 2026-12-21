//ff:func feature=tangdown type=util control=sequence
//ff:what TestParse_Comments — comments and blank lines are dropped
package tgignore

import (
	"os"
	"testing"
)

func TestParse_Comments(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/.tgignore"
	if err := os.WriteFile(path, []byte("# comment\n\nvendor/\n*.tmp\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	patterns := Parse(path)
	if len(patterns) != 2 {
		t.Fatalf("len = %d, want 2", len(patterns))
	}
	if patterns[0] != "vendor/" || patterns[1] != "*.tmp" {
		t.Errorf("patterns = %v, want [vendor/ *.tmp]", patterns)
	}
}
