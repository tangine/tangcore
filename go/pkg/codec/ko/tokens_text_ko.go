//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what tokensTextKo — rejoin tokens with single blanks for an error message
package ko

import "strings"

// tokensTextKo rejoins tokens with single blanks (a percent regains its %),
// for quoting a statement in an error message.
func tokensTextKo(toks []tokKo) string {
	parts := make([]string, len(toks))
	for i, t := range toks {
		parts[i] = t.Text
		if t.Kind == tkPercentKo {
			parts[i] += "%"
		}
	}
	return strings.Join(parts, " ")
}
