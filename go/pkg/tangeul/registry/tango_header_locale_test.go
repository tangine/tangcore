//ff:func feature=tango type=util control=iteration dimension=1
//ff:what TestTangoHeaderLocale — no header, English, the first header decides, fenced headers ignored, CRLF
package registry

import "testing"

func TestTangoHeaderLocale(t *testing.T) {
	tests := []struct{ src, want string }{
		{"# notes\n", ""},
		{"```\n## tango:주제\n```\n", ""},
		{"~~~\n## tango:Subject\n~~~\n## tango:Cases\r\n", "en"},
		{"## tango:Subject\n## tango:사안\n", "en"},
		{"## tango:주제\n## tango:Cases\n", "ko"},
		{" ## tango:Subject\n", ""},
	}
	for _, tt := range tests {
		if got := tangoHeaderLocale([]byte(tt.src)); got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.src, got, tt.want)
		}
	}
}
