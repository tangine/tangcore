//ff:func feature=tangdown type=util control=sequence
//ff:what TestWithIdent — Definition identifier when declared, the term's own identifier otherwise
package validate

import "testing"

func TestWithIdent(t *testing.T) {
	idx := identIndex{defArg: map[string]string{"limit": "limitSpec"}}
	if got := withIdent("limit", idx); got != "limitSpec" {
		t.Fatalf("got %q", got)
	}
	if got := withIdent("max tries", idx); got != "maxTries" {
		t.Fatalf("got %q", got)
	}
}
