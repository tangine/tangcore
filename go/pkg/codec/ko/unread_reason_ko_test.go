//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestUnreadReasonKo — EN-parity reasons for unread section lines
package ko

import (
	"strings"
	"testing"
)

func TestUnreadReasonKo(t *testing.T) {
	cases := map[string]string{
		"* a":   "unsupported list marker",
		"#메모":   "not a heading",
		"```go": "fenced code block",
		"~~~":   "fenced code block",
		"그냥 산문": "not a list item",
	}
	for in, want := range cases {
		if got := unreadReasonKo(in); !strings.HasPrefix(got, want) {
			t.Errorf("unreadReasonKo(%q) = %q, want prefix %q", in, got, want)
		}
	}
}
