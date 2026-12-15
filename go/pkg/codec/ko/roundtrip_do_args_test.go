//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestRoundtripDoArgs — KO do arguments (nested)/output blocks fixture survives KO→EN→KO: same AST both ways, canonical KO bytes back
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

// TestRoundtripDoArgs encodes testdata/do_args-ko.md (named arguments with ctx,
// string and number values and nested objects/arrays (empty ones included),
// output blocks with one or several entries, once and certainty gates, negated 이 아니면/가 아니면 conditions rendered as EN unless, and unconditional do statements in 업무 and 내부 bodies), renders
// it to EN (with {…} / into {name: ctx["k"], …}), re-encodes the EN text to the
// same AST, and renders that back to KO byte-identical to the canonical source.
// The documents stay in memory: .geul has no slot for do arguments/output.
func TestRoundtripDoArgs(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "do_args-ko.md"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := KoCodec{}.Encode(src, "do_args-ko.md")
	if err != nil {
		t.Fatalf("KO Encode: %v", err)
	}
	enOut, err := doc.Render(d, en.ENCodec{})
	if err != nil {
		t.Fatalf("EN Render: %v", err)
	}
	if !bytes.Contains(enOut, []byte("do `calc`.`Sum` once with {list: ctx[\"list\"], key: \"money\"} into {total: ctx[\"total\"]} when `합계 가능`")) {
		t.Errorf("EN rendering lacks the canonical do statement\n%s", enOut)
	}
	for _, want := range []string{"do `log`.`Deny` with {code: 403, message: \"exam_close\"} unless `합계 가능`", "do `log`.`Pass` once unless `한도 초과`", "8. do `calc`.`Begin`\n", "do `calc`.`FindByID` once with {session-id: ctx[\"me\"][\"sid\"]} into {token-hash: ctx[\"sess\"]}\n", "do `calc`.`IssueToken` with {claims: {id: ctx[\"user\"][\"id\"], email: ctx[\"user\"][\"email\"], sid: ctx[\"user-sessions\"][\"id\"]}, scopes: [\"read\", ctx[\"scope\"]], items: [{sku: \"A-1\", qty: 2}, {sku: ctx[\"item\"][\"sku\"], qty: 1}], extra: {}, tags: []} into {token: ctx[\"mt\"], token-hash: ctx[\"mt-hash\"]}\n", "do `calc`.`NewOpaqueToken` into {token: ctx[\"auth\"][\"token\"]}\n", "1. do `log`.`Tick` once\n", "2. do `log`.`Pass` unless `한도 초과`\n"} {
		if !bytes.Contains(enOut, []byte(want)) {
			t.Errorf("EN rendering lacks %q\n%s", want, enOut)
		}
	}
	back, err := en.ENCodec{}.Encode(enOut, "do_args-ko.md")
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
