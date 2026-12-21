//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestGenerateDoArgsDoc — gen hands a KO document's named arguments/outputs to the host as tangine.InSpec/OutSpec
package gen

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateDoArgsDoc generates Go for codec/ko/testdata/do_args-ko.md, whose
// do statements carry named arguments (ctx paths, strings, numbers, kebab-case
// names) and outputs, and checks each becomes the expected tangine.Backing
// literal in the generated call.
func TestGenerateDoArgsDoc(t *testing.T) {
	doc := loadExampleDoc(t, filepath.Join("..", "codec", "ko", "testdata", "do_args-ko.md"))
	src, err := Generate(doc)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for _, want := range []string{
		`calc.Sum(ctx, tangine.Backing{tangine.InSpec{Name: "list", Value: tangine.CtxRef{Path: []string{"list"}}}, tangine.InSpec{Name: "key", Value: "money"}, tangine.OutSpec{Name: "total", Path: []string{"total"}}})`,
		`tangine.InSpec{Name: "한도", Value: int64(100)}`,
		`log.Deny(ctx, tangine.Backing{tangine.InSpec{Name: "code", Value: int64(403)}, tangine.InSpec{Name: "message", Value: "exam_close"}})`,
		`calc.FindByID(ctx, tangine.Backing{tangine.InSpec{Name: "session-id", Value: tangine.CtxRef{Path: []string{"me", "sid"}}}, tangine.OutSpec{Name: "token-hash", Path: []string{"sess"}}})`,
		`calc.Begin(ctx, nil)`,
		`tangine.InSpec{Name: "rate", Value: float64(-1500)}, tangine.InSpec{Name: "ratio", Value: float64(0.5)}, tangine.InSpec{Name: "neg", Value: int64(-1)}, tangine.InSpec{Name: "on", Value: true}, tangine.InSpec{Name: "off", Value: false}, tangine.InSpec{Name: "none", Value: nil}, tangine.InSpec{Name: "note", Value: "a}, \"b\" 로 A"}, tangine.InSpec{Name: "list", Value: []any{float64(1.5), nil, map[string]any{"ok": true}}}`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated source lacks %s", want)
		}
	}
}
