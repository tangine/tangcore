//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what TestFenceOpen — tests fenceOpen for backtick/tilde runs, short runs, and non-fence text
package scan

import "testing"

func TestFenceOpen(t *testing.T) {
	cases := map[string]string{
		"```":    "```",
		"```go":  "```",
		"~~~~ x": "~~~~",
		"``":     "",
		"~~x~~":  "",
		"- item": "",
		"":       "",
		"`a` b":  "",
	}
	for in, want := range cases {
		if got := fenceOpen(in); got != want {
			t.Errorf("fenceOpen(%q) = %q, want %q", in, got, want)
		}
	}
}
