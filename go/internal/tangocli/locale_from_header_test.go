//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestLocaleFromHeader — localeFromHeader maps canonical headers, rejects malformed ones, ignores other lines
package tangocli

import (
	"strings"
	"testing"
)

func TestLocaleFromHeader(t *testing.T) {
	cases := []struct{ line, want, wantErr string }{
		{"  ## tango: Subject ", "en", ""},
		{"## tango:업무", "ko", ""},
		{"## tango:Bogus", "", "unknown section keyword"},
		{"## tango:  ", "", "malformed tango section header"},
		{"## TANGO:Subject", "", "malformed tango section header"},
		{"## Overview", "", ""},
		{"text", "", ""},
	}
	for _, c := range cases {
		got, err := localeFromHeader(c.line)
		if c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)) {
			t.Errorf("%q: err = %v, want %q", c.line, err, c.wantErr)
		}
		if c.wantErr == "" && (err != nil || got != c.want) {
			t.Errorf("%q: got %q, %v; want %q", c.line, got, err, c.want)
		}
	}
}
