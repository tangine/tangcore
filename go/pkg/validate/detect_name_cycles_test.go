//ff:func feature=tangdown type=validator control=sequence
//ff:what TestDetectNameCycles — tests detectNameCycles for empty, acyclic, diamond, cycle, duplicate-edge, self-loop and prefix-path branches
package validate

import (
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDetectNameCycles(t *testing.T) {
	t.Run("EmptyEdges", func(t *testing.T) {
		edges := map[string][]string{}
		err := newMultiError(detectNameCycles("doc.md", "run", nil, edges, func(string) ast.Span { return ast.Span{} }))
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("NoCycle", func(t *testing.T) {
		edges := map[string][]string{
			"a": {"b"},
			"b": {"c"},
			"c": {},
		}
		err := newMultiError(detectNameCycles("doc.md", "run", nil, edges, func(string) ast.Span { return ast.Span{} }))
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("RevisitsDoneNode", func(t *testing.T) {
		// Diamond: a->b, a->c, b->d, c->d. When d is visited a second time
		// (via c after being finished via b), state[d]==2 hits the early-return branch.
		edges := map[string][]string{
			"a": {"b", "c"},
			"b": {"d"},
			"c": {"d"},
			"d": {},
		}
		err := newMultiError(detectNameCycles("doc.md", "run", nil, edges, func(string) ast.Span { return ast.Span{} }))
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("DetectsCycle", func(t *testing.T) {
		edges := map[string][]string{
			"a": {"b"},
			"b": {"a"},
		}
		lines := map[string]ast.Span{"a": {Line: 1}, "b": {Line: 2}}
		err := newMultiError(detectNameCycles("doc.md", "run", nil, edges, func(name string) ast.Span { return lines[name] }))
		if err == nil {
			t.Fatal("expected cycle error, got nil")
		}
		if !strings.Contains(err.Error(), "run cycle detected") {
			t.Errorf("expected run cycle detected error, got %v", err)
		}
	})
	t.Run("DuplicateEdgeReportsOnce", func(t *testing.T) {
		edges := map[string][]string{"a": {"b", "b"}, "b": {"a"}}
		errs := detectNameCycles("doc.md", "run", []string{"a", "b"}, edges, func(string) ast.Span { return ast.Span{Line: 3} })
		if len(errs) != 1 || errs[0].Error() != `doc.md:3: run cycle detected at "a": "a" -> "b" -> "a"` {
			t.Fatalf("errs = %v", errs)
		}
	})

	t.Run("SelfLoopAndUndeclaredRootSorted", func(t *testing.T) {
		edges := map[string][]string{"z": {"z"}, "y": {"y"}}
		errs := detectNameCycles("doc.md", "don't", nil, edges, func(string) ast.Span { return ast.Span{} })
		got := newMultiError(errs).Error()
		want := "doc.md:0: don't cycle detected at \"y\": \"y\" -> \"y\"\ndoc.md:0: don't cycle detected at \"z\": \"z\" -> \"z\""
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("CycleBehindPrefixPath", func(t *testing.T) {
		edges := map[string][]string{"a": {"b"}, "b": {"c"}, "c": {"b"}}
		errs := detectNameCycles("doc.md", "run", []string{"a", "b", "c"}, edges, func(string) ast.Span { return ast.Span{} })
		if len(errs) != 1 || !strings.Contains(errs[0].Error(), `at "b": "b" -> "c" -> "b"`) {
			t.Fatalf("errs = %v", errs)
		}
	})
}
