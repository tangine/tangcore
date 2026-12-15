//ff:func feature=tango type=codegen control=sequence
//ff:what TestQuantifiers — verify English checking syntax and scoped generation
package gen

import (
	"github.com/toulminhq/tangocore/go/pkg/codec/en"
	"strings"
	"testing"
)

func TestQuantifiers(t *testing.T) {
	src := "## tango:Subject\n- this document is `x` of `p`\n\n## tango:Cases\n" +
		"- in case of `good`\n  1. `valid` is a general rule\n" +
		"- in case of `gate`\n  1. `passed` is a general rule checking `good` for all `x` in ctx[\"xs\"]\n" +
		"  2. `blocked` is an except rule checking `good` for any `x` in ctx[\"ys\"]\n" +
		"  3. don't `passed` when `blocked`\n\n## tango:Provides\n- provides `run`\n" +
		"  1. for each `x` in ctx[\"xs\"]\n    1. do `save` when `good`\n    2. do `save` when `good`\n" +
		"    3. for each `y` in ctx[\"ys\"]\n      1. do `save` when `good`\n"
	doc, err := en.ENCodec{}.Encode([]byte(src), "x.md")
	if err != nil {
		t.Fatal(err)
	}
	out, err := Generate(doc.AST)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `.All("xs", "x")`) || !strings.Contains(out, `.Any("ys", "x")`) || strings.Count(out, "tango.Each(") != 2 || strings.Count(out, "goodVerdict, _, err :=") != 2 {
		t.Fatal(out)
	}
}
