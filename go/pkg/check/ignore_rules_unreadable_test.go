//ff:func feature=check type=test control=sequence
//ff:what TestIgnoreRulesUnreadable — a .tgignore that is absent or cannot be read ignores nothing
package check

import (
	"os"
	"path/filepath"
	"testing"
)

// TestIgnoreRulesUnreadable checks a root without .tgignore, then one where
// .tgignore is a directory: reading it fails and nothing is ignored.
func TestIgnoreRulesUnreadable(t *testing.T) {
	root := t.TempDir()
	if ignoreRules(root).Match("drafts", true) {
		t.Error("absent .tgignore: drafts is ignored")
	}
	if err := os.Mkdir(filepath.Join(root, ignoreFileName), 0o755); err != nil {
		t.Fatal(err)
	}
	if ignoreRules(root).Match("drafts", true) {
		t.Error("unreadable .tgignore: drafts is ignored")
	}
}
