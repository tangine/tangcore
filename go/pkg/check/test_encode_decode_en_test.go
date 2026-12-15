//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestEncodeDecodeEN — CLI e2e: a .md with provides do is refused by encode; its judgment-only part runs encode/check/effects/gen and decodes back byte-identically
package check

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestEncodeDecodeEN is the Phase 004 L5 end-to-end: it drives the real CLI
// (which registers the en codec) over `encode` -> `check` -> `effects`
// -> `gen` -> `decode` for English fixtures and asserts the decoded mode-1 output
// is byte-identical to the encoded .md. Reaching a codec at all proves the
// registration + locale-detection wiring (README §1). A provides do statement
// has no slot in the .geul stream yet, so each fixture as written must be
// refused by encode with that explicit error; the pipeline then runs on its
// judgment-only part (judgmentOnlyFixture: provides do statements dropped,
// requires kept). Each subcommand is run on a fresh root command; `effects`
// uses the fixture's own first endpoint.
func TestEncodeDecodeEN(t *testing.T) {
	run := func(t *testing.T, args ...string) string {
		t.Helper()
		var out bytes.Buffer
		var cliErr bytes.Buffer
		if code := runCLI(t, args, &out, &cliErr); code != 0 {
			t.Fatalf("exit %d: %s", code, cliErr.String())
		}
		return out.String()
	}

	fixtures := []struct{ path, endpoint string }{
		{filepath.Join("..", "..", "pkg", "parser", "testdata", "transfer.md"), "transfer"},
		{filepath.Join("..", "..", "test", "order-saga.md"), "place order"},
	}

	for _, f := range fixtures {
		src := judgmentOnlyFixture(t, f.path, f.endpoint)
		md := filepath.Join(t.TempDir(), "doc.md")
		if err := os.WriteFile(md, src, 0o644); err != nil {
			t.Fatalf("write %s: %v", md, err)
		}
		tangeulPath := filepath.Join(stubbedDir(t), "doc.geul")

		run(t, "encode", md, "-o", tangeulPath)
		if _, err := os.Stat(tangeulPath); err != nil {
			t.Fatalf("%s: encode produced no .geul: %v", f.path, err)
		}
		run(t, "check", "md", tangeulPath)
		run(t, "effects", tangeulPath, f.endpoint)
		run(t, "gen", tangeulPath, "--target", "go")

		decoded := run(t, "decode", tangeulPath)
		if !bytes.Equal([]byte(decoded), src) {
			t.Errorf("%s: decode output is not byte-identical to the judgment-only .md", f.path)
		}
	}
}
