//ff:func feature=custom type=test control=iteration dimension=1
//ff:what TestDoHTTPStatus — constructors, aliases, local helpers, explicit response and neutral errors.
package custom

import (
	"strings"
	"testing"
)

func TestDoHTTPStatus(t *testing.T) {
	for _, tc := range []struct {
		body string
		bad  bool
	}{
		{"return e.New(404, \"missing\", \"\")", true},
		{"return e.Wrap(status, \"x\", \"\", cause)", true},
		{"return e.Response(ctx, b)", true},
		{"return &e.ServiceError{Status: http.StatusBadRequest}", true},
		{"return lookup()", true},
		{"se:=&e.ServiceError{}; se.Status=404; return se", true},
		{"var se e.ServiceError; se.Status=400; return &se", true},
		{"v:=other.Record{}; v.Status=404; return nil", false},
		{"return &e.ServiceError{Code: \"missing\"}", false},
		{"return b.Set(ctx, \"count\", 404)", false},
		{"return other.New(404)", false},
	} {
		files := map[string]string{
			"pay/lookup.go": "package pay\nimport alias \"github.com/tangine/tangstd/go/pkg/errors\"\nfunc lookup() error {return alias.New(404, \"x\", \"\")}",
			"pay/work.go":   "package pay\nimport e \"github.com/tangine/tangstd/go/pkg/errors\"\nimport t \"github.com/tangine/tangine/go/pkg/tangine\"\nfunc Work(ctx t.Context,b t.Backing)error{" + tc.body + "}",
		}
		_, ds := ParseDir(writeExample(t, files))
		got := false
		for _, d := range ds {
			if d.Code == CodeDoHTTPStatus && strings.Contains(d.Message, "Work") {
				got = true
			}
		}
		if got != tc.bad {
			t.Errorf("%s: %v", tc.body, ds)
		}
	}
}
