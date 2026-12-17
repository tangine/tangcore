//ff:func feature=tango type=codegen control=sequence
//ff:what TestGenerateHostRuleBinding — a bare case binding inherits host function (registered directly, no memo wrapper) and With from Rules
package gen

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/parser"
	"github.com/toulminhq/tangocore/go/pkg/validate"
)

func TestGenerateHostRuleBinding(t *testing.T) {
	src := "## tango:Subject\n- this document is `gate` of `gate`\n\n" +
		"## tango:See\n- see `ratchet` from `example/ratchet`\n\n" +
		"## tango:Definitions\n- `max attempts` means 3 as `ratchet`.`NewMaxAttempts`\n\n" +
		"## tango:Rules\n- `tries exhausted` uses `ratchet`.`triesExhausted` with `max attempts`\n\n" +
		"## tango:Cases\n- in case of `gate`\n  1. `tries exhausted` is a counter rule, level fail\n  2. `eligible` is a general rule\n  3. don't `eligible` when `tries exhausted`\n"
	dir := t.TempDir()
	writeFuncsStubs(t, dir, map[string][]string{"example/ratchet": {"triesExhausted"}})
	doc, err := parser.ParseSource(src, filepath.Join(dir, "gate.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validate.Validate(doc); err != nil {
		t.Fatal(err)
	}
	out, err := Generate(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "g.Counter(ratchet.TriesExhausted).With(maxAttemptsSpec).Level(toulmin.Fail)") ||
		strings.Contains(out, "tangoMemo") || strings.Contains(out, "tangoRule") {
		t.Fatalf("generated binding missing:\n%s", out)
	}
}
