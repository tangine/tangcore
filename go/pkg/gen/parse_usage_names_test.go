//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestParseUsageNames — the block-style subset (incl. the in: wildcard "*") and each shape outside it
package gen

import (
	"reflect"
	"testing"
)

func TestParseUsageNames(t *testing.T) {
	in, out, ok := parseUsageNames("\nin:\n  code: int64\n  user-id: \"[]T\"  \r\nout:\n  id: string\n")
	if !ok || !reflect.DeepEqual(in, []string{"code", "user-id"}) || !reflect.DeepEqual(out, []string{"id"}) {
		t.Fatalf("got %v %v %v", in, out, ok)
	}
	if in, out, ok := parseUsageNames("\nin:\n  \"*\": any\n"); !ok || !reflect.DeepEqual(in, []string{"*"}) || out != nil {
		t.Fatalf("wildcard: got %v %v %v", in, out, ok)
	}
	if in, out, ok := parseUsageNames(""); !ok || in != nil || out != nil {
		t.Fatalf("empty: got %v %v %v", in, out, ok)
	}
	for _, src := range []string{
		"in: {}",
		"  a: t",
		"in:\n  a:",
		"in:\n  a",
		"in:\n  : t",
		"in:\n  \"a\": t",
		"# comment",
		"other:\n  a: t",
	} {
		if in, out, ok := parseUsageNames(src); ok || in != nil || out != nil {
			t.Errorf("%q: got %v %v %v, want unreadable", src, in, out, ok)
		}
	}
}
