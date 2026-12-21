//ff:func feature=check type=test control=sequence
//ff:what TestKoE2E — a KO surface with provides do is refused by encode; its judgment-only part encodes, checks and decodes back byte-identically
package check

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestKoE2E drives the full CLI pipeline over a Korean surface exactly as the
// plans/tangdown-ko §7 verify commands do, with the generated executable and the
// real KO codec. `encode test/order-saga-ko.md` must fail with the explicit
// provides-do error (the .geul stream has no slot for a provides do statement
// yet); its judgment-only part (judgmentOnlyFixture) then encodes to a .geul,
// `check` on it passes with no error, and mode-1 `decode` reproduces that
// source byte-for-byte.
func TestKoE2E(t *testing.T) {
	registerCodecs()
	src := judgmentOnlyFixture(t, filepath.Join("..", "..", "test", "order-saga-ko.md"), "place order")
	in := filepath.Join(t.TempDir(), "order-saga-ko.md")
	if err := os.WriteFile(in, src, 0o644); err != nil {
		t.Fatalf("write fixture copy: %v", err)
	}
	out := filepath.Join(stubbedDir(t), "saga.geul")

	assertExecute(t, []string{"encode", in, "-o", out}, 0, "", false)
	assertExecute(t, []string{"check", "md", out}, 0, "", false)
	var decOut, diag bytes.Buffer
	if code := runCLI(t, []string{"decode", out}, &decOut, &diag); code != 0 {
		t.Fatalf("decode: %s", diag.String())
	}
	if !bytes.Equal(decOut.Bytes(), src) {
		t.Errorf("mode-1 decode is not byte-identical to the judgment-only KO source")
	}
}
