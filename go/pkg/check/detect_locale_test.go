//ff:func feature=check type=test control=iteration dimension=1
//ff:what TestDetectLocale — the first `## tangdown:` header keyword pins en/ko, and a missing/unknown keyword errors
package check

import (
	"strings"
	"testing"
)

// TestDetectLocale covers detectLocale's branches: an EN section keyword yields
// "en", a KO keyword yields "ko" (even when preceded by prose), an unknown
// keyword in the first header errors, a source with no `## tangdown:` header
// errors, a leading BOM is ignored, a line over 1 MiB is no longer a scanner
// failure, near-miss header variants are `<input>:N: malformed tangdown section
// header` errors, and headers inside ``` / ~~~ fences are skipped. Each case is
// checked by checkDetectLocale.
func TestDetectLocale(t *testing.T) {
	cases := []struct {
		name       string
		src        string
		wantLocale string
		wantErr    string
	}{
		{"english subject", "# Title\n\n## tangdown:Subject\n- x\n", "en", ""},
		{"korean cases after prose", "설명 문단\n\n## tangdown:사안\n- x\n", "ko", ""},
		{"unknown keyword", "## tangdown:Bogus\n- x\n", "", "unknown section keyword"},
		{"no header", "just prose, nothing here\n", "", "no `## tangdown:` section header"},
		{"oversized line before header", strings.Repeat("a", 2<<20) + "\n## tangdown:Subject\n", "en", ""},
		{"leading BOM", "\uFEFF## tangdown:주제\n", "ko", ""},
		{"no space after hashes", "x\n##tangdown:Subject\n", "", "<input>:2: malformed tangdown section header"},
		{"h3", "### tangdown:Subject\n", "", "<input>:1: malformed tangdown section header"},
		{"h1", "# tangdown:Subject\n", "", "<input>:1: malformed tangdown section header"},
		{"capitalised", "## Tangdown:Subject\n", "", "<input>:1: malformed tangdown section header"},
		{"double space", "##  tangdown:Subject\n", "", "<input>:1: malformed tangdown section header"},
		{"empty name", "\n\n## tangdown:\n", "", "<input>:3: malformed tangdown section header"},
		{"unknown keyword has line", "\n## tangdown:Bogus\n", "", "<input>:2: cannot determine locale"},
		{"not headings", "#2 note\n#tag\n## tangdown:규칙\n", "ko", ""},
		{"backtick fence skipped", "```md\n## tangdown:Subject\n```\n## tangdown:주제\n", "ko", ""},
		{"tilde fence skipped", "~~~~\n## tangdown:Subject\n~~~\n# tangdown:x\n~~~~\n## tangdown:주제\n", "ko", ""},
		{"inner other fence char", "```\n~~~\n## tangdown:Subject\n```\n## tangdown:주제\n", "ko", ""},
		{"unclosed fence", "```\n## tangdown:Subject\n", "", "no `## tangdown:` section header"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { checkDetectLocale(t, c.src, c.wantLocale, c.wantErr) })
	}
}
