//ff:func feature=custom type=test control=iteration dimension=1
//ff:what pkgBuilder.ioImport — I/O 패키지는 별칭·점·빈 import 모두 경로 위치에 TSV-011, os 점 import도 TSV-011, os는 부르는 이름(별칭, 없으면 os, 빈 import는 없음), 그 밖은 진단 없이 ""
package custom

import (
	"slices"
	"testing"
)

func TestPkgBuilderIOImport(t *testing.T) {
	for _, c := range []struct {
		spec, name string
		col        string // column of the path when reported, "" when not
	}{
		{`"net/http"`, "", "8"},
		{`web "net/http"`, "", "12"},
		{`. "database/sql"`, "", "10"},
		{`_ "github.com/lib/pq"`, "", "10"},
		{`"github.com/jackc/pgx/v5/pgxpool"`, "", "8"},
		{`"github.com/jackc/pgx/v5/pgtype"`, "", ""},
		{`. "os"`, "", "10"},
		{`"os"`, "os", ""},
		{`xos "os"`, "xos", ""},
		{`_ "os"`, "", ""},
		{`"fmt"`, "", ""},
		{`"io/fs"`, "", ""},
	} {
		b := newBuilder()
		f := mustGoFile(t, "p/a.go", "package p\n\nimport "+c.spec+"\n")
		name := b.ioImport(f, f.ast.Imports[0])
		var want []string
		if c.col != "" {
			want = []string{"p/a.go:3:" + c.col + " " + CodeIO}
		}
		if got := diagCodes("", b.diags); name != c.name || !slices.Equal(got, want) {
			t.Errorf("import %s: name %q diags %v, want %q %v", c.spec, name, got, c.name, want)
		}
	}
}
