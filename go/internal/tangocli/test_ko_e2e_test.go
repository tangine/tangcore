//go:build !fakecodec

//ff:func feature=cli type=command control=sequence
//ff:what TestKoE2E — a KO surface with provides do is refused by encode; its judgment-only part encodes, checks and decodes back byte-identically
package tangocli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestKoE2E drives the full CLI pipeline over a Korean surface exactly as the
// plans/tango-ko §7 verify commands do, but in-process: registerCodecs wires the
// real KO codec. `encode test/order-saga-ko.md` must fail with the explicit
// provides-do error (the .geul stream has no slot for a provides do statement
// yet); its judgment-only part (judgmentOnlyFixture) then encodes to a .geul,
// `check` on it passes with no error, and mode-1 `decode` reproduces that
// source byte-for-byte. It is a default-build test — the `fakecodec` build
// leaves "ko" unregistered, so encode there would find no codec.
func TestKoE2E(t *testing.T) {
	registerCodecs()
	src := judgmentOnlyFixture(t, filepath.Join("..", "..", "test", "order-saga-ko.md"), "place order")
	in := filepath.Join(t.TempDir(), "order-saga-ko.md")
	if err := os.WriteFile(in, src, 0o644); err != nil {
		t.Fatalf("write fixture copy: %v", err)
	}
	out := filepath.Join(stubbedDir(t), "saga.geul")

	enc := NewEncodeCmd()
	if err := enc.Flags().Set("out", out); err != nil {
		t.Fatalf("Set(out): %v", err)
	}
	if err := runEncode(enc, []string{in}); err != nil {
		t.Fatalf("encode: %v", err)
	}

	chk := NewCheckMdCmd()
	var chkOut, chkErr bytes.Buffer
	chk.SetOut(&chkOut)
	chk.SetErr(&chkErr)
	if err := runCheck(chk, []string{out}); err != nil {
		t.Fatalf("check: %v", err)
	}

	dec := NewDecodeCmd()
	var decOut bytes.Buffer
	dec.SetOut(&decOut)
	if err := runDecode(dec, []string{out}); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !bytes.Equal(decOut.Bytes(), src) {
		t.Errorf("mode-1 decode is not byte-identical to the judgment-only KO source")
	}
}
