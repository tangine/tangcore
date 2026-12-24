//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestLocate — Locate fills the statement span of line-only diagnostics and leaves the rest
package diag

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestLocate(t *testing.T) {
	src := []byte("## tangdown:Cases\r\n- in case of `x`\n  12. `a` is a general rule  \n\n   plain\n")
	l := List{
		{Code: "a", Pos: diagnostic.Pos{Line: 2}},
		{Code: "b", Pos: diagnostic.Pos{Line: 3}},
		{Code: "c", Pos: diagnostic.Pos{Line: 4}},
		{Code: "d", Pos: diagnostic.Pos{Line: 0}},
		{Code: "e", Pos: diagnostic.Pos{Line: 99}},
		{Code: "f", Pos: diagnostic.Pos{Line: 1, Col: 4}},
		{Code: "g", Pos: diagnostic.Pos{Line: 5}},
	}
	got := l.Locate(src)
	want := []struct{ col, endLine, endCol int }{
		{3, 2, 17}, {7, 3, 28}, {0, 0, 0}, {0, 0, 0}, {0, 0, 0}, {4, 0, 0}, {4, 5, 9},
	}
	for i, w := range want {
		d := got[i]
		if d.Pos.Col != w.col || d.End.Line != w.endLine || d.End.Col != w.endCol {
			t.Errorf("%s: pos %+v end %+v, want col %d end %d:%d", d.Code, d.Pos, d.End, w.col, w.endLine, w.endCol)
		}
	}
	if l[0].Pos.Col != 0 {
		t.Fatal("Locate must not modify its receiver")
	}
}
