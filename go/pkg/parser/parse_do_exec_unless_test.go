//ff:func feature=tangdown type=parser control=sequence
//ff:what TestParseDoExec_Unless — tests parseDoExec for the unless branch and the unless+certainty error
package parser

import (
	"strings"
	"testing"
)

func TestParseDoExec_Unless(t *testing.T) {
	t.Run("UnlessSuccess", func(t *testing.T) {
		exec, matched, err := parseDoExec("`fn` once unless `a`", textAt{line: 7}, "test.md")
		if !matched || err != nil {
			t.Fatalf("expected matched without error, got matched=%v err=%v", matched, err)
		}
		if !exec.Unless || !exec.Once || exec.Node != "a" || exec.Certainty != nil {
			t.Errorf("expected once unless `a` without certainty, got %+v", exec)
		}
	})

	t.Run("WhenIsNotUnless", func(t *testing.T) {
		exec, _, err := parseDoExec("`fn` when `a`", textAt{line: 8}, "test.md")
		if err != nil || exec.Unless {
			t.Fatalf("expected Unless=false without error, got %+v %v", exec, err)
		}
	})

	t.Run("UnlessCertaintyError", func(t *testing.T) {
		_, matched, err := parseDoExec("`fn` unless `a` if at least 75% certain", textAt{line: 9}, "test.md")
		if !matched {
			t.Fatal("expected matched=true")
		}
		if err == nil || !strings.Contains(err.Error(), "test.md:9: a certainty clause cannot follow 'unless'") {
			t.Errorf("expected the unless-certainty error, got %v", err)
		}
	})
}
