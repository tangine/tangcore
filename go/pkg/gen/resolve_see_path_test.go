//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestResolveSeePath — tests resolveSeePath for the tangdown/ and tangstd/ prefixes, a module-relative path and no module
package gen

import "testing"

func TestResolveSeePath(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		module string
		want   string
	}{
		{"tangdown prefix maps to the tangdown module's pkg", "tangdown/orders", "example.com/m", "github.com/tangine/tangcore/go/pkg/orders"},
		{"tangstd prefix maps to the tangstd module", "tangstd/errors", "example.com/m", "github.com/tangine/tangstd/go/pkg/errors"},
		{"check", "tangdown/check", "example.com/app", "github.com/tangine/tangcore/go/pkg/check"},
		{"source", "tangstd/source", "", "github.com/tangine/tangast/go/pkg/source"},
		{"file", "tangstd/file", "example.com/app", "github.com/tangine/tangmodel/go/pkg/file"},
		{"policy", "tangstd/policy", "example.com/app", "github.com/tangine/tangbiz/go/pkg/policy"},
		{"mail", "tangstd/mail", "example.com/app", "github.com/tangine/tanginfra/go/pkg/mail"},
		{"auth", "tangstd/auth", "example.com/app", "github.com/tangine/tangauth/go/pkg/auth"},
		{"other path goes under the module", "internal/pay", "example.com/m", "example.com/m/internal/pay"},
		{"no module keeps the path as written", "app/log", "", "app/log"},
		{"tangstd prefix without a module", "tangstd/response", "", "github.com/tangine/tangweb/go/pkg/response"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveSeePath(tt.in, tt.module)
			if got != tt.want {
				t.Errorf("resolveSeePath(%q, %q) = %q, want %q", tt.in, tt.module, got, tt.want)
			}
		})
	}
}
