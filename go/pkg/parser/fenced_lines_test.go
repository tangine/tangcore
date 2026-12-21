//ff:func feature=tangdown type=parser control=sequence
//ff:what TestFencedLines — delimiters and contents are fenced, text outside is not, an unclosed fence runs to EOF
package parser

import (
	"reflect"
	"testing"
)

func TestFencedLines(t *testing.T) {
	lines := []string{"a", "```", "## tangdown:X", "```", "b", "~~~", "c"}
	want := []bool{false, true, true, true, false, true, true}
	if got := FencedLines(lines); !reflect.DeepEqual(got, want) {
		t.Fatalf("FencedLines = %v, want %v", got, want)
	}
}
