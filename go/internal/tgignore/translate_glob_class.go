//ff:func feature=tangdown type=parser control=iteration dimension=1
//ff:what translateGlobClass — turns a glob [...] set into a regexp set ([!...] and [^...] negate, a leading ] is literal)
//ff:why an unterminated [ is an error so the whole pattern matches nothing, as in git (wildmatch)
package tgignore

import (
	"errors"
	"strings"
)

// translateGlobClass translates the [...] set starting at byte i of glob and
// returns the regexp set and the bytes it consumed.
func translateGlobClass(glob string, i int) (string, int, error) {
	var b strings.Builder
	b.WriteString("[")
	j := i + 1
	if j < len(glob) && (glob[j] == '!' || glob[j] == '^') {
		b.WriteString("^")
		j++
	}
	if j < len(glob) && glob[j] == ']' {
		b.WriteString(`\]`)
		j++
	}
	for j < len(glob) {
		if glob[j] == ']' {
			return b.String() + "]", j + 1 - i, nil
		}
		item, n := translateGlobClassItem(glob, j)
		b.WriteString(item)
		j += n
	}
	return "", 0, errors.New("unterminated [ in .tgignore pattern")
}
