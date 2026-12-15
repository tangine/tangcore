//ff:func feature=cli type=command control=sequence
//ff:what assertToolchainEquiv — one fixture's judgment-only gen/effects output must match across the direct-parse and .geul paths
package tangocli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/en"
	"github.com/toulminhq/tangocore/go/pkg/effects"
	"github.com/toulminhq/tangocore/go/pkg/gen"
	"github.com/toulminhq/tangocore/go/pkg/parser"
	"github.com/toulminhq/tangocore/go/pkg/tangeul"
)

// assertToolchainEquiv takes the judgment-only part (judgmentOnlySource) of the
// parser-testdata fixture named `name` — a provides do statement has no .geul
// slot yet — parses it directly (astA), then encodes+saves+loads it into astB
// via the codec and stream, both placed in one stubbed directory (stubbedDir:
// the same module, so their logical See paths resolve alike), and
// asserts gen.Generate and effects.Closure for the fixture's single endpoint agree
// across the two paths — the .geul path must reproduce the old text-direct
// output byte-for-byte.
func assertToolchainEquiv(t *testing.T, name, endpoint string) {
	t.Helper()
	p := filepath.Join("..", "..", "pkg", "parser", "testdata", name)
	src, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("%s: read: %v", name, err)
	}
	src = judgmentOnlySource(src)
	dir := stubbedDir(t)
	astA, err := parser.ParseSource(string(src), filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("%s: direct parse: %v", name, err)
	}
	d, err := en.ENCodec{}.Encode(src, p)
	if err != nil {
		t.Fatalf("%s: Encode: %v", name, err)
	}
	out := filepath.Join(dir, "equiv.geul")
	if err := tangeul.Save(d, out); err != nil {
		t.Fatalf("%s: Save: %v", name, err)
	}
	loaded, err := tangeul.Load(out)
	if err != nil {
		t.Fatalf("%s: Load: %v", name, err)
	}
	astB := loaded.AST
	genA, err := gen.Generate(astA)
	if err != nil {
		t.Fatalf("%s: gen (direct): %v", name, err)
	}
	genB, err := gen.Generate(astB)
	if err != nil {
		t.Fatalf("%s: gen (.geul): %v", name, err)
	}
	if genA != genB {
		t.Errorf("%s: gen output differs between direct parse and .geul path", name)
	}
	eA, err := effects.Closure(astA, endpoint)
	if err != nil {
		t.Fatalf("%s: effects (direct): %v", name, err)
	}
	eB, err := effects.Closure(astB, endpoint)
	if err != nil {
		t.Fatalf("%s: effects (.geul): %v", name, err)
	}
	if formatEffects(eA) != formatEffects(eB) {
		t.Errorf("%s: effects for %q differ between direct parse and .geul path", name, endpoint)
	}
}
