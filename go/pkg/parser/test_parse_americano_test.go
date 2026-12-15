//ff:func feature=tango type=parser control=sequence
//ff:what TestParseAmericano — parses the spec's robot control example and checks key fields
package parser

import (
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

// TestParseAmericano parses the spec's "로봇 행동 제어" example verbatim and
// checks section counts plus the once/with fields it exercises.
func TestParseAmericano(t *testing.T) {
	doc, err := Parse("testdata/americano.md")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if doc.Subject != "americano" {
		t.Errorf("Subject = %q, want americano", doc.Subject)
	}
	if len(doc.Sees) != 2 {
		t.Fatalf("len(Sees) = %d, want 2", len(doc.Sees))
	}
	if len(doc.Defs) != 1 || doc.Defs[0].Value != "65°C" {
		t.Fatalf("Defs = %+v, want one ConstDef with value 65°C", doc.Defs)
	}
	if doc.Defs[0].SpecRef == nil || doc.Defs[0].SpecRef.Alias != "sensor" || doc.Defs[0].SpecRef.Name != "Temperature" {
		t.Fatalf("Defs[0].SpecRef = %+v, want sensor.Temperature", doc.Defs[0].SpecRef)
	}
	if len(doc.Cases) != 4 {
		t.Fatalf("len(Cases) = %d, want 4", len(doc.Cases))
	}

	place := doc.Cases[0]
	if place.Name != "can place cup" {
		t.Errorf("Cases[0].Name = %q, want 'can place cup'", place.Name)
	}
	if len(place.Nodes) != 2 || len(place.Attacks) != 1 || len(place.Execs) != 0 {
		t.Fatalf("can place cup: nodes=%d attacks=%d execs=%d, want 2/1/0", len(place.Nodes), len(place.Attacks), len(place.Execs))
	}

	serve := doc.Cases[3]
	if serve.Name != "can serve coffee" {
		t.Errorf("Cases[3].Name = %q, want 'can serve coffee'", serve.Name)
	}
	if len(serve.Nodes) != 2 || serve.Nodes[1].Role != ast.ExceptRule {
		t.Fatalf("can serve coffee nodes = %+v", serve.Nodes)
	}
	if len(serve.Nodes[1].With) != 1 || serve.Nodes[1].With[0] != "serve temperature" {
		t.Errorf("low temperature node With = %+v, want ['serve temperature']", serve.Nodes[1].With)
	}
	if len(doc.Provides) != 1 || len(doc.Provides[0].Runs) != 0 {
		t.Fatalf("Provides = %+v", doc.Provides)
	}
	execs := doc.Provides[0].Execs
	if len(execs) != 5 {
		t.Fatalf("len(Provides[0].Execs) = %d, want 5", len(execs))
	}
	if e := execs[0]; e.Kind != ast.DoExec || !e.Once || e.Node != "can place cup" || e.Func == nil || e.Func.Name != "placeCup" {
		t.Errorf("Provides[0].Execs[0] = %+v, want DoExec arm.placeCup once when 'can place cup'", e)
	}
	if !execs[3].Once || execs[4].Once || execs[4].Node != "can serve coffee" {
		t.Errorf("serve execs = %+v / %+v, want [once, not-once] on 'can serve coffee'", execs[3], execs[4])
	}
	if len(doc.Internals) != 1 {
		t.Fatalf("len(Internals) = %d, want 1", len(doc.Internals))
	}
	in := doc.Internals[0]
	if in.Kind != ast.EveryTick || in.Interval != "1s" || in.Until != "can serve coffee" {
		t.Errorf("Internals[0] = %+v, want every 1s until 'can serve coffee'", in)
	}
	if len(in.Execs) != 1 || in.Execs[0].Func == nil || in.Execs[0].Func.Name != "placeCup" || !in.Execs[0].Once || in.Execs[0].Node != "can place cup" {
		t.Errorf("Internals[0].Execs = %+v, want [do arm.placeCup once when 'can place cup']", in.Execs)
	}
}
