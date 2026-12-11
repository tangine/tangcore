//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestDetectLocale — the first `## tango:` header keyword pins en/ko, and a missing/unknown keyword errors
package tangocli

import (
	"strings"
	"testing"
)

// TestDetectLocale covers detectLocale's branches: an EN section keyword yields
// "en", a KO keyword yields "ko" (even when preceded by prose), an unknown
// keyword in the first header errors, a source with no `## tango:` header
// errors, a leading BOM is ignored, a line over 1 MiB is no longer a scanner
// failure, near-miss header variants are `<input>:N: malformed tango section
// header` errors, and headers inside ``` / ~~~ fences are skipped. Each case is
// checked by checkDetectLocale.
func TestDetectLocale(t *testing.T) {
	cases := []struct {
		name       string
		src        string
		wantLocale string
		wantErr    string
	}{
		{"english subject", "# Title\n\n## tango:Subject\n- x\n", "en", ""},
		{"korean cases after prose", "설명 문단\n\n## tango:사안\n- x\n", "ko", ""},
		{"unknown keyword", "## tango:Bogus\n- x\n", "", "unknown section keyword"},
		{"no header", "just prose, nothing here\n", "", "no `## tango:` section header"},
		{"oversized line before header", strings.Repeat("a", 2<<20) + "\n## tango:Subject\n", "en", ""},
		{"leading BOM", "\uFEFF## tango:주제\n", "ko", ""},
		{"no space after hashes", "x\n##tango:Subject\n", "", "<input>:2: malformed tango section header"},
		{"h3", "### tango:Subject\n", "", "<input>:1: malformed tango section header"},
		{"h1", "# tango:Subject\n", "", "<input>:1: malformed tango section header"},
		{"capitalised", "## Tango:Subject\n", "", "<input>:1: malformed tango section header"},
		{"double space", "##  tango:Subject\n", "", "<input>:1: malformed tango section header"},
		{"empty name", "\n\n## tango:\n", "", "<input>:3: malformed tango section header"},
		{"unknown keyword has line", "\n## tango:Bogus\n", "", "<input>:2: cannot determine locale"},
		{"not headings", "#2 note\n#tag\n## tango:규칙\n", "ko", ""},
		{"backtick fence skipped", "```md\n## tango:Subject\n```\n## tango:주제\n", "ko", ""},
		{"tilde fence skipped", "~~~~\n## tango:Subject\n~~~\n# tango:x\n~~~~\n## tango:주제\n", "ko", ""},
		{"inner other fence char", "```\n~~~\n## tango:Subject\n```\n## tango:주제\n", "ko", ""},
		{"unclosed fence", "```\n## tango:Subject\n", "", "no `## tango:` section header"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { checkDetectLocale(t, c.src, c.wantLocale, c.wantErr) })
	}
}
