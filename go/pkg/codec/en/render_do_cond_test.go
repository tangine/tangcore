//ff:func feature=tango type=parser control=iteration dimension=1
//ff:what TestRenderDoCond — renderDoCond renders none/when/when+gate/unless and rejects a gate or unless without a when condition
package en

import (
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
)

func TestRenderDoCond(t *testing.T) {
	fn := &ast.Ref{Alias: "a", Name: "f"}
	gate := &ast.Certainty{Op: "at least", Percent: 75}
	for _, tc := range []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Func: fn}, ""},
		{ast.Exec{Func: fn, Node: "c"}, " when `c`"},
		{ast.Exec{Func: fn, Node: "c", Certainty: gate}, " when `c` if at least 75% certain"},
		{ast.Exec{Func: fn, Node: "c", Unless: true}, " unless `c`"},
		{ast.Exec{Func: fn, Node: "c", NodeAlias: "adm"}, " when `adm`.`c`"},
	} {
		got, err := renderDoCond(tc.e)
		if err != nil || got != tc.want {
			t.Errorf("renderDoCond(%+v) = %q, %v; want %q", tc.e, got, err, tc.want)
		}
	}
	for _, tc := range []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Func: fn, Certainty: gate}, "en: do `a`.`f` carries a certainty gate without a 'when' condition"},
		{ast.Exec{Func: fn, Node: "c", Unless: true, Certainty: gate}, "carries a certainty gate without a 'when' condition"},
		{ast.Exec{Func: fn, Unless: true}, "en: do `a`.`f` is negated but has no condition case"},
	} {
		if _, err := renderDoCond(tc.e); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("renderDoCond(%+v): expected %q, got %v", tc.e, tc.want, err)
		}
	}
}
