//ff:func feature=check type=util control=iteration dimension=1
//ff:what detectLocaleFile — infer the authoring locale from the first `## tangdown:` section header outside code fences
package check

import (
	"bytes"
	"fmt"
	"strings"
)

// detectLocaleFile infers the authoring locale of the text surface src (read
// from path) from the keyword of its first `## tangdown:` section header (README
// §5): the seven section keywords are locale specific (EN `Subject`/`Cases`/…
// <-> KO `주제`/`사안`/…), so the first one pins en or ko. It follows the same
// line boundaries as the parsers: a leading UTF-8 BOM is dropped (line numbers
// unchanged), there is no line-length limit, lines inside ``` / ~~~ fenced code
// blocks are skipped, and a near-miss header (`##tangdown:`, `# tangdown:`,
// `## Tangdown:`, an empty name, …) is an error rather than being ignored. Every
// error is located as `path:N: …` (or `path: …` when no header exists).
func detectLocaleFile(path string, src []byte) (string, error) {
	src = bytes.TrimPrefix(src, []byte("\xEF\xBB\xBF"))
	fence := ""
	for i, line := range strings.Split(string(src), "\n") {
		var skip bool
		if fence, skip = updateFence(fence, line); skip {
			continue
		}
		locale, err := localeFromHeader(line)
		if err != nil {
			return "", fmt.Errorf("%s:%d: %w", path, i+1, err)
		}
		if locale != "" {
			return locale, nil
		}
	}
	return "", fmt.Errorf("%s: cannot determine locale: no `## tangdown:` section header found", path)
}
