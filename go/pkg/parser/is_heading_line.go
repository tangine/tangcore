//ff:func feature=tangdown type=parser control=sequence
//ff:what isHeadingLine — report whether a line is a markdown ATX heading
package parser

// isHeadingLine reports whether line is a markdown ATX heading of any level
// (see headingLevel). Text that merely starts with '#' is not a heading.
func isHeadingLine(line string) bool {
	return headingLevel(line) > 0
}
