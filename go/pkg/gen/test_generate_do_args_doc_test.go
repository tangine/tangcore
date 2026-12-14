//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestGenerateDoArgsDoc — gen hands a KO document's named arguments/outputs to the host as toulmin.InSpec/OutSpec
package gen

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateDoArgsDoc generates Go for codec/ko/testdata/do_args-ko.md, whose
// do statements carry named arguments (ctx paths, strings, numbers, kebab-case
// names) and outputs, and checks each becomes the expected toulmin.Backing
// literal in the generated call.
func TestGenerateDoArgsDoc(t *testing.T) {
	doc := loadExampleDoc(t, filepath.Join("..", "codec", "ko", "testdata", "do_args-ko.md"))
	src, err := Generate(doc)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for _, want := range []string{
		`calc.Sum(ctx, toulmin.Backing{toulmin.InSpec{Name: "list", Value: toulmin.CtxRef{Path: []string{"list"}}}, toulmin.InSpec{Name: "key", Value: "money"}, toulmin.OutSpec{Name: "total", Path: []string{"total"}}})`,
		`toulmin.InSpec{Name: "한도", Value: int64(100)}`,
		`log.Deny(ctx, toulmin.Backing{toulmin.InSpec{Name: "code", Value: int64(403)}, toulmin.InSpec{Name: "message", Value: "exam_close"}})`,
		`calc.FindByID(ctx, toulmin.Backing{toulmin.InSpec{Name: "session-id", Value: toulmin.CtxRef{Path: []string{"me", "sid"}}}, toulmin.OutSpec{Name: "token-hash", Path: []string{"sess"}}})`,
		`calc.Begin(ctx, nil)`,
		`toulmin.InSpec{Name: "rate", Value: float64(-1500)}, toulmin.InSpec{Name: "ratio", Value: float64(0.5)}, toulmin.InSpec{Name: "neg", Value: int64(-1)}, toulmin.InSpec{Name: "on", Value: true}, toulmin.InSpec{Name: "off", Value: false}, toulmin.InSpec{Name: "none", Value: nil}, toulmin.InSpec{Name: "note", Value: "a}, \"b\" 로 A"}, toulmin.InSpec{Name: "list", Value: []any{float64(1.5), nil, map[string]any{"ok": true}}}`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated source lacks %s", want)
		}
	}
}
