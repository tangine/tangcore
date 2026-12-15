//ff:func feature=tango type=analyzer control=sequence
//ff:what TestList — every provides then internal body do statement, with owner, once, condition, unless and gate
package effects

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/parser"
)

// TestList checks List on the newsletter fixture (one provides body and one
// `every` internal body, both with two once-guarded do statements) and on a
// hand-built document covering an unconditional do, an unless condition, a
// certainty gate and a legacy undo (skipped); an empty document yields an
// empty, non-nil slice.
func TestList(t *testing.T) {
	doc, err := parser.Parse("../../test/newsletter-tick-fixed.md")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	send := ast.Ref{Alias: "mailer", Name: "sendDigest"}
	logged := ast.Ref{Alias: "mailer", Name: "logDigestSent"}
	tick := fmt.Sprintf("internal line %d", doc.Internals[0].Line)
	want := []Entry{
		{Owner: `provides "send now"`, Func: send, Once: true, Case: "can send digest"},
		{Owner: `provides "send now"`, Func: logged, Once: true, Case: "can send digest"},
		{Owner: tick, Func: send, Once: true, Case: "can send digest"},
		{Owner: tick, Func: logged, Once: true, Case: "can send digest"},
	}
	if got := List(doc); !reflect.DeepEqual(got, want) {
		t.Errorf("List(newsletter) =\n%+v\nwant\n%+v", got, want)
	}

	gate := &ast.Certainty{Op: ">=", Percent: 75}
	hand := &ast.Document{
		Provides: []ast.Endpoint{{Name: "a", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "always"}},
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "error", Name: "Response"}, Node: "open", Unless: true},
		}}, {Name: "b"}},
		Internals: []ast.Internal{{Line: 9, Execs: []ast.Exec{
			{Kind: ast.UndoExec, Func: &ast.Ref{Name: "back"}, Node: "c"},
			{Kind: ast.DoExec, Func: &ast.Ref{Name: "sure"}, Node: "c", Certainty: gate},
		}}},
	}
	want = []Entry{
		{Owner: `provides "a"`, Func: ast.Ref{Name: "always"}},
		{Owner: `provides "a"`, Func: ast.Ref{Alias: "error", Name: "Response"}, Case: "open", Unless: true},
		{Owner: "internal line 9", Func: ast.Ref{Name: "sure"}, Case: "c", Certainty: gate},
	}
	if got := List(hand); !reflect.DeepEqual(got, want) {
		t.Errorf("List(hand) =\n%+v\nwant\n%+v", got, want)
	}

	if got := List(&ast.Document{}); got == nil || len(got) != 0 {
		t.Errorf("List(empty) = %#v, want empty non-nil slice", got)
	}
}
