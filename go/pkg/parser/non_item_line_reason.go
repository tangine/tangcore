//ff:func feature=tango type=parser control=selection
//ff:what nonItemLineReason — explain why a non-blank, non-item line inside a tango section is unreadable
package parser

import "strings"

// nonItemLineReason describes why trimmed (a non-blank line inside a tango
// section that parseItemLine rejected) cannot be read. Every such line is an
// error: inside `## tango:` sections only "- " / "N. " list items are code, and
// silently dropping anything else would lose statements.
func nonItemLineReason(trimmed string) string {
	switch {
	case isListMarkerLike(trimmed):
		return "unsupported list marker (use \"- \" or \"N. \" followed by a space)"
	case strings.HasPrefix(trimmed, "#"):
		return "not a heading ('#' must be followed by a space) and not a list item"
	case isFenceLine(trimmed):
		return "fenced code block inside a tango section (move it outside the section)"
	}
	return "not a list item (text inside a tango section must be \"- \" or \"N. \" items)"
}
