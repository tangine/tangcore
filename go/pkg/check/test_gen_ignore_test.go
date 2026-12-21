//ff:func feature=check type=test control=sequence
//ff:what TestGenIgnore — tangdown gen <dir> generates no package .tgignore leaves out, and refuses when a kept package sees one
package check

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenIgnore adds to writeGenTree a drafts package holding an error and a
// .tgignore of `drafts`: gen succeeds and writes shop and bank but no drafts
// folder. Ignoring bank instead, which shop sees, makes gen fail with TGV-039
// and write nothing.
func TestGenIgnore(t *testing.T) {
	genGoEnv(t)
	root := writeGenTree(t, true)
	writeCheckFile(t, filepath.Join(root, "drafts", "d.md"), "# 초안\n\n## tangdown:주제\n- 이 문서는 `drafts` 의 `d` 이다\n\n## tangdown:사안\n- `x` 의 경우에\n  1. `a` 는 일반 규칙이다\n  2. `a` 는 일반 규칙이다\n")
	writeCheckFile(t, filepath.Join(root, ".tgignore"), "drafts\n")
	out := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := runCLI(t, []string{"gen", root, "--target", "go", "-o", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("gen: exit %d: %s", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(out, "shop", "order.go")); err != nil {
		t.Errorf("shop/order.go: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "drafts")); !os.IsNotExist(err) {
		t.Errorf("drafts generated (%v), want it left out", err)
	}
	writeCheckFile(t, filepath.Join(root, ".tgignore"), "drafts\nbank/\n")
	out2 := filepath.Join(t.TempDir(), "out")
	stderr.Reset()
	if code := runCLI(t, []string{"gen", root, "--target", "go", "-o", out2}, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "TGV-039") {
		t.Errorf("bank ignored: exit %d, %q; want TGV-039", code, stderr.String())
	}
	if _, err := os.Stat(out2); !os.IsNotExist(err) {
		t.Errorf("output written (%v), want nothing", err)
	}
}
