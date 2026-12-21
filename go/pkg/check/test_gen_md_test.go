//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestGenMD — gen --target go on a .md file generates the package of its directory into -o
package check

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestGenMD runs `tangdown gen shop/order.md --target go -o <out>` on
// writeGenTree's module: the whole package shop (the document's directory)
// is generated straight into out — order.go, payment.go and tangdown_helpers.go
// — and package bank, only referenced, is not.
func TestGenMD(t *testing.T) {
	genGoEnv(t)
	root := writeGenTree(t, true)
	out := filepath.Join(t.TempDir(), "gen")
	var stdout, stderr bytes.Buffer
	if code := runCLI(t, []string{"gen", filepath.Join(root, "shop", "order.md"), "--target", "go", "-o", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("gen: exit %d: %s", code, stderr.String())
	}
	for _, name := range []string{"order.go", "payment.go", "tangdown_helpers.go"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "account.go")); err == nil {
		t.Error("account.go generated, want only the package of the .md")
	}
}
