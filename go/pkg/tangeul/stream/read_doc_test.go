//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestReadDoc — ReadDoc reads a SOURCE-only document and fails on a bad record mid-BODY or a repeated SOURCE id
package stream

import (
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/geul-org/gogeul/pkg/core"
)

// TestReadDoc builds documents by hand from emitHead: SOURCE alone (no blocks),
// SOURCE followed by a control whose payload is short (a stepRead error), and a
// SOURCE with Edge Id 0 (rejected by claimID); then a case whose run target,
// checking target, or attack endpoint names an Edge Id no node declared — each
// of the three end-of-stream name resolutions must fail.
func TestReadDoc(t *testing.T) {
	build := func(src tangine.TID, extra ...core.Word) []byte {
		head := emitHead("en")
		sw, _ := tangine.EncodeSource(tangine.TextPacket{TID: src, Bytes: []byte("x")}, testWire)
		ws := core.WrapDocument(append(append(append(head, sw...), extra...), 0x180F))
		return core.PutWords(ws)
	}
	got, err := ReadDoc(build(1))
	if err != nil || got.AST == nil || len(got.Blocks) != 0 || got.Locale != "en" || string(got.Source) != "x" {
		t.Fatalf("SOURCE only: %+v %v", got, err)
	}
	short, _ := core.EncodeRecord(core.Record{Kind: core.KindEdge, Codec: core.CodecIssuer1Word, Issuer: []core.Word{0}, Format: tangine.FormatCaseEnd, Payload: []core.Word{2}})
	if _, err := ReadDoc(build(1, short...)); err == nil {
		t.Fatal("bad control mid-BODY: want error")
	}
	if _, err := ReadDoc(build(0)); err == nil {
		t.Fatal("SOURCE Edge Id 0: want error")
	}

	check := tangine.TID(99)
	caseNode := tangine.NodePacket{TID: 10, Type: tangine.NodeCase, Span: tangine.Span{Off: 0, Len: 1}}
	dangling := map[string]func(e *enc, body *[]core.Word){
		"run target": func(e *enc, body *[]core.Word) {
			appendEdge(e, body, tangine.EdgePacket{Prop: tangine.PropRun, Src: 10, DstTID: 99, Span: tangine.Span{Off: 0, Len: 2}})
		},
		"checking target": func(e *enc, body *[]core.Word) {
			appendNode(e, body, tangine.NodePacket{TID: 11, Type: tangine.NodeRule, Role: tangine.RoleGeneral, Flags: tangine.NodeFlagCheck, Check: &check, Span: tangine.Span{Off: 0, Len: 2}})
		},
		"attack endpoint": func(e *enc, body *[]core.Word) {
			appendEdge(e, body, tangine.EdgePacket{Prop: tangine.PropAttacks, Src: 98, DstTID: 10, Span: tangine.Span{Off: 0, Len: 2}})
		},
	}
	for name, add := range dangling {
		e := testEnc(nil)
		var body []core.Word
		appendNode(e, &body, caseNode)
		add(e, &body)
		if _, err := ReadDoc(build(500, body...)); err == nil {
			t.Errorf("%s naming an undeclared node: want error", name)
		}
	}

	head := emitHead("")
	tw, _ := tangine.EncodeText(tangine.TextPacket{TID: 1}, testWire)
	noSource := core.WrapDocument(append(append(head, tw...), 0x180F))
	if _, err := ReadDoc(core.PutWords(noSource)); err == nil {
		t.Fatal("BODY not opened by SOURCE: want error")
	}
}
