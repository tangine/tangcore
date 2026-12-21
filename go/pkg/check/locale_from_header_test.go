//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestLocaleFromHeader — localeFromHeader maps canonical headers, rejects malformed ones, ignores other lines
package check

import (
	"strings"
	"testing"
)

func TestLocaleFromHeader(t *testing.T) {
	cases := []struct{ line, want, wantErr string }{
		{"  ## tangdown: Subject ", "en", ""},
		{"## tangdown:업무", "ko", ""},
		{"## tangdown:Bogus", "", "unknown section keyword"},
		{"## tangdown:  ", "", "malformed tangdown section header"},
		{"## TANGDOWN:Subject", "", "malformed tangdown section header"},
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
