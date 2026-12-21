//ff:func feature=tangdown type=parser control=sequence
//ff:what TestMaskFenceBodies — fence contents are blanked, delimiters and outside text kept
package parser

import (
	"reflect"
	"testing"
)

func TestMaskFenceBodies(t *testing.T) {
	lines := []string{"a", "```md", "## tangdown:X", "- x", "```", "b"}
	want := []string{"a", "```md", "", "", "```", "b"}
	if got := maskFenceBodies(lines); !reflect.DeepEqual(got, want) {
		t.Fatalf("maskFenceBodies = %q, want %q", got, want)
	}
}
