//ff:func feature=tango type=validator control=iteration dimension=2
//ff:what TestGenNamingMirror — validate's mirrored naming functions agree with gen's exported originals
package validate

import (
	"sort"
	"strings"
	"testing"

	"github.com/toulminhq/tangocore/go/pkg/ast"
	"github.com/toulminhq/tangocore/go/pkg/gen"
)

// TestGenNamingMirror pins the naming functions validate mirrors (see
// goIdentMirrorNote) to gen's exported originals over a corpus of ASCII,
// Hangul, mixed, emoji, Hanja, full-width, digit-leading and empty names, so a
// change in gen's naming rules fails here instead of letting check and gen
// drift apart.
func TestGenNamingMirror(t *testing.T) {
	names := []string{"", "a", "order received", "orderReceived", "a.b", "type", "1st try", "출금 가능", "가나", "간아",
		"각 확인", "😀 rule", "中文", "ＦＵＬＬ　ｗｉｄｔｈ", "é combined", "ㄱㄴ", "  spaced  out ", "x_y-z", "sensor.buttonPress"}
	for _, n := range names {
		if got, want := goIdent(n), gen.GoIdent(n); got != want {
			t.Errorf("goIdent(%q) = %q, gen %q", n, got, want)
		}
		if got, want := goIdentExported(n), gen.GoIdentExported(n); got != want {
			t.Errorf("goIdentExported(%q) = %q, gen %q", n, got, want)
		}
		if got, want := packageName(n), gen.PackageName(n); got != want {
			t.Errorf("packageName(%q) = %q, gen %q", n, got, want)
		}
		for i, in := range []ast.Internal{{Kind: ast.OnEvent, Event: n}, {Kind: ast.EveryTick, Execs: []ast.Exec{{Node: n}}}, {Kind: ast.EveryTick, Execs: []ast.Exec{{}, {Node: n}}}, {Kind: ast.EveryTick}} {
			if got, want := internalFuncName("doc", in, i), gen.InternalFuncName("doc", in, i); got != want {
				t.Errorf("internalFuncName(doc, %+v) = %q, gen %q", in, got, want)
			}
			if got, want := internalFuncName(n, in, i), gen.InternalFuncName(n, in, i); got != want {
				t.Errorf("internalFuncName(%q, %+v) = %q, gen %q", n, in, got, want)
			}
		}
	}
	got, want := append([]string(nil), helperNames()...), append([]string(nil), gen.HelperNames()...)
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("helperNames = %v, gen %v", got, want)
	}
}
