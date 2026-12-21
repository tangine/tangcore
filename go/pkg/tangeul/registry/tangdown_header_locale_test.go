//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what TestTangdownHeaderLocale — no header, English, the first header decides, fenced headers ignored, CRLF
package registry

import "testing"

func TestTangdownHeaderLocale(t *testing.T) {
	tests := []struct{ src, want string }{
		{"# notes\n", ""},
		{"```\n## tangdown:주제\n```\n", ""},
		{"~~~\n## tangdown:Subject\n~~~\n## tangdown:Cases\r\n", "en"},
		{"## tangdown:Subject\n## tangdown:사안\n", "en"},
		{"## tangdown:주제\n## tangdown:Cases\n", "ko"},
		{" ## tangdown:Subject\n", ""},
	}
	for _, tt := range tests {
		if got := tangdownHeaderLocale([]byte(tt.src)); got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.src, got, tt.want)
		}
	}
}
