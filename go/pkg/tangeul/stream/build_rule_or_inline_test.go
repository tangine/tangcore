//ff:func feature=tangdown type=util control=sequence
//ff:what TestBuildRuleOrInline — buildRuleOrInline appends a case node with an open case, else a Rules entry
package stream

import (
	"reflect"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestBuildRuleOrInline checks a Rule node inside an open case is routed to
// appendCaseNode (a case Node is appended), and a Rule node with no open case
// becomes a Rules InlineRule carrying the recovered condition tree.
func TestBuildRuleOrInline(t *testing.T) {
	t.Run("inside an open case", func(t *testing.T) {
		d := newDec(testWire)
		d.curCase = 0
		d.ast.Cases = []ast.Case{{}}
		p := tangine.NodePacket{Role: tangine.RoleGeneral}
		labels := map[tangine.TID][]string{}

		ref, err := buildRuleOrInline(d, p, "myrule", labels)
		if err != nil {
			t.Fatalf("buildRuleOrInline: %v", err)
		}
		if len(d.ast.Cases[0].Nodes) != 1 || d.ast.Cases[0].Nodes[0].Name != "myrule" {
			t.Errorf("Cases[0].Nodes = %+v", d.ast.Cases[0].Nodes)
		}
		wantRef := doc.StmtRef{Sec: tangine.SectionCases, Path: []int{0, 1, 0}}
		if !reflect.DeepEqual(ref, wantRef) {
			t.Errorf("StmtRef = %+v, want %+v", ref, wantRef)
		}
	})

	t.Run("outside any case", func(t *testing.T) {
		d := newDec(testWire) // curCase == -1
		p := tangine.NodePacket{}
		labels := map[tangine.TID][]string{}
		ref, err := buildRuleOrInline(d, p, "myinline", labels)
		if err != nil {
			t.Fatalf("buildRuleOrInline: %v", err)
		}
		want := []ast.InlineRule{{Name: "myinline"}}
		if !reflect.DeepEqual(d.ast.Rules, want) {
			t.Errorf("Rules = %+v, want %+v", d.ast.Rules, want)
		}
		wantRef := doc.StmtRef{Sec: tangine.SectionRules, Path: []int{0}}
		if !reflect.DeepEqual(ref, wantRef) {
			t.Errorf("StmtRef = %+v, want %+v", ref, wantRef)
		}
	})
	host := newDec(testWire)
	host.texts[5], host.texts[6] = "limit", "source-body"
	host.funcRef[9] = funcInfo{name: "IsBlocked"}
	hp := tangine.NodePacket{Func: &tangine.FuncRef{Alias: 9}, With: []tangine.TID{5}, Grounds: []tangine.TID{6}}
	if _, err := buildRuleOrInline(host, hp, "ip blocked", nil); err != nil {
		t.Fatalf("host rule: %v", err)
	}
	if r := host.ast.Rules[0]; r.Using == nil || r.Using.Name != "IsBlocked" || r.With[0] != "limit" || r.Grounds[0] != "source-body" {
		t.Fatalf("host rule: %+v", r)
	}
	if _, err := buildRuleOrInline(newDec(testWire), tangine.NodePacket{Func: &tangine.FuncRef{Alias: 77}}, "x", nil); err == nil {
		t.Fatal("unknown FUNC node: want error")
	}
	if _, err := buildRuleOrInline(newDec(testWire), tangine.NodePacket{Grounds: []tangine.TID{5}}, "x", nil); err == nil {
		t.Fatal("unknown Grounds Text: want error")
	}
}
