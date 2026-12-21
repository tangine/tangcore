//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what checkParseErrorCase — assert ParseSource reports tc.want at tc.line (or succeeds when tc.line is 0)
package parser

import (
	"fmt"
	"strings"
	"testing"
)

// checkParseErrorCase parses tc.src as "t.md" and checks that one line of the
// returned error starts with "t.md:<tc.line>: " and contains tc.want. When
// tc.line is 0 the source must parse cleanly.
func checkParseErrorCase(t *testing.T, tc parseErrorCase) {
	t.Helper()
	_, err := ParseSource(tc.src, "t.md")
	if tc.line == 0 {
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("expected error at line %d containing %q, got nil", tc.line, tc.want)
	}
	prefix := fmt.Sprintf("t.md:%d: ", tc.line)
	for _, ln := range strings.Split(err.Error(), "\n") {
		if strings.HasPrefix(ln, prefix) && strings.Contains(ln, tc.want) {
			return
		}
	}
	t.Fatalf("expected error at line %d containing %q, got:\n%v", tc.line, tc.want, err)
}
