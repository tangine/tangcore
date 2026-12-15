//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestRoundtripRuleArgs — KO rule-argument fixture ({…} in 기준절 of 규칙 entries and case nodes) survives KO→EN→KO: same AST both ways, canonical KO bytes back
package ko

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/en"
	"github.com/toulminhq/tangocore/go/pkg/tangeul"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// TestRoundtripRuleArgs encodes testdata/rule_args-ko.md (a host rule whose
// 기준절 is only a {…} block, a host rule joining a Definitions term and a
// nested block with 그리고, and a case node with a term and a block), checks
// the AST carries the arguments, renders it to EN (with `t` and {…}),
// re-encodes the EN text to the same AST, and renders that back to KO
// byte-identical to the canonical source.
func TestRoundtripRuleArgs(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "rule_args-ko.md"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := KoCodec{}.Encode(src, "rule_args-ko.md")
	if err != nil {
		t.Fatalf("KO Encode: %v", err)
	}
	if len(d.AST.Rules) != 2 || len(d.AST.Rules[0].Args) != 2 || len(d.AST.Rules[1].Args) != 3 || len(d.AST.Rules[1].With) != 1 {
		t.Fatalf("rule args not parsed: %+v", d.AST.Rules)
	}
	if n := d.AST.Cases[0].Nodes; len(n) != 3 || len(n[2].Args) != 1 || len(n[2].With) != 1 {
		t.Fatalf("case node args not parsed: %+v", d.AST.Cases[0].Nodes)
	}
	enOut, err := doc.Render(d, en.ENCodec{})
	if err != nil {
		t.Fatalf("EN Render: %v", err)
	}
	for _, want := range []string{
		"with {password-hash: ctx[\"user\"][\"password-hash\"], password: ctx[\"request\"][\"password\"]}",
		"with `차단 목록` and {ip: ctx[\"request\"][\"ip\"], ports: [80, 443], opts: {mode: \"strict\", ratio: -0.25, strict: true, note: null}}",
	} {
		if !bytes.Contains(enOut, []byte(want)) {
			t.Errorf("EN rendering lacks %q\n%s", want, enOut)
		}
	}
	back, err := en.ENCodec{}.Encode(enOut, "rule_args-ko.md")
	if err != nil {
		t.Fatalf("EN re-encode: %v\n%s", err, enOut)
	}
	if !tangeul.EqualIgnoringLine(d.AST, back.AST) {
		t.Fatalf("KO→EN→AST changed the AST\n%s", enOut)
	}
	koOut, err := doc.Render(back, KoCodec{})
	if err != nil {
		t.Fatalf("KO Render: %v", err)
	}
	if !bytes.Equal(koOut, src) {
		t.Fatalf("KO→EN→KO is not the canonical source\n--- got ---\n%s", koOut)
	}
}
