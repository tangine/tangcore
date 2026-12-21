//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what eventTextKo — validate an `발생 시` event expression and return it verbatim
package ko

import "strings"

// eventTextKo validates the event expression before 발생 시 and returns it
// verbatim, exactly as the EN parser stores `on <event>` (so both locales share
// one AST): one or more dot-joined segments, each a backtick name (`sensor`) or
// an ASCII identifier (complete, start) — `sensor`.`buttonPress`,
// `access`.complete, start. Trailing standalone particles are dropped; blanks
// outside backticks (a stray word) or an unquoted Korean name are rejected.
func eventTextKo(body string) (string, bool) {
	text := trimTrailingParticleKo(body)
	rest := text
	for rest != "" {
		if _, r, ok := takeBacktick(rest); ok && !strings.HasPrefix(rest, " ") {
			rest = r
		} else if n := asciiIdentLenKo(rest); n > 0 {
			rest = rest[n:]
		} else {
			return "", false
		}
		if rest != "" && !strings.HasPrefix(rest, ".") {
			return "", false
		}
		rest = strings.TrimPrefix(rest, ".")
	}
	return text, text != "" && !strings.HasSuffix(text, ".")
}
