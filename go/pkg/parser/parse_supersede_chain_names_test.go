//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestParseSupersedeChainNames — names split on '>'; missing backticks, dangling '>', bad separators, duplicates and short chains fail
package parser

import (
	"reflect"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestParseSupersedeChainNames(t *testing.T) {
	in := " `A` > `B`>`C`"
	got, spans, err := parseSupersedeChainNames(in, "t.md", textAt{line: 2, col: 10, n: len(in)})
	if err != nil || !reflect.DeepEqual(got, []string{"A", "B", "C"}) {
		t.Fatalf("valid = %v, %v", got, err)
	}
	wantSpans := []ast.Span{{Line: 2, Col: 11, EndLine: 2, EndCol: 14}, {Line: 2, Col: 17, EndLine: 2, EndCol: 20}, {Line: 2, Col: 21, EndLine: 2, EndCol: 24}}
	if !reflect.DeepEqual(spans, wantSpans) {
		t.Errorf("spans = %+v, want %+v", spans, wantSpans)
	}
	for _, c := range []struct{ in, want string }{
		{"A > B > C", "expected backtick-quoted name"},
		{"`A` > `B` >", "expected backtick-quoted name"},
		{"`A` < `B` > `C`", "expected '>'"},
		{"`A` > `B` > `A`", "duplicate name"},
		{"`A` > `B`", "at least 3 names"},
	} {
		if _, _, err := parseSupersedeChainNames(c.in, "t.md", textAt{line: 2}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: err=%v, want %q", c.in, err, c.want)
		}
	}
}
