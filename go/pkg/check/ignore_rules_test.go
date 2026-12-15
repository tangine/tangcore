//ff:func feature=check type=test control=sequence
//ff:what TestIgnoreRules — ignoreRules compiles the root's .tgignore
package check

import (
	"path/filepath"
	"testing"
)

// TestIgnoreRules writes a .tgignore of `drafts/` and checks the rules leave
// drafts out and keep orders.
func TestIgnoreRules(t *testing.T) {
	root := t.TempDir()
	writeCheckFile(t, filepath.Join(root, ".tgignore"), "drafts/\n")
	rules := ignoreRules(root)
	if !rules.Ignored("drafts", true) || rules.Ignored("orders", true) {
		t.Errorf("ignoreRules = %v; want drafts ignored, orders kept", rules)
	}
}
