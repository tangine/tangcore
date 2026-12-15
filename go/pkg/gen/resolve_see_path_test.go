//ff:func feature=tango type=codegen control=iteration dimension=1
//ff:what TestResolveSeePath — tests resolveSeePath for the tango/ and tangostd/ prefixes, a module-relative path and no module
package gen

import "testing"

func TestResolveSeePath(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		module string
		want   string
	}{
		{"tango prefix maps to the tango module's pkg", "tango/orders", "example.com/m", "github.com/toulminhq/tangocore/go/pkg/orders"},
		{"tangostd prefix maps to the tangostd module", "tangostd/errors", "example.com/m", "github.com/toulminhq/tangostd/go/errors"},
		{"check", "tango/check", "example.com/app", "github.com/toulminhq/tangocore/go/pkg/check"},
		{"source", "tangostd/source", "", "github.com/toulminhq/tangoast/go/source"},
		{"file", "tangostd/file", "example.com/app", "github.com/toulminhq/tangomodel/go/file"},
		{"policy", "tangostd/policy", "example.com/app", "github.com/toulminhq/tangobiz/go/policy"},
		{"mail", "tangostd/mail", "example.com/app", "github.com/toulminhq/tangoinfra/go/mail"},
		{"auth", "tangostd/auth", "example.com/app", "github.com/toulminhq/tangoauth/go/auth"},
		{"other path goes under the module", "internal/pay", "example.com/m", "example.com/m/internal/pay"},
		{"no module keeps the path as written", "app/log", "", "app/log"},
		{"tangostd prefix without a module", "tangostd/response", "", "github.com/toulminhq/tangoweb/go/response"},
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
