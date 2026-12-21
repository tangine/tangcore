//ff:func feature=tangdown type=parser control=sequence
//ff:what TestBuildRefIndex — index a synthetic AST across all line-bearing sections
package en

import (
	"reflect"
	"testing"

	tangine "github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/tangeul/doc"
)

// TestBuildRefIndex builds an AST with one element of each line-bearing kind at a
// distinct line and asserts the resulting line→StmtRef map matches the README §2
// path table (Cases slotKinds, Definition fields, endpoint requires, endpoint and
// internal do statements as slotKind 3). Subject and the legacy run/check
// bodies carry no Line and must be absent.
func TestBuildRefIndex(t *testing.T) {
	a := &ast.Document{
		Package: "p", Subject: "s",
		Sees: []ast.See{{Alias: "p", Line: 10}},
		Defs: []ast.Definition{{
			Name:   "d",
			Line:   20,
			Fields: []ast.Field{{Name: "f", Line: 21}},
		}},
		Rules: []ast.InlineRule{{Name: "r", Line: 30}},
		Cases: []ast.Case{{
			Name:     "c",
			Line:     40,
			Requires: []ast.Require{{Field: "q", Line: 41}},
			Nodes:    []ast.Node{{Name: "n", Line: 42}},
			Attacks:  []ast.Attack{{Target: "n", Attacker: "n", Line: 43}},
			Execs:    []ast.Exec{{Node: "n", Line: 44}},
			Supersedes: []ast.Supersede{
				{Superseder: "n", Superseded: "n", Line: 45},
			},
		}},
		Provides: []ast.Endpoint{{
			Name:     "ep",
			Line:     50,
			Requires: []ast.Require{{Field: "q", Line: 51}},
			Execs: []ast.Exec{
				{Kind: ast.DoExec, Node: "c", Line: 52},
				{Kind: ast.DoExec, Node: "c", Unless: true, Line: 53},
			},
		}},
		Internals: []ast.Internal{{Line: 60, Runs: []string{"c"}, Execs: []ast.Exec{
			{Kind: ast.DoExec, Node: "c", Line: 61},
			{Kind: ast.DoExec, Line: 62},
		}}},
	}

	got := buildRefIndex(a)
	want := map[int]doc.StmtRef{
		10: {Sec: tangine.SectionSee, Path: []int{0}},
		20: {Sec: tangine.SectionDefinitions, Path: []int{0}},
		21: {Sec: tangine.SectionDefinitions, Path: []int{0, 0}},
		30: {Sec: tangine.SectionRules, Path: []int{0}},
		40: {Sec: tangine.SectionCases, Path: []int{0}},
		41: {Sec: tangine.SectionCases, Path: []int{0, 0, 0}},
		42: {Sec: tangine.SectionCases, Path: []int{0, 1, 0}},
		43: {Sec: tangine.SectionCases, Path: []int{0, 2, 0}},
		44: {Sec: tangine.SectionCases, Path: []int{0, 3, 0}},
		45: {Sec: tangine.SectionCases, Path: []int{0, 4, 0}},
		50: {Sec: tangine.SectionProvides, Path: []int{0}},
		51: {Sec: tangine.SectionProvides, Path: []int{0, 0, 0}},
		52: {Sec: tangine.SectionProvides, Path: []int{0, 3, 0}},
		53: {Sec: tangine.SectionProvides, Path: []int{0, 3, 1}},
		60: {Sec: tangine.SectionInternal, Path: []int{0}},
		61: {Sec: tangine.SectionInternal, Path: []int{0, 3, 0}},
		62: {Sec: tangine.SectionInternal, Path: []int{0, 3, 1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("buildRefIndex mismatch\n got %v\nwant %v", got, want)
	}
}
