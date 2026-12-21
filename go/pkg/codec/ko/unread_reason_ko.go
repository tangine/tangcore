//ff:func feature=tangdown type=parser control=selection
//ff:what unreadReasonKo — describe why a non-item line inside a KO tangdown section cannot be read
package ko

import "strings"

// unreadReasonKo describes why trimmed — a non-blank line inside a tangdown
// section that did not become a list item — cannot be read, with the same
// wording as the EN parser: an unsupported list marker (`* `, `+ `, `-x`,
// `-<tab>`, `1) `), a `#` line that is not a heading, a fence line, or plain
// text. (A valid `- ` / `N. ` item at a shallower indent is reported by
// sectionDiagsKo with its indent instead.)
func unreadReasonKo(trimmed string) string {
	switch {
	case listMarkerLikeKo(trimmed):
		return "unsupported list marker (use \"- \" or \"N. \" followed by a space)"
	case strings.HasPrefix(trimmed, "#"):
		return "not a heading ('#' must be followed by a space) and not a list item"
	case strings.HasPrefix(trimmed, "```"), strings.HasPrefix(trimmed, "~~~"):
		return "fenced code block inside a tangdown section (move it outside the section)"
	default:
		return "not a list item (text inside a tangdown section must be \"- \" or \"N. \" items)"
	}
}
