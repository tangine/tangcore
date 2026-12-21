//ff:func feature=check type=test control=sequence
//ff:what TestCheckIgnore — tangdown check md <dir> skips what .tgignore leaves out (only the given dir's), checks a named file anyway, and gives TGV-039 for a See of an ignored package
package check

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// TestCheckIgnore uses writeCheckTree, whose billing/nested/refunds package
// repeats a rule and whose orders package declares a case twice (errors). A
// .tgignore of `nested/` and `/orders` in root leaves both out: check
// succeeds. The same file one level up (above the given dir) is not
// read: checking billing alone, with its own .tgignore empty, still fails.
// Naming the ignored document checks it regardless. Ignoring bank in
// writeGenTree, which shop sees from `../bank`, gives TGV-039 at order.md's
// See package path `../bank` (line 7, byte column 19).
func TestCheckIgnore(t *testing.T) {
	root := writeCheckTree(t)
	run := func(args ...string) (int, string) {
		var stdout, stderr bytes.Buffer
		code := runCLI(t, args, &stdout, &stderr)
		return code, stdout.String() + stderr.String()
	}
	if code, out := run("check", "md", root); code != 1 || !strings.Contains(out, "refunds") {
		t.Fatalf("without .tgignore: exit %d, %q; want the refunds error", code, out)
	}
	writeCheckFile(t, filepath.Join(root, ".tgignore"), "# drafts\nnested/\n/orders\n")
	if code, out := run("check", "md", root); code != 0 || !strings.Contains(out, "ok") {
		t.Errorf("nested/ ignored: exit %d, %q; want ok", code, out)
	}
	if code, _ := run("check", "md", filepath.Join(root, "billing")); code != 1 {
		t.Errorf("check billing: exit %d, want 1 (a parent's .tgignore is not read)", code)
	}
	if code, _ := run("check", "md", filepath.Join(root, "billing", "nested", "refunds", "r.md")); code != 1 {
		t.Errorf("check of the ignored file: exit %d, want 1 (a named file is checked anyway)", code)
	}
	genGoEnv(t)
	tree := writeGenTree(t, true)
	writeCheckFile(t, filepath.Join(tree, ".tgignore"), "/bank\n")
	want := filepath.Join(tree, "shop", "order.md") + ":7:19: TGV-039 error: see \"bank\" names TANGDOWN package " + filepath.Join(tree, "bank")
	if code, out := run("check", "md", tree); code != 1 || !strings.Contains(out, want) {
		t.Errorf("see of an ignored package: exit %d, %q; want %q", code, out, want)
	}
}
