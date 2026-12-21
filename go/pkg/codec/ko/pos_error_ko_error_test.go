//ff:func feature=tangdown type=parser control=sequence
//ff:what TestPosErrorKoError — path:line: message rendering
package ko

import (
	"testing"
)

func TestPosErrorKoError(t *testing.T) {
	e := &posErrorKo{Path: "a/b.md", Line: 12, Msg: "bad thing"}
	if got := e.Error(); got != "a/b.md:12: bad thing" {
		t.Fatalf("got %q", got)
	}
}
