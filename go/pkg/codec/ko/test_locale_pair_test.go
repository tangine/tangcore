//ff:func feature=tango type=parser control=sequence
//ff:what TestLocalePair — the KO and EN locale_pair documents give one AST, and KO→EN→KO re-renders to the same AST
package ko

import (
	"encoding/json"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/codec/en"
	"github.com/toulminhq/tangocore/go/pkg/tangeul"
	"github.com/toulminhq/tangocore/go/pkg/tangeul/doc"
)

// TestLocalePair encodes the locale_pair fixture — one document written in
// both locales with every statement form of the seven sections (subject,
// See, constant/list/file/struct definitions, host rules with terms, `{…}`
// arguments and grounds, node roles with weight and level, attacks with and
// without force, supersede and its chain, checking a same-package and an
// alias-qualified case, required inputs with and without a type, every do
// form — output, once, arguments, certainty gate, negation, an alias-qualified
// condition — and the Internal heads) with each codec and checks that the two
// ASTs are equal up to Line, then renders the KO Doc as EN and that back as KO,
// each re-encoding to the same AST.
func TestLocalePair(t *testing.T) {
	dKo, dEn := encodePairKo(t, "locale_pair")
	dEn.AST.Path = dKo.AST.Path
	if !tangeul.EqualIgnoringLine(dKo.AST, dEn.AST) {
		k, _ := json.MarshalIndent(dKo.AST, "", " ")
		e, _ := json.MarshalIndent(dEn.AST, "", " ")
		t.Fatalf("KO and EN ASTs differ\n--- ko ---\n%s\n--- en ---\n%s", k, e)
	}
	enText, err := doc.Render(dKo, en.ENCodec{})
	if err != nil {
		t.Fatalf("EN Render: %v", err)
	}
	d2, err := en.ENCodec{}.Encode(enText, dKo.AST.Path)
	if err != nil {
		t.Fatalf("EN re-encode: %v\n%s", err, enText)
	}
	koText, err := doc.Render(d2, KoCodec{})
	if err != nil {
		t.Fatalf("KO Render: %v", err)
	}
	d3, err := KoCodec{}.Encode(koText, dKo.AST.Path)
	if err != nil {
		t.Fatalf("KO re-encode: %v\n%s", err, koText)
	}
	if !tangeul.EqualIgnoringLine(dKo.AST, d2.AST) || !tangeul.EqualIgnoringLine(dKo.AST, d3.AST) {
		t.Fatalf("round trip drifted\n--- en ---\n%s\n--- ko ---\n%s", enText, koText)
	}
}
